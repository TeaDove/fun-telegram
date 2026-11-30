package telegramapi

import (
	"encoding/json"
	"testing"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/gotd/td/tg"
	"github.com/stretchr/testify/require"
)

func TestHistoryMedia(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		media tg.MessageMediaClass
		want  string
	}{
		{name: "absent", want: "null"},
		{name: "empty", media: &tg.MessageMediaEmpty{}, want: "null"},
		{name: "unsupported", media: &tg.MessageMediaUnsupported{}, want: `{"type":"unsupported"}`},
		{
			name: "photo",
			media: &tg.MessageMediaPhoto{Spoiler: true, TTLSeconds: 30, Photo: &tg.Photo{
				ID: 1 << 60, Date: 100, AccessHash: 42, FileReference: []byte("opaque reference"),
				Sizes: []tg.PhotoSizeClass{
					&tg.PhotoSize{W: 40, H: 30, Size: 100},
					&tg.PhotoSizeProgressive{W: 800, H: 600, Sizes: []int{2000, 1000}},
					&tg.PhotoCachedSize{W: 80, H: 60, Bytes: []byte("thumbnail")},
					&tg.PhotoStrippedSize{Bytes: []byte("preview")},
				},
			}},
			want: `{"type":"photo","id":"1152921504606846976","date":100,"width":800,"height":600,` +
				`"size":2000,"spoiler":true,"ttl_seconds":30}`,
		},
		{
			name: "empty photo", media: &tg.MessageMediaPhoto{Photo: &tg.PhotoEmpty{ID: 1}},
			want: `{"type":"photo","id":"1"}`,
		},
		{
			name: "file",
			media: &tg.MessageMediaDocument{Document: &tg.Document{
				ID: 1 << 60, Date: 100, Size: 32, MimeType: "text/plain", AccessHash: 42,
				FileReference: []byte("opaque reference"), Thumbs: []tg.PhotoSizeClass{
					&tg.PhotoCachedSize{Bytes: []byte("thumbnail")},
				},
				Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "sample.txt"}},
			}},
			want: `{"type":"document","id":"1152921504606846976","date":100,"size":32,` +
				`"mime_type":"text/plain","file_name":"sample.txt"}`,
		},
		{
			name: "voice",
			media: &tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeAudio{Voice: true, Duration: 12, Waveform: []byte("waveform")},
			}}},
			want: `{"type":"document","audio":true,"voice":true,"duration":12}`,
		},

		{
			name: "audio track",
			media: &tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeAudio{Duration: 60, Title: "Track", Performer: "Artist"},
			}}},
			want: `{"type":"document","audio":true,"duration":60,"title":"Track","performer":"Artist"}`,
		},
		{
			name: "round video",
			media: &tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeVideo{RoundMessage: true, W: 400, H: 400, Duration: 1.25},
			}}},
			want: `{"type":"document","video":true,"round":true,"width":400,"height":400,"duration":1.25}`,
		},
		{
			name: "sticker",
			media: &tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeSticker{Alt: "😀"}, &tg.DocumentAttributeAnimated{},
				&tg.DocumentAttributeImageSize{W: 512, H: 512},
			}}},
			want: `{"type":"document","sticker":true,"emoji":"😀","animated":true,"width":512,"height":512}`,
		},
		{
			name: "empty document", media: &tg.MessageMediaDocument{Document: &tg.DocumentEmpty{ID: 1}},
			want: `{"type":"document","id":"1"}`,
		},
		{
			name:  "pending webpage",
			media: &tg.MessageMediaWebPage{Webpage: &tg.WebPagePending{ID: 1, Date: 100}},
			want:  `{"type":"webpage","id":"1","date":100,"details":{"url":""}}`,
		},
		{
			name:  "zero coordinates",
			media: &tg.MessageMediaGeo{Geo: &tg.GeoPoint{}},
			want:  `{"type":"geo","details":{"latitude":0,"longitude":0,"accuracy_radius":0}}`,
		},
		{
			name: "dice", media: &tg.MessageMediaDice{Emoticon: "🎲", Value: 6},
			want: `{"type":"dice","emoji":"🎲","details":{"value":6}}`,
		},
		{
			name: "live photo", media: &tg.MessageMediaPhoto{
				LivePhoto: true, Photo: &tg.PhotoEmpty{ID: 1}, Video: &tg.DocumentEmpty{ID: 2},
			},
			want: `{"type":"photo","id":"1","live_photo":true,"attachments":[{"type":"document","id":"2"}]}`,
		},
		{
			name: "paid preview", media: &tg.MessageMediaPaidMedia{StarsAmount: 10,
				ExtendedMedia: []tg.MessageExtendedMediaClass{
					&tg.MessageExtendedMediaPreview{W: 400, H: 300, VideoDuration: 5},
					&tg.MessageExtendedMedia{Media: &tg.MessageMediaPhoto{Photo: &tg.PhotoEmpty{ID: 1}}},
				}},
			want: `{"type":"paidmedia","details":{"stars":10},"attachments":[` +
				`{"type":"preview","width":400,"height":300,"duration":5},{"type":"photo","id":"1"}]}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(historyMedia(test.media))
			require.NoError(t, err)
			require.JSONEq(t, test.want, string(data))
		})
	}
}

func TestHistoryPollMetadata(t *testing.T) {
	t.Parallel()

	media := historyMedia(&tg.MessageMediaPoll{
		Poll: tg.Poll{ID: 1, Quiz: true, Question: tg.TextWithEntities{Text: "Question"}, Answers: []tg.PollAnswerClass{
			&tg.PollAnswer{Text: tg.TextWithEntities{Text: "First"}, Option: []byte{1}},
			&tg.PollAnswer{Text: tg.TextWithEntities{Text: "Second"}, Option: []byte{2}},
		}},
		Results: tg.PollResults{TotalVoters: 3, Results: []tg.PollAnswerVoters{
			{Option: []byte{2}, Voters: 2, Correct: true},
			{Option: []byte{1}, Voters: 1, Chosen: true},
		}},
	})
	data, err := json.Marshal(media)
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"poll","id":"1","details":{"question":"Question","quiz":true,"closed":false,`+
		`"multiple_choice":false,"total_voters":3,"answers":[`+
		`{"text":"First","voters":1,"correct":false,"chosen":true},`+
		`{"text":"Second","voters":2,"correct":true,"chosen":false}]}}`, string(data))
}

func TestHistoryMessageWithoutMedia(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(tgdtos.Message{PeerID: -1, ID: 1, Date: 1, Text: "Text"})
	require.NoError(t, err)
	require.NotContains(t, string(data), "media")
	require.NotContains(t, string(data), "grouped_id")
}
