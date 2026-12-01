package llmsupplier

import (
	"context"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

func (c *Client) chat(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	body := map[string]any{"model": c.config.Model, "messages": request.Messages,
		"max_tokens": c.config.MaxOutputTokens, "stream": false}
	if c.config.Temperature != nil {
		body["temperature"] = *c.config.Temperature
	}

	if c.config.ReasoningEffort != "" {
		body["reasoning_effort"] = c.config.ReasoningEffort
	}

	var response struct {
		Choices []struct {
			Message      llmdtos.Message `json:"message"`
			FinishReason string          `json:"finish_reason"`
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
	if choice.FinishReason != "stop" {
		return llmdtos.Response{}, errors.New("LLM response incomplete")
	}

	return llmdtos.Response{Text: choice.Message.Content, Usage: llmdtos.Usage{
		InputTokens: response.Usage.Input, OutputTokens: response.Usage.Output,
		CachedInputTokens: response.Usage.Details.Cached,
	}}, nil
}
