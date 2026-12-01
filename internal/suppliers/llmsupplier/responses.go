package llmsupplier

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

func responseInput(messages []llmdtos.Message) []any {
	input := make([]any, 0, len(messages))
	for _, message := range messages {
		switch {
		case len(message.ProviderData) != 0:
			for _, item := range message.ProviderData {
				input = append(input, item)
			}
		case message.Role == "tool":
			input = append(input, map[string]any{
				typeKey: "function_call_output", "call_id": message.ToolCallID, "output": message.Content,
			})
		default:
			input = append(input, map[string]any{"role": message.Role, "content": message.Content})
		}
	}

	return input
}

func (c *Client) responses(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	tools := make([]any, 0, len(request.Tools))
	for _, tool := range request.Tools {
		tools = append(tools, map[string]any{typeKey: functionType, "name": tool.Name,
			"description": tool.Description, "parameters": tool.Parameters, "strict": true})
	}

	body := map[string]any{"model": c.config.Model, "input": responseInput(request.Messages),
		"tools": tools, "store": false, "max_output_tokens": c.config.MaxOutputTokens,
		"include": []string{"reasoning.encrypted_content"}}
	if c.config.ReasoningEffort != "" {
		body["reasoning"] = map[string]string{"effort": c.config.ReasoningEffort}
	}

	var response struct {
		Status string            `json:"status"`
		Output []json.RawMessage `json:"output"`
		Usage  *struct {
			InputTokens  int64 `json:"input_tokens"`
			OutputTokens int64 `json:"output_tokens"`
			InputDetails struct {
				CachedTokens int64 `json:"cached_tokens"`
			} `json:"input_tokens_details"`
		} `json:"usage"`
	}

	err := c.post(ctx, "responses", body, &response)
	if err != nil {
		return llmdtos.Response{}, err
	}

	if response.Status != "completed" || response.Usage == nil {
		return llmdtos.Response{}, errors.New("LLM response incomplete or missing usage")
	}

	message, err := decodeResponseOutput(response.Output)
	if err != nil {
		return llmdtos.Response{}, err
	}

	return llmdtos.Response{Message: message, Usage: llmdtos.Usage{
		InputTokens: response.Usage.InputTokens, OutputTokens: response.Usage.OutputTokens,
		CachedInputTokens: response.Usage.InputDetails.CachedTokens,
	}}, nil
}

func decodeResponseOutput(output []json.RawMessage) (llmdtos.Message, error) {
	message := llmdtos.Message{Role: "assistant", ProviderData: output}

	var text strings.Builder

	for _, raw := range output {
		var item struct {
			Type      string `json:"type"`
			CallID    string `json:"call_id"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Content   []struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Refusal string `json:"refusal"`
			} `json:"content"`
		}

		err := json.Unmarshal(raw, &item)
		if err != nil {
			return llmdtos.Message{}, errors.Wrap(err, "decode LLM output item")
		}

		switch item.Type {
		case "function_call":
			message.ToolCalls = append(message.ToolCalls, llmdtos.ToolCall{
				ID: item.CallID, Name: item.Name, Arguments: item.Arguments,
			})
		case "message":
			for _, content := range item.Content {
				switch content.Type {
				case "output_text":
					text.WriteString(content.Text)
				case "refusal":
					text.WriteString(content.Refusal)
				}
			}
		}
	}

	message.Content = text.String()

	return message, nil
}
