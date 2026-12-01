package llmsupplier

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResponsesToolContinuation(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/responses", request.URL.Path)
		assert.Equal(t, "Bearer test-token", request.Header.Get("Authorization"))

		var body map[string]json.RawMessage
		assert.NoError(t, json.NewDecoder(request.Body).Decode(&body))
		assert.JSONEq(t, `{"effort":"low"}`, string(body["reasoning"]))
		assert.Equal(t, "false", string(body["store"]))
		writer.Header().Set("Content-Type", "application/json")

		if calls.Add(1) == 1 {
			_, err := writer.Write([]byte(`{"status":"completed","output":[
{"type":"reasoning","id":"r1","encrypted_content":"opaque"},
{"type":"function_call","id":"f1","call_id":"c1","name":"get_history","arguments":"{}"}],
"usage":{"input_tokens":10,"output_tokens":3,"input_tokens_details":{"cached_tokens":2}}}`))
			assert.NoError(t, err)

			return
		}

		var input []map[string]any
		assert.NoError(t, json.Unmarshal(body["input"], &input))

		if !assert.Len(t, input, 4) {
			return
		}

		assert.Equal(t, "reasoning", input[1]["type"])
		assert.Equal(t, "opaque", input[1]["encrypted_content"])
		assert.Equal(t, "function_call", input[2]["type"])
		assert.Equal(t, "function_call_output", input[3]["type"])
		assert.Equal(t, "c1", input[3]["call_id"])

		_, err := writer.Write([]byte(`{"status":"completed","output":[
{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Done"}]}],
"usage":{"input_tokens":20,"output_tokens":5}}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{BaseURL: server.URL, APIKey: "test-token", Model: "gpt-6.2-sol", Protocol: "responses",
		ReasoningEffort: "low", MaxOutputTokens: 1000, Timeout: time.Second})
	require.NoError(t, err)

	messages := []llmdtos.Message{{Role: "user", Content: "Summary"}}
	first, err := client.Complete(t.Context(), llmdtos.Request{Messages: messages})
	require.NoError(t, err)
	require.EqualValues(t, 2, first.Usage.CachedInputTokens)
	messages = append(messages, first.Message, llmdtos.Message{Role: "tool", ToolCallID: "c1", Content: "history"})
	second, err := client.Complete(t.Context(), llmdtos.Request{Messages: messages})
	require.NoError(t, err)
	require.Equal(t, "Done", second.Message.Content)
	require.EqualValues(t, 25, second.Usage.TotalTokens())
}

func TestChatToolResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/chat/completions", request.URL.Path)
		assert.Empty(t, request.Header.Get("Authorization"))

		var body map[string]json.RawMessage
		assert.NoError(t, json.NewDecoder(request.Body).Decode(&body))
		assert.NotContains(t, body, "reasoning_effort")
		assert.JSONEq(t, "0", string(body["temperature"]))
		writer.Header().Set("Content-Type", "application/json")
		_, err := writer.Write([]byte(`{"choices":[{"finish_reason":"tool_calls","message":{
"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function",
"function":{"name":"get_history","arguments":"{\"limit\":10}"}}]}}],
"usage":{"prompt_tokens":20,"completion_tokens":5}}`))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := New(
		Config{
			BaseURL:         server.URL,
			Model:           "local",
			Protocol:        "chat_completions",
			ReasoningEffort: "default",
			Temperature:     new(0.0),
			MaxOutputTokens: 1000,
			Timeout:         time.Second,
		},
	)
	require.NoError(t, err)
	response, err := client.Complete(t.Context(), llmdtos.Request{Messages: []llmdtos.Message{
		{Role: "user", Content: "Summary"},
	}})
	require.NoError(t, err)
	require.Equal(t, llmdtos.ToolCall{ID: "c1", Name: "get_history", Arguments: `{"limit":10}`},
		response.Message.ToolCalls[0])
	require.EqualValues(t, 25, response.Usage.TotalTokens())
}

func TestProviderErrorDoesNotEchoBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
		_, err := writer.Write([]byte("do-not-echo"))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{BaseURL: server.URL, Model: "test", Protocol: "responses",
		MaxOutputTokens: 1000, Timeout: time.Second})
	require.NoError(t, err)
	_, err = client.Complete(t.Context(), llmdtos.Request{})
	require.ErrorContains(t, err, "HTTP 401")
	require.NotContains(t, err.Error(), "do-not-echo")
}
