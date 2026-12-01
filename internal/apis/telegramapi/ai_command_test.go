package telegramapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/TeaDove/fun-telegram/internal/services/aiservice"
	"github.com/TeaDove/fun-telegram/internal/suppliers/llmsupplier"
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

const aiDemoPrompt = "Summarize the current chat in exactly one JSON object with three string fields: " +
	"release_code, ship_day, remaining_action. Use the latest decisions, not superseded plans. " +
	"The initial context contains no discussion messages; use the available tools to obtain them. " +
	"No markdown or extra text in the final answer."

const aiDemoSummary = `{"release_code":"cobalt","ship_day":"Friday","remaining_action":"final review"}`

type recordingSupplier struct {
	client    *llmsupplier.Client
	requests  []llmdtos.Request
	responses []llmdtos.Response
}

func (s *recordingSupplier) Complete(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	request.Messages = append([]llmdtos.Message(nil), request.Messages...)
	s.requests = append(s.requests, request)
	response, err := s.client.Complete(ctx, request)
	s.responses = append(s.responses, response)

	return response, err
}

func demoSupplier(t *testing.T) *recordingSupplier {
	t.Helper()

	address := os.Getenv("LLM_TEST_BASE_URL")

	model := os.Getenv("LLM_TEST_MODEL")
	if model == "" {
		model = "local-demo"
	}

	if address == "" {
		var calls atomic.Int32

		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.Header().Set("Content-Type", "application/json")

			if calls.Add(1) == 1 {
				_, err := writer.Write([]byte(`{"choices":[{"finish_reason":"tool_calls","message":{
"role":"assistant","content":"","tool_calls":[{"id":"call_history","type":"function",
"function":{"name":"get_history","arguments":"{\"limit\":50,\"before_id\":null}"}}]}}],
"usage":{"prompt_tokens":300,"completion_tokens":20}}`))
				assert.NoError(t, err)

				return
			}

			reply := map[string]any{"choices": []any{map[string]any{"finish_reason": "stop",
				"message": map[string]string{"role": "assistant", "content": aiDemoSummary}}},
				"usage": map[string]int{"prompt_tokens": 500, "completion_tokens": 40}}
			assert.NoError(t, json.NewEncoder(writer).Encode(reply))
		}))
		t.Cleanup(server.Close)
		address = server.URL
	}

	client, err := llmsupplier.New(llmsupplier.Config{BaseURL: address, Model: model, Protocol: "chat_completions",
		ReasoningEffort: "default", Temperature: new(0.0), MaxOutputTokens: 1024, Timeout: 3 * time.Minute})
	require.NoError(t, err)

	return &recordingSupplier{client: client}
}

func demoTelegram(t *testing.T) (*Presentation, *ext.Context, *ext.Update, *[]string, *int) {
	t.Helper()

	self := &tg.User{ID: 1, FirstName: "Operator"}
	users := []*tg.User{self, {ID: 2, FirstName: "Maintainer"}, {ID: 3, FirstName: "Engineer"},
		{ID: 4, FirstName: "Reviewer"}}
	group := &tg.Chat{ID: 2, Title: "Demo planning", Photo: &tg.ChatPhotoEmpty{}}
	source := &tg.PeerChat{ChatID: group.ID}
	records := []tg.MessageClass{
		&tg.Message{ID: 6, PeerID: source, FromID: &tg.PeerUser{UserID: 2},
			Message: "Final decision: release_code is cobalt. Ship Friday. Only remaining action: final review."},
		&tg.Message{ID: 5, PeerID: source, FromID: &tg.PeerUser{UserID: 3},
			Message: "Regression suite passes; both failing tests are fixed."},
		&tg.Message{ID: 4, PeerID: source, FromID: &tg.PeerUser{UserID: 4},
			Message: "Documentation is reviewed. Waiting for the final review."},
		&tg.Message{ID: 3, PeerID: source, FromID: &tg.PeerUser{UserID: 2},
			Message: "Earlier plan: release_code amber, ship Thursday."},
	}
	userClasses := make([]tg.UserClass, 0, len(users))
	userMap := make(map[int64]*tg.User)

	for _, user := range users {
		userClasses = append(userClasses, user)
		userMap[user.ID] = user
	}

	historyReads := new(int)
	sent := new([]string)
	api := tg.NewClient(tgmock.Invoker(func(request bin.Encoder) (bin.Encoder, error) {
		switch request := request.(type) {
		case *tg.MessagesGetHistoryRequest:
			*historyReads++

			require.LessOrEqual(t, request.OffsetID, 7)

			if request.OffsetID <= 3 {
				return &tg.MessagesMessages{}, nil
			}

			return &tg.MessagesMessages{Messages: records, Users: userClasses, Chats: []tg.ChatClass{group}}, nil
		case *tg.MessagesGetMessagesRequest:
			forwarded := &tg.Message{ID: 5, PeerID: source, FromID: &tg.PeerUser{UserID: 3}, Message: "Referenced message"}
			forwarded.SetFwdFrom(tg.MessageFwdHeader{FromName: "Source role", Date: 100})

			return &tg.MessagesMessages{Messages: []tg.MessageClass{forwarded}, Users: userClasses,
				Chats: []tg.ChatClass{group}}, nil
		case *tg.MessagesSendMessageRequest:
			*sent = append(*sent, request.Message)
			return &tg.UpdateShortSentMessage{ID: 8}, nil
		case *tg.MessagesGetFullChatRequest:
			return &tg.MessagesChatFull{FullChat: &tg.ChatFull{ID: group.ID, Participants: &tg.ChatParticipants{
				ChatID: group.ID, Participants: []tg.ChatParticipantClass{
					&tg.ChatParticipant{UserID: 2}, &tg.ChatParticipant{UserID: 3}, &tg.ChatParticipant{UserID: 4},
				}}}, Users: userClasses}, nil
		default:
			return nil, errors.Newf("unexpected Telegram request %T", request)
		}
	}))
	entities := &tg.Entities{Chats: map[int64]*tg.Chat{group.ID: group}, Users: userMap}
	command := &tg.Message{ID: 7, Out: true, PeerID: source, FromID: &tg.PeerUser{UserID: self.ID},
		Message: "!ai " + aiDemoPrompt}
	update := &ext.Update{EffectiveMessage: types.ConstructMessage(command), Entities: entities,
		UpdateClass: &tg.UpdateNewMessage{Message: command}}
	ctx := ext.NewContext(t.Context(), api, nil, self, message.NewSender(api), entities, false)

	return &Presentation{telegramAPI: api}, ctx, update, sent, historyReads
}

func TestAICommandToolWorkflow(t *testing.T) {
	t.Parallel()
	model := demoSupplier(t)
	service, err := aiservice.New(model, aiservice.Config{MaxRounds: 6, MaxToolCalls: 8, Timeout: 5 * time.Minute})
	require.NoError(t, err)
	presentation, ctx, update, sent, reads := demoTelegram(t)
	presentation.aiService = service
	presentation.router = map[string]messageProcessor{"ai": {executor: presentation.aiCommand, rawText: true}}

	t.Cleanup(func() { writeAITranscript(t, model, *sent) })

	err = presentation.route(ctx, update)
	require.NoError(t, err)
	require.Positive(t, *reads)
	require.GreaterOrEqual(t, len(model.requests), 2)
	require.Len(t, *sent, 1)
	require.Contains(t, (*sent)[0], "tokens, 0.0000$")
	body, _, found := strings.Cut(strings.TrimPrefix((*sent)[0], "\"\"\"\n"), "\n\"\"\"")
	require.True(t, found)
	require.JSONEq(t, aiDemoSummary, body)

	historyRequested := false

	var tokens int64
	for _, response := range model.responses {
		tokens += response.Usage.TotalTokens()
		for _, call := range response.Message.ToolCalls {
			historyRequested = historyRequested || call.Name == "get_history"
		}
	}

	require.True(t, historyRequested)
	require.Positive(t, tokens)
	require.Contains(t, (*sent)[0], formatHistoryCount(int(tokens))+" tokens")
}

func TestAIRawPrompt(t *testing.T) {
	t.Parallel()
	presentation, ctx, update, sent, _ := demoTelegram(t)
	model := demoSupplier(t)
	service, err := aiservice.New(model, aiservice.Config{MaxRounds: 4, MaxToolCalls: 4, Timeout: time.Minute})
	require.NoError(t, err)

	presentation.aiService = service
	presentation.router = map[string]messageProcessor{"ai": {executor: presentation.aiCommand, rawText: true}}
	prompt := "Preserve \"quotes\" and -q\nwith a second line"
	update.EffectiveMessage.Message.Message = "!ai\n" + prompt
	require.NoError(t, presentation.route(ctx, update))
	require.NotEmpty(t, *sent)
	require.Equal(t, prompt, model.requests[0].Messages[2].Content)
}

func TestAIReplyContextAndScope(t *testing.T) {
	t.Parallel()
	presentation, ctx, update, _, _ := demoTelegram(t)
	update.EffectiveMessage.ReplyTo = &tg.MessageReplyHeader{ReplyToMsgID: 5, QuoteText: "Quoted fragment"}
	current := historyChat{id: -2, name: "Demo planning", peer: &tg.InputPeerChat{ChatID: 2}}
	command := &Context{extCtx: ctx, update: update}
	data := presentation.aiContext(command, current)
	reply := data["replied_message"].(aiMessage)
	require.Equal(t, "Referenced message", reply.Message.Text)
	require.Equal(t, "Source role", reply.Forward["from_name"])
	require.Equal(t, "-2", data["reply"].(map[string]any)["peer_id"])
	_, err := presentation.aiGetMessage(t.Context(), command,
		historyChat{id: -3, peer: &tg.InputPeerChat{ChatID: 3}}, 5)
	require.ErrorContains(t, err, "current chat")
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

func writeAITranscript(t *testing.T, model *recordingSupplier, sent []string) {
	t.Helper()

	path := os.Getenv("LLM_TEST_TRANSCRIPT")
	if path == "" || len(model.requests) == 0 {
		return
	}

	var output strings.Builder
	output.WriteString(
		"# Local AI workflow\n\nAll chat data and participant IDs are fictional. Long lines are wrapped.\n\n",
	)

	tools, err := json.MarshalIndent(model.requests[0].Tools, "", "  ")
	require.NoError(t, err)
	output.WriteString("## Available tools\n\n")
	writeWrapped(&output, string(tools))

	previous := 0
	for index, request := range model.requests {
		for _, item := range request.Messages[previous:] {
			fmt.Fprintf(&output, "\n## %s\n\n", item.Role)
			writeWrapped(&output, item.Content)

			if item.ToolCallID != "" {
				fmt.Fprintf(&output, "\nTool call ID: %s\n", item.ToolCallID)
			}
		}

		if index >= len(model.responses) {
			break
		}

		response := model.responses[index]

		output.WriteString("\n## assistant\n\n")
		writeWrapped(&output, response.Message.Content)

		for _, call := range response.Message.ToolCalls {
			fmt.Fprintf(&output, "\nTool: %s (%s)\n\n", call.Name, call.ID)
			writeWrapped(&output, call.Arguments)
		}

		fmt.Fprintf(&output, "\nUsage: input=%d, output=%d, total=%d\n",
			response.Usage.InputTokens, response.Usage.OutputTokens, response.Usage.TotalTokens())

		previous = len(request.Messages) + 1
	}

	output.WriteString("\n## Telegram output\n\n")

	for _, text := range sent {
		writeWrapped(&output, text)
	}

	require.NoError(t, os.WriteFile(path, []byte(output.String()), 0600))
}

func writeWrapped(output *strings.Builder, text string) {
	for _, line := range strings.Split(text, "\n") {
		runes := []rune(line)
		for len(runes) > 120 {
			cut := 120
			for index := cut - 1; index > 0; index-- {
				if unicode.IsSpace(runes[index]) {
					cut = index + 1
					break
				}
			}

			output.WriteString(string(runes[:cut]) + "\n")
			runes = runes[cut:]
		}

		output.WriteString(string(runes) + "\n")
	}
}
