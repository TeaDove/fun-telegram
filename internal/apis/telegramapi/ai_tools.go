package telegramapi

import (
	"context"
	"encoding/json"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/cockroachdb/errors"
	"github.com/gotd/td/telegram/query"
	"github.com/gotd/td/tg"
)

func aiTools() []llmdtos.Tool {
	return []llmdtos.Tool{
		{Name: "get_history", Description: "Read messages from the current chat, newest first. " +
			"Use before_id from the result to read older messages.",
			Parameters: json.RawMessage(`{"type":"object","properties":{
"limit":{"type":"integer","minimum":1,"maximum":200},
"before_id":{"type":["integer","null"],"description":"Read older than this message, or null for recent history"}
},"required":["limit","before_id"],"additionalProperties":false}`)},
		{Name: "get_message", Description: "Read one message from the current chat, including replies and forwards.",
			Parameters: json.RawMessage(`{"type":"object","properties":{"message_id":{"type":"integer","minimum":1}},
"required":["message_id"],"additionalProperties":false}`)},
		{
			Name:        "get_participants",
			Description: "Read participants of the current chat. Results may be restricted by Telegram.",
			Parameters: json.RawMessage(`{"type":"object","properties":{
"offset":{"type":"integer","minimum":0},"limit":{"type":"integer","minimum":1,"maximum":200}
},"required":["offset","limit"],"additionalProperties":false}`),
		},
	}
}

type aiToolArguments struct {
	Limit     int  `json:"limit"`
	BeforeID  *int `json:"before_id"`
	MessageID int  `json:"message_id"`
	Offset    int  `json:"offset"`
}

func (r *Presentation) executeAITool(
	ctx context.Context, c *Context, chat historyChat, name, raw string,
) (string, error) {
	var arguments aiToolArguments

	err := json.Unmarshal([]byte(raw), &arguments)
	if err != nil {
		return "", errors.Wrap(err, "decode AI tool arguments")
	}

	var result any

	switch name {
	case "get_history":
		result, err = r.aiHistory(ctx, c, chat, arguments)
	case "get_message":
		result, err = r.aiGetMessage(ctx, c, chat, arguments.MessageID)
	case "get_participants":
		result, err = r.aiParticipants(ctx, c, chat, arguments)
	default:
		return "", errors.New("unknown AI tool")
	}

	if err != nil {
		return "", err
	}

	payload, err := json.Marshal(result)

	return string(payload), errors.Wrap(err, "encode AI tool result")
}

type aiHistoryPage struct {
	Messages []aiMessage `json:"messages"`
	BeforeID int         `json:"before_id"`
	HasMore  bool        `json:"has_more"`
}

func (r *Presentation) aiHistory(
	ctx context.Context, c *Context, chat historyChat, arguments aiToolArguments,
) (aiHistoryPage, error) {
	if arguments.Limit < 1 || arguments.Limit > 200 {
		return aiHistoryPage{}, errors.New("history limit must be between 1 and 200")
	}

	before := c.update.EffectiveMessage.ID

	if arguments.BeforeID != nil {
		if *arguments.BeforeID < 1 {
			return aiHistoryPage{}, errors.New("before_id must be positive or null")
		}

		before = min(before, *arguments.BeforeID)
	}

	iter := query.Messages(r.telegramAPI).GetHistory(chat.peer).OffsetID(before).BatchSize(historyBatchSize).Iter()

	output := aiHistoryPage{Messages: make([]aiMessage, 0, arguments.Limit)}
	for len(output.Messages) < arguments.Limit && iter.Next(ctx) {
		element := iter.Value()

		message, ok := element.Msg.(*tg.Message)
		if !ok || telegramPeerID(message.PeerID) != chat.id {
			continue
		}

		output.Messages = append(output.Messages, decodeAIMessage(element, message, c.extCtx.Self.ID, chat.forum))
		output.BeforeID = message.ID
	}

	err := iter.Err()
	if err != nil {
		return aiHistoryPage{}, errors.Wrap(err, "read AI chat history")
	}

	output.HasMore = len(output.Messages) == arguments.Limit

	return output, nil
}

type aiParticipant struct {
	User tgdtos.Author `json:"user"`
	Role string        `json:"role,omitempty"`
}

type aiParticipantPage struct {
	Participants []aiParticipant `json:"participants"`
	Total        int             `json:"total"`
	NextOffset   int             `json:"next_offset"`
}
