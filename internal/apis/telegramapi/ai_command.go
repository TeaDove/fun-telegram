package telegramapi

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/celestix/gotgproto/ext"
	"github.com/cockroachdb/errors"
)

func (r *Presentation) aiCommand(c *Context) error {
	if r.aiService == nil {
		return errors.New("AI supplier is not configured")
	}

	if strings.TrimSpace(c.Text) == "" {
		return errors.New("specify a prompt after !ai")
	}

	chat, err := r.resolveHistoryChat(c)
	if err != nil {
		return err
	}

	data := r.aiContext(c, chat)

	result, err := r.aiService.Run(c.extCtx, c.Text, data, aiTools(),
		func(ctx context.Context, name, arguments string) (string, error) {
			return r.executeAITool(ctx, c, chat, name, arguments)
		})
	if err != nil {
		return err
	}

	footer := fmt.Sprintf("in %.1fm, %s tokens, %.4f$",
		time.Since(c.StartedAt).Minutes(), formatHistoryCount(int(result.Usage.TotalTokens())), result.CostUSD)

	parts := splitAIAnswer(result.Text)
	for index, part := range parts {
		text := "\"\"\"\n" + part + "\n\"\"\""
		if index == len(parts)-1 {
			text += "\n\n" + footer
		}

		_, err = c.extCtx.Reply(c.update, ext.ReplyTextString(text), nil)
		if err != nil {
			return errors.Wrap(err, "send AI response")
		}
	}

	return nil
}

func splitAIAnswer(text string) []string {
	const maxUnits = 3500

	var output []string

	start, units := 0, 0

	for index, value := range text {
		width := utf16.RuneLen(value)
		if units+width > maxUnits {
			output = append(output, text[start:index])
			start, units = index, 0
		}

		units += width
	}

	return append(output, text[start:])
}
