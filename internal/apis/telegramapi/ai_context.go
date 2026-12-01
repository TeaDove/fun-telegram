package telegramapi

import (
	"context"
	"strconv"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/cockroachdb/errors"
	"github.com/gotd/td/telegram/message/peer"
	"github.com/gotd/td/telegram/query/messages"
	"github.com/gotd/td/tg"
	"github.com/rs/zerolog"
)

type aiMessage struct {
	Message tgdtos.Message `json:"message"`
	Author  tgdtos.Author  `json:"author"`
	Forward map[string]any `json:"forward,omitempty"`
}

func aiForward(header tg.MessageFwdHeader) map[string]any {
	return map[string]any{
		"from_peer_id": strconv.FormatInt(int64(telegramPeerID(header.FromID)), 10),
		"from_name":    header.FromName, "date": header.Date, "channel_post": header.ChannelPost,
		"post_author":           header.PostAuthor,
		"saved_from_peer_id":    strconv.FormatInt(int64(telegramPeerID(header.SavedFromPeer)), 10),
		"saved_from_message_id": header.SavedFromMsgID,
	}
}

func decodeAIMessage(elem messages.Elem, message *tg.Message, selfID int64, forum bool) aiMessage {
	record, author := decodeHistoryMessage(elem, message, selfID, forum)

	output := aiMessage{Message: record, Author: author}
	if forwarded, ok := message.GetFwdFrom(); ok {
		output.Forward = aiForward(forwarded)
	}

	return output
}

func (r *Presentation) aiContext(c *Context, chat historyChat) map[string]any {
	var entities peer.Entities
	if c.update.Entities != nil {
		entities = peer.EntitiesFromUpdate(*c.update.Entities)
	}

	message := c.update.EffectiveMessage.Message

	data := decodeAIMessage(messages.Elem{Entities: entities}, message, c.extCtx.Self.ID, chat.forum)

	data.Message.Text = ""
	if data.Author.ID == 0 || data.Author.ID == c.extCtx.Self.ID {
		data.Author.Name, data.Author.Username = userDisplayName(c.extCtx.Self), c.extCtx.Self.Username
	}

	output := map[string]any{
		"chat": map[string]any{telegramPeerIDKey: strconv.FormatInt(int64(chat.id), 10), "title": chat.name,
			"topic_id": data.Message.TopicID, "saved_messages": c.inSavedMessages()},
		"command": data,
	}

	reply, ok := message.ReplyTo.(*tg.MessageReplyHeader)
	if !ok {
		return output
	}

	replyPeerID := chat.id
	if reply.ReplyToPeerID != nil {
		replyPeerID = telegramPeerID(reply.ReplyToPeerID)
	}

	output["reply"] = map[string]any{"message_id": reply.ReplyToMsgID, "quote": reply.QuoteText,
		telegramPeerIDKey: strconv.FormatInt(int64(replyPeerID), 10)}
	if replyPeerID != chat.id {
		return output
	}

	replied, err := r.aiGetMessage(c.extCtx, c, chat, reply.ReplyToMsgID)
	if err != nil {
		zerolog.Ctx(c.extCtx).Warn().Err(err).Msg("ai.reply.context.failed")

		output["reply_unavailable"] = true

		return output
	}

	output["replied_message"] = replied

	return output
}

func (r *Presentation) aiGetMessage(ctx context.Context, c *Context, chat historyChat, id int) (aiMessage, error) {
	if id < 1 {
		return aiMessage{}, errors.New("message_id must be positive")
	}

	ids := []tg.InputMessageClass{&tg.InputMessageID{ID: id}}

	var (
		response tg.MessagesMessagesClass
		err      error
	)

	if channel, ok := chat.peer.(*tg.InputPeerChannel); ok {
		response, err = r.telegramAPI.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
			Channel: &tg.InputChannel{ChannelID: channel.ChannelID, AccessHash: channel.AccessHash}, ID: ids,
		})
	} else {
		response, err = r.telegramAPI.MessagesGetMessages(ctx, ids)
	}

	if err != nil {
		return aiMessage{}, errors.Wrap(err, "read requested Telegram message")
	}

	batch, modified := response.AsModified()
	if !modified {
		return aiMessage{}, errors.New("Telegram message unavailable")
	}

	source, ok := response.(peer.EntitySearchResult)
	if !ok {
		return aiMessage{}, errors.New("Telegram message entities unavailable")
	}

	entities := peer.EntitiesFromResult(source)

	for _, item := range batch.GetMessages() {
		message, ok := item.(*tg.Message)
		if ok && message.ID == id && telegramPeerID(message.PeerID) == chat.id {
			return decodeAIMessage(messages.Elem{Entities: entities}, message, c.extCtx.Self.ID, chat.forum), nil
		}
	}

	return aiMessage{}, errors.New("message not found in the current chat")
}
