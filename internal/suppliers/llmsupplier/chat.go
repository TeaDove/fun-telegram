package llmsupplier

import (
	"context"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

type chatCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type chatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []chatCall `json:"tool_calls,omitempty"`
}

func chatMessages(messages []llmdtos.Message) []chatMessage {
	output := make([]chatMessage, 0, len(messages))
	for _, message := range messages {
		item := chatMessage{Role: message.Role, Content: message.Content, ToolCallID: message.ToolCallID}
		for _, call := range message.ToolCalls {
			converted := chatCall{ID: call.ID, Type: functionType}
			converted.Function.Name, converted.Function.Arguments = call.Name, call.Arguments
			item.ToolCalls = append(item.ToolCalls, converted)
		}

		output = append(output, item)
	}

	return output
}

func (c *Client) chat(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	tools := make([]any, 0, len(request.Tools))
	for _, tool := range request.Tools {
		tools = append(tools, map[string]any{typeKey: functionType, functionType: map[string]any{
			"name": tool.Name, "description": tool.Description, "parameters": tool.Parameters}})
	}

	body := map[string]any{"model": c.config.Model, "messages": chatMessages(request.Messages),
		"tools": tools, "max_tokens": c.config.MaxOutputTokens, "stream": false}
	if c.config.Temperature != nil {
		body["temperature"] = *c.config.Temperature
	}

	if c.config.ReasoningEffort != "" {
		body["reasoning_effort"] = c.config.ReasoningEffort
	}

	var response struct {
		Choices []struct {
			Message      chatMessage `json:"message"`
			FinishReason string      `json:"finish_reason"`
		} `json:"choices"`
		Usage *struct {
			Input   int64 `json:"prompt_tokens"`
			Output  int64 `json:"completion_tokens"`
			Details struct {
				Cached int64 `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
		} `json:"usage"`
	}

	err := c.post(ctx, "chat/completions", body, &response)
	if err != nil {
		return llmdtos.Response{}, err
	}

	if len(response.Choices) != 1 || response.Usage == nil {
		return llmdtos.Response{}, errors.New("LLM response missing choice or usage")
	}

	choice := response.Choices[0]
	if choice.FinishReason != "stop" && choice.FinishReason != "tool_calls" {
		return llmdtos.Response{}, errors.New("LLM response incomplete")
	}

	message := llmdtos.Message{Role: "assistant", Content: choice.Message.Content}
	for _, call := range choice.Message.ToolCalls {
		message.ToolCalls = append(message.ToolCalls, llmdtos.ToolCall{
			ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments,
		})
	}

	return llmdtos.Response{Message: message, Usage: llmdtos.Usage{
		InputTokens: response.Usage.Input, OutputTokens: response.Usage.Output,
		CachedInputTokens: response.Usage.Details.Cached,
	}}, nil
}
