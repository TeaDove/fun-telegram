package telegramapi

import (
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/TeaDove/fun-telegram/internal/services/aiservice"
	"github.com/celestix/gotgproto/ext"
	"github.com/celestix/gotgproto/types"
	"github.com/cockroachdb/errors"
	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testAISupplier struct {
	requests []llmdtos.Request
}

func (s *testAISupplier) Complete(_ context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	s.requests = append(s.requests, request)

	return llmdtos.Response{Text: "Summary", Usage: llmdtos.Usage{InputTokens: 200, OutputTokens: 10}}, nil
}

const aiTestHistory = "{\"text\":\"Ship Friday\"}\n"

func TestAICommandHistory(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		reply     bool
		filename  string
		wantError string
	}{
		{name: "plain prompt"},
		{name: "attached archive", filename: historyDumpFilename},
		{name: "reply to forwarded archive", reply: true, filename: historyDumpFilename},
		{name: "other document", filename: "notes.txt"},
		{name: "invalid archive", filename: "broken.jsonl.zip", wantError: "open history ZIP"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			data := aiTestZIP(t, historyJSONLFilename, aiTestHistory)
			if test.wantError != "" {
				data = []byte("not a ZIP")
			}

			const prompt = "Keep \"quotes\" and -q\nthen summarize"

			command, replied, self := aiTestMessages(test.filename, test.reply, len(data), prompt)
			model := new(testAISupplier)
			ai, err := aiservice.New(model, aiservice.Config{Timeout: time.Minute})
			require.NoError(t, err)

			sent, downloads := runTestAICommand(t, command, replied, self, data, ai)
			if test.wantError != "" {
				require.Empty(t, model.requests)
				require.Equal(t, 1, downloads)
				require.Contains(t, sent, test.wantError)

				return
			}

			require.Len(t, model.requests, 1)
			messages := model.requests[0].Messages
			require.Equal(t, `Telegram sender:`+"\n"+`{"name":"Demo Operator","username":"demo_operator"}`,
				messages[1].Content)
			require.Equal(t, prompt, messages[len(messages)-1].Content)

			if test.filename == historyDumpFilename {
				require.Equal(t, 1, downloads)
				require.Len(t, messages, 4)
				require.Equal(t, "Attached JSONL:\n"+aiTestHistory, messages[2].Content)
			} else {
				require.Zero(t, downloads)
				require.Len(t, messages, 3)
			}

			require.Contains(t, sent, "\"\"\"\nSummary\n\"\"\"\n\nin ")
			require.Contains(t, sent, "210 tokens, 0.0000$")
		})
	}
}

func aiTestMessages(filename string, reply bool, size int, prompt string) (*tg.Message, *tg.Message, *tg.User) {
	self := &tg.User{ID: 1, FirstName: "Demo", LastName: "Operator", Username: "demo_operator"}
	peer := &tg.PeerUser{UserID: self.ID}
	command := &tg.Message{ID: 3, PeerID: peer, Out: true, Message: "!ai\n" + prompt}

	var replied *tg.Message

	if filename != "" {
		media := &tg.MessageMediaDocument{Document: &tg.Document{ID: 7, Size: int64(size),
			Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: filename}}}}
		if reply {
			replied = &tg.Message{ID: 2, PeerID: peer, Message: "Private caption", Media: media}
			replied.SetFwdFrom(tg.MessageFwdHeader{FromName: "Source user", Date: 100})
			command.ReplyTo = &tg.MessageReplyHeader{ReplyToMsgID: replied.ID}
		} else {
			command.Media = media
		}
	}

	return command, replied, self
}

func runTestAICommand(
	t *testing.T, command, replied *tg.Message, self *tg.User, data []byte, ai *aiservice.Service,
) (string, int) {
	t.Helper()

	var sent string

	var downloads int

	api := tg.NewClient(tgmock.Invoker(func(request bin.Encoder) (bin.Encoder, error) {
		switch request := request.(type) {
		case *tg.MessagesGetMessagesRequest:
			assert.NotNil(t, replied)

			return &tg.MessagesMessages{Messages: []tg.MessageClass{replied}}, nil
		case *tg.UploadGetFileRequest:
			downloads++

			assert.Equal(t, &tg.InputDocumentFileLocation{ID: 7}, request.Location)

			return &tg.UploadFile{Type: &tg.StorageFileUnknown{}, Bytes: data}, nil
		case *tg.MessagesSendMessageRequest:
			sent = request.Message

			return &tg.UpdateShortSentMessage{ID: 4}, nil
		default:
			return nil, errors.Newf("unexpected Telegram request %T", request)
		}
	}))
	entities := &tg.Entities{Users: map[int64]*tg.User{self.ID: self}}
	ctx := ext.NewContext(t.Context(), api, nil, self, message.NewSender(api), entities, false)
	update := &ext.Update{EffectiveMessage: types.ConstructMessage(command),
		Entities: entities, UpdateClass: &tg.UpdateNewMessage{Message: command}}
	presentation := Presentation{telegramAPI: api, aiService: ai}
	presentation.router = map[string]messageProcessor{"ai": {executor: presentation.aiCommand, rawText: true}}

	err := presentation.route(ctx, update)
	require.NoError(t, err)

	return sent, downloads
}

func aiTestZIP(t *testing.T, filename, content string) []byte {
	t.Helper()

	var output bytes.Buffer

	archive := zip.NewWriter(&output)
	entry, err := archive.Create(filename)
	require.NoError(t, err)
	_, err = entry.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, archive.Close())

	return output.Bytes()
}

func TestReadHistoryZIPRejectsOversizedEntry(t *testing.T) {
	t.Parallel()

	data := aiTestZIP(t, historyJSONLFilename, strings.Repeat("x", maxAIHistorySize+1))
	_, err := readHistoryZIP(data)
	require.ErrorContains(t, err, "uncompressed history exceeds")
}

func TestSplitAIAnswer(t *testing.T) {
	t.Parallel()

	text := strings.Repeat("😀", 4000)
	parts := splitAIAnswer(text)
	require.Equal(t, text, strings.Join(parts, ""))

	for _, part := range parts {
		require.LessOrEqual(t, len(utf16.Encode([]rune(part))), 3500)
	}
}
