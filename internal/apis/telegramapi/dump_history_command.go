package telegramapi

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"os"
	"slices"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/cockroachdb/errors"
	mapset "github.com/deckarep/golang-set/v2"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/rs/zerolog"
)

const historyJSONLFilename = "history.jsonl"
const historyDumpFilename = historyJSONLFilename + ".zip"

type historyDump struct {
	encoder        *json.Encoder
	authors        mapset.Set[int64]
	chatIDToTopics map[int64]mapset.Set[int]
}

func newHistoryDump(output io.Writer, chats historyChats) (*historyDump, error) {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)

	for _, chat := range chats.toDTOs() {
		err := encoder.Encode(tgdtos.NewRecord(chat))
		if err != nil {
			return nil, errors.Wrap(err, "encode chat metadata")
		}
	}

	return &historyDump{
		encoder:        encoder,
		authors:        mapset.NewThreadUnsafeSet[int64](),
		chatIDToTopics: make(map[int64]mapset.Set[int]),
	}, nil
}

func (d *historyDump) append(msg tgdtos.Message, author tgdtos.Author) error {
	if author.ID != 0 && (author.Name != "" || author.Username != "") && d.authors.Add(author.ID) {
		err := d.encoder.Encode(tgdtos.NewRecord(author))
		if err != nil {
			return errors.Wrap(err, "encode message author")
		}
	}

	if msg.TopicID != 0 {
		if d.chatIDToTopics[msg.PeerID] == nil {
			d.chatIDToTopics[msg.PeerID] = mapset.NewThreadUnsafeSet[int]()
		}

		d.chatIDToTopics[msg.PeerID].Add(msg.TopicID)
	}

	err := d.encoder.Encode(tgdtos.NewRecord(msg))

	return errors.Wrap(err, "encode history message")
}

func (d *historyDump) appendTopics(ctx context.Context, api *tg.Client, chats historyChats) error {
	for _, chat := range chats {
		if d.chatIDToTopics[int64(chat.id)] == nil {
			continue
		}

		err := d.appendChatTopics(ctx, api, chat)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d *historyDump) appendChatTopics(ctx context.Context, api *tg.Client, chat historyChat) error {
	ids := d.chatIDToTopics[int64(chat.id)].ToSlice()
	slices.Sort(ids)

	for batch := range slices.Chunk(ids, historyBatchSize) {
		response, err := api.MessagesGetForumTopicsByID(ctx, &tg.MessagesGetForumTopicsByIDRequest{
			Peer: chat.peer, Topics: batch,
		})
		if err != nil {
			zerolog.Ctx(ctx).Warn().Err(err).Msg("history.topics.fetch.failed")
			break
		}

		for _, item := range response.Topics {
			topic, ok := item.(*tg.ForumTopic)
			if !ok || topic.Title == "" {
				continue
			}

			err = d.encoder.Encode(
				tgdtos.NewRecord(tgdtos.Topic{PeerID: int64(chat.id), ID: topic.ID, Title: topic.Title}),
			)
			if err != nil {
				return errors.Wrap(err, "encode forum topic")
			}
		}
	}

	return nil
}

func (r *Presentation) writeHistoryDump(c *Context, request historyRequest, file io.Writer) (historySummary, error) {
	archive := zip.NewWriter(file)

	entry, err := archive.Create(historyJSONLFilename)
	if err != nil {
		return historySummary{}, errors.Wrap(err, "create history ZIP entry")
	}

	dump, err := newHistoryDump(entry, request.chats)
	if err != nil {
		return historySummary{}, errors.Join(err, errors.Wrap(archive.Close(), "finish history ZIP"))
	}

	summary, err := r.readHistory(c, request, dump.append)
	if err == nil {
		err = dump.appendTopics(c.extCtx, r.telegramAPI, request.chats)
	}

	return summary, errors.Join(err, errors.Wrap(archive.Close(), "finish history ZIP"))
}

func (r *Presentation) dumpHistoryCommand(c *Context) error {
	request, err := r.prepareHistory(c)
	if err != nil {
		return err
	}

	file, err := os.CreateTemp("", "history-*.jsonl.zip")
	if err != nil {
		request.progress(c.extCtx, 0, "error")
		return errors.Wrap(err, "create temporary history file")
	}

	defer func() {
		cleanupErr := errors.Join(file.Close(), os.Remove(file.Name()))
		if cleanupErr != nil {
			zerolog.Ctx(c.extCtx).Warn().Err(cleanupErr).Msg("history.dump.cleanup.failed")
		}
	}()

	summary, err := r.writeHistoryDump(c, request, file)
	if err != nil {
		request.progress(c.extCtx, summary.count, "error")
		return err
	}

	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return errors.Wrap(err, "rewind history file")
	}

	info, err := file.Stat()
	if err != nil {
		return errors.Wrap(err, "get history file size")
	}

	upload := uploader.NewUpload(historyDumpFilename, file, info.Size())

	attachment, err := uploader.NewUploader(c.extCtx.Raw).Upload(c.extCtx, upload)
	if err != nil {
		return errors.Wrap(err, "upload history file")
	}

	caption := summary.styledCaption(request.chats)
	document := message.File(attachment, caption...).MIME("application/zip").Filename(historyDumpFilename)
	_, err = c.extCtx.Sender.Self().Media(c.extCtx, document)

	return errors.Wrap(err, "send history file to Saved Messages")
}
