package telegramapi

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
)

const maxAIArchiveSize = 8 << 20
const maxAIHistorySize = 16 << 20

func aiHistoryDocument(media tg.MessageMediaClass) *tg.Document {
	attached, ok := media.(*tg.MessageMediaDocument)
	if !ok {
		return nil
	}

	document, ok := attached.Document.(*tg.Document)
	if !ok {
		return nil
	}

	for _, attribute := range document.Attributes {
		filename, ok := attribute.(*tg.DocumentAttributeFilename)
		if ok && strings.HasSuffix(strings.ToLower(filename.FileName), ".jsonl.zip") {
			return document
		}
	}

	return nil
}

func (r *Presentation) aiAttachedHistory(c *Context) (string, error) {
	ctx, cancel := context.WithTimeout(c.extCtx, time.Minute)
	defer cancel()

	command := c.update.EffectiveMessage.Message

	document := aiHistoryDocument(command.Media)
	if document == nil {
		var err error

		document, err = r.aiRepliedHistory(ctx, c, command)
		if err != nil {
			return "", err
		}
	}

	if document == nil {
		return "", nil
	}

	if document.Size > maxAIArchiveSize {
		return "", errors.New("history ZIP exceeds 8 MiB")
	}

	var archive aiArchiveBuffer

	_, err := downloader.NewDownloader().Download(r.telegramAPI, document.AsInputDocumentFileLocation("")).
		Stream(ctx, &archive)
	if err != nil {
		return "", errors.Wrap(err, "download history ZIP")
	}

	return readHistoryZIP(archive.Bytes())
}

func (r *Presentation) aiRepliedHistory(ctx context.Context, c *Context, command *tg.Message) (*tg.Document, error) {
	reply, ok := command.ReplyTo.(*tg.MessageReplyHeader)
	if !ok || reply.ReplyToMsgID < 1 {
		return nil, nil
	}

	peerID := telegramPeerID(command.PeerID)
	if reply.ReplyToPeerID != nil && telegramPeerID(reply.ReplyToPeerID) != peerID {
		return nil, nil
	}

	ids := []tg.InputMessageClass{&tg.InputMessageID{ID: reply.ReplyToMsgID}}

	var (
		response tg.MessagesMessagesClass
		err      error
	)

	if _, channel := command.PeerID.(*tg.PeerChannel); channel {
		input, ok := c.update.EffectiveChat().GetInputPeer().(*tg.InputPeerChannel)
		if !ok {
			return nil, errors.New("current Telegram channel is unavailable")
		}

		response, err = r.telegramAPI.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
			Channel: &tg.InputChannel{ChannelID: input.ChannelID, AccessHash: input.AccessHash}, ID: ids,
		})
	} else {
		response, err = r.telegramAPI.MessagesGetMessages(ctx, ids)
	}

	if err != nil {
		return nil, errors.Wrap(err, "read replied Telegram attachment")
	}

	batch, modified := response.AsModified()
	if !modified {
		return nil, nil
	}

	for _, item := range batch.GetMessages() {
		message, ok := item.(*tg.Message)
		if ok && message.ID == reply.ReplyToMsgID && telegramPeerID(message.PeerID) == peerID {
			return aiHistoryDocument(message.Media), nil
		}
	}

	return nil, nil
}

type aiArchiveBuffer struct {
	bytes.Buffer
}

func (b *aiArchiveBuffer) Write(data []byte) (int, error) {
	if len(data) > maxAIArchiveSize-b.Len() {
		return 0, errors.New("history ZIP exceeds 8 MiB")
	}

	return b.Buffer.Write(data)
}

func readHistoryZIP(data []byte) (string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", errors.Wrap(err, "open history ZIP")
	}

	if len(archive.File) != 1 {
		return "", errors.New("history ZIP must contain one JSONL file")
	}

	entry := archive.File[0]
	if !entry.Mode().IsRegular() || !strings.HasSuffix(strings.ToLower(entry.Name), ".jsonl") {
		return "", errors.New("history ZIP must contain one regular .jsonl file")
	}

	if entry.UncompressedSize64 > maxAIHistorySize {
		return "", errors.New("uncompressed history exceeds 16 MiB")
	}

	reader, err := entry.Open()
	if err != nil {
		return "", errors.Wrap(err, "open JSONL file")
	}
	defer reader.Close()

	history, err := io.ReadAll(io.LimitReader(reader, maxAIHistorySize+1))
	if err != nil {
		return "", errors.Wrap(err, "read JSONL file")
	}

	if len(history) > maxAIHistorySize {
		return "", errors.New("uncompressed history exceeds 16 MiB")
	}

	if !utf8.Valid(history) {
		return "", errors.New("history JSONL must be UTF-8")
	}

	return string(history), nil
}
