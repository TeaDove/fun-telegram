package telegramapi

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/TeaDove/fun-telegram/internal/services/aiservice"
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

	history, err := r.aiAttachedHistory(c)
	if err != nil {
		return err
	}

	sender := aiservice.Sender{Name: userDisplayName(c.extCtx.Self), Username: c.extCtx.Self.Username}

	result, err := r.aiService.Run(c.extCtx, c.Text, sender, history)
	if err != nil {
		return err
	}

	cost := "cost unavailable"
	if result.CostUSD != nil {
		cost = fmt.Sprintf("%.4f$", *result.CostUSD)
	}

	footer := fmt.Sprintf("in %.1fm, %s tokens, %s\nModel: %s",
		time.Since(c.StartedAt).Minutes(), formatHistoryCount(int(result.Usage.TotalTokens())), cost, result.Model)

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
