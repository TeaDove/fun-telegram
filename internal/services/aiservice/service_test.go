package aiservice

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
	"github.com/stretchr/testify/require"
)

type testSupplier struct {
	responses []llmdtos.Response
	requests  []llmdtos.Request
}

func (s *testSupplier) Complete(_ context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	request.Messages = append([]llmdtos.Message(nil), request.Messages...)

	s.requests = append(s.requests, request)
	if len(s.responses) == 0 {
		return llmdtos.Response{}, errors.New("unexpected model turn")
	}

	response := s.responses[0]
	s.responses = s.responses[1:]

	return response, nil
}

func testConfig() Config {
	return Config{MaxRounds: 4, MaxToolCalls: 4, Timeout: time.Minute,
		InputPrice: 2, CachedInputPrice: 0.1, OutputPrice: 10, LongContextThreshold: 272000}
}

func TestAgentToolRoundtrip(t *testing.T) {
	t.Parallel()

	model := &testSupplier{responses: []llmdtos.Response{
		{Message: llmdtos.Message{Role: "assistant", ToolCalls: []llmdtos.ToolCall{
			{ID: "call_1", Name: "get_history", Arguments: `{"limit":10}`},
		}}, Usage: llmdtos.Usage{InputTokens: 100, OutputTokens: 10, CachedInputTokens: 40}},
		{Message: llmdtos.Message{Role: "assistant", Content: "Summary"},
			Usage: llmdtos.Usage{InputTokens: 200, OutputTokens: 20, CachedInputTokens: 100}},
	}}
	service, err := New(model, testConfig())
	require.NoError(t, err)

	executions := 0
	result, err := service.Run(t.Context(), "Summarize", map[string]string{"chat": "Demo"},
		[]llmdtos.Tool{{Name: "get_history"}}, func(_ context.Context, name, arguments string) (string, error) {
			executions++

			require.Equal(t, "get_history", name)
			require.JSONEq(t, `{"limit":10}`, arguments)

			return `{"messages":["Decision: ship Friday"]}`, nil
		})
	require.NoError(t, err)
	require.Equal(t, 1, executions)
	require.Equal(t, "Summary", result.Text)
	require.EqualValues(t, 330, result.Usage.TotalTokens())
	require.InDelta(t, 0.000634, result.CostUSD, 1e-12)
	require.Len(t, model.requests, 2)
	require.Equal(t, llmdtos.Message{Role: "tool", ToolCallID: "call_1",
		Content: `{"messages":["Decision: ship Friday"]}`}, model.requests[1].Messages[4])
}

func TestAgentToolFailure(t *testing.T) {
	t.Parallel()

	model := &testSupplier{responses: []llmdtos.Response{
		{Message: llmdtos.Message{Role: "assistant", ToolCalls: []llmdtos.ToolCall{
			{ID: "call_1", Name: "get_history", Arguments: "{}"},
		}}},
		{Message: llmdtos.Message{Role: "assistant", Content: "History unavailable"}},
	}}
	service, err := New(model, testConfig())
	require.NoError(t, err)
	_, err = service.Run(t.Context(), "Summarize", nil, []llmdtos.Tool{{Name: "get_history"}},
		func(context.Context, string, string) (string, error) { return "", errors.New("permission denied") })
	require.NoError(t, err)
	require.JSONEq(t, `{"error":"permission denied"}`, model.requests[1].Messages[4].Content)
}

func TestAgentRoundLimit(t *testing.T) {
	t.Parallel()

	config := testConfig()
	config.MaxRounds = 1
	model := &testSupplier{responses: []llmdtos.Response{
		{Message: llmdtos.Message{Role: "assistant", ToolCalls: []llmdtos.ToolCall{
			{ID: "call_1", Name: "get_history", Arguments: "{}"},
		}}},
	}}
	service, err := New(model, config)
	require.NoError(t, err)
	_, err = service.Run(t.Context(), "Summarize", nil, []llmdtos.Tool{{Name: "get_history"}},
		func(context.Context, string, string) (string, error) { return "{}", nil })
	require.ErrorContains(t, err, "turn limit")
}

func TestUsagePricing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		usage   llmdtos.Usage
		cost    float64
		invalid bool
	}{
		{name: "short", usage: llmdtos.Usage{InputTokens: 272000, OutputTokens: 1000}, cost: 0.554},
		{name: "long", usage: llmdtos.Usage{InputTokens: 272001, OutputTokens: 1000}, cost: 1.103004},
		{name: "invalid", usage: llmdtos.Usage{InputTokens: 1, CachedInputTokens: 2}, invalid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := Service{config: testConfig()}

			var result Result

			err := service.addUsage(&result, test.usage)
			if test.invalid {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.InDelta(t, test.cost, result.CostUSD, 1e-12)
		})
	}
}

func TestContextEncodingError(t *testing.T) {
	t.Parallel()

	service, err := New(&testSupplier{}, testConfig())
	require.NoError(t, err)
	_, err = service.Run(t.Context(), "Prompt", json.RawMessage("invalid JSON"), nil, nil)
	require.ErrorContains(t, err, "encode AI context")
}
