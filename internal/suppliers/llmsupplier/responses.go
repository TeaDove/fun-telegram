package llmsupplier

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

func (c *Client) responses(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	body := map[string]any{"model": c.config.Model, "input": request.Messages,
		"store": false, "max_output_tokens": c.config.MaxOutputTokens}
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

	text, err := decodeResponseOutput(response.Output)
	if err != nil {
		return llmdtos.Response{}, err
	}

	return llmdtos.Response{Text: text, Usage: llmdtos.Usage{
		InputTokens: response.Usage.InputTokens, OutputTokens: response.Usage.OutputTokens,
		CachedInputTokens: response.Usage.InputDetails.CachedTokens,
	}}, nil
}

func decodeResponseOutput(output []json.RawMessage) (string, error) {
	var text strings.Builder

	for _, raw := range output {
		var item struct {
			Type    string `json:"type"`
			Content []struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Refusal string `json:"refusal"`
			} `json:"content"`
		}

		err := json.Unmarshal(raw, &item)
		if err != nil {
			return "", errors.Wrap(err, "decode LLM output item")
		}

		if item.Type == "message" {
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

	return text.String(), nil
}
