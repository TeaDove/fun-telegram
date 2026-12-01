package llmsupplier

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteText(t *testing.T) {
	t.Parallel()

	messages := []llmdtos.Message{{Role: "user", Content: "Summarize this text"}}

	tests := []struct {
		name     string
		basePath string
		path     string
		inputKey string
		response string
	}{
		{name: "responses", basePath: "/v1/", path: "/v1/responses", inputKey: "input",
			response: `{"status":"completed","output":[{"type":"reasoning"},
{"type":"message","content":[{"type":"output_text","text":"Done"}]}],
"usage":{"input_tokens":20,"output_tokens":5,"input_tokens_details":{"cached_tokens":2}}}`},
		{name: "chat_completions", basePath: "/v1/chat/completions", path: "/v1/chat/completions", inputKey: "messages",
			response: `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"Done"}}],
"usage":{"prompt_tokens":20,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":2}}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				assert.Equal(t, test.path, request.URL.Path)

				var body map[string]json.RawMessage
				assert.NoError(t, json.NewDecoder(request.Body).Decode(&body))
				assert.NotContains(t, body, "tools")
				assert.NotContains(t, body, "tool_choice")
				assert.JSONEq(t, `"test-model"`, string(body["model"]))

				var sent []llmdtos.Message
				assert.NoError(t, json.Unmarshal(body[test.inputKey], &sent))
				assert.Equal(t, messages, sent)

				_, err := writer.Write([]byte(test.response))
				assert.NoError(t, err)
			}))
			t.Cleanup(server.Close)

			client, err := New(Config{BaseURL: server.URL + test.basePath, Model: "test-model"})
			require.NoError(t, err)

			response, err := client.Complete(t.Context(), llmdtos.Request{Messages: messages})
			require.NoError(t, err)
			require.Equal(t, "test-model", response.Model)
			require.Equal(t, "Done", response.Text)
			require.Equal(t, llmdtos.Usage{InputTokens: 20, OutputTokens: 5, CachedInputTokens: 2}, response.Usage)
		})
	}
}

func TestProviderErrorDoesNotEchoBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
		_, err := writer.Write([]byte("do-not-echo"))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	client, err := New(Config{BaseURL: server.URL, Model: "test"})
	require.NoError(t, err)
	_, err = client.Complete(t.Context(), llmdtos.Request{})
	require.ErrorContains(t, err, "HTTP 401")
	require.NotContains(t, err.Error(), "do-not-echo")
}
