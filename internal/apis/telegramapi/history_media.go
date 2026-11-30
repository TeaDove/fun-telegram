package telegramapi

import (
	"strings"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/gotd/td/tg"
)

func historyMedia(media tg.MessageMediaClass) *tgdtos.Media {
	if media == nil {
		return nil
	}

	if _, empty := media.(*tg.MessageMediaEmpty); empty {
		return nil
	}

	output := &tgdtos.Media{Type: strings.ToLower(strings.TrimPrefix(media.TypeName(), "messageMedia"))}

	switch media := media.(type) {
	case *tg.MessageMediaPhoto:
		fillHistoryPhoto(output, media.Photo)

		output.Spoiler, output.TTLSeconds, output.LivePhoto = media.Spoiler, media.TTLSeconds, media.LivePhoto
		if media.Video != nil {
			appendHistoryMedia(output, &tg.MessageMediaDocument{Document: media.Video})
		}
	case *tg.MessageMediaDocument:
		fillHistoryDocument(output, media.Document)
		output.Spoiler, output.TTLSeconds = media.Spoiler, media.TTLSeconds
		output.Video, output.Round, output.Voice = output.Video || media.Video, output.Round || media.Round,
			output.Voice || media.Voice
	case *tg.MessageMediaWebPage:
		fillHistoryWebPage(output, media.Webpage)
	case *tg.MessageMediaPoll:
		fillHistoryPoll(output, media)
	case *tg.MessageMediaPaidMedia:
		output.Details = map[string]any{historyMediaStarsKey: media.StarsAmount}
		for _, attachment := range media.ExtendedMedia {
			switch attachment := attachment.(type) {
			case *tg.MessageExtendedMedia:
				appendHistoryMedia(output, attachment.Media)
			case *tg.MessageExtendedMediaPreview:
				output.Attachments = append(output.Attachments, &tgdtos.Media{
					Type: "preview", Width: attachment.W, Height: attachment.H, Duration: float64(attachment.VideoDuration),
				})
			}
		}
	case *tg.MessageMediaGame:
		output.ID, output.Title = media.Game.ID, media.Game.Title

		output.Details = map[string]any{
			"short_name":               media.Game.ShortName,
			historyMediaDescriptionKey: media.Game.Description,
		}
		if media.Game.Photo != nil {
			appendHistoryMedia(output, &tg.MessageMediaPhoto{Photo: media.Game.Photo})
		}

		if media.Game.Document != nil {
			appendHistoryMedia(output, &tg.MessageMediaDocument{Document: media.Game.Document})
		}
	case *tg.MessageMediaDice:
		output.Emoji = media.Emoticon
		output.Details = map[string]any{"value": media.Value}
	default:
		output.Details = historyMediaDetails(media)
	}

	return output
}

func appendHistoryMedia(output *tgdtos.Media, media tg.MessageMediaClass) {
	attachment := historyMedia(media)
	if attachment != nil {
		output.Attachments = append(output.Attachments, attachment)
	}
}

func fillHistoryPhoto(output *tgdtos.Media, photo tg.PhotoClass) {
	switch photo := photo.(type) {
	case *tg.PhotoEmpty:
		output.ID = photo.ID
	case *tg.Photo:
		output.ID, output.Date, output.HasStickers = photo.ID, photo.Date, photo.HasStickers
		for _, variant := range photo.Sizes {
			width, height, size := historyPhotoSize(variant)
			if width*height > output.Width*output.Height ||
				width*height == output.Width*output.Height && int64(size) > output.Size {
				output.Width, output.Height, output.Size = width, height, int64(size)
			}
		}
	}
}

func historyPhotoSize(variant tg.PhotoSizeClass) (int, int, int) {
	switch variant := variant.(type) {
	case *tg.PhotoSize:
		return variant.W, variant.H, variant.Size
	case *tg.PhotoCachedSize:
		return variant.W, variant.H, len(variant.Bytes)
	case *tg.PhotoSizeProgressive:
		size := 0
		for _, value := range variant.Sizes {
			size = max(size, value)
		}

		return variant.W, variant.H, size
	default:
		return 0, 0, 0
	}
}

func fillHistoryDocument(output *tgdtos.Media, document tg.DocumentClass) {
	switch document := document.(type) {
	case *tg.DocumentEmpty:
		output.ID = document.ID
	case *tg.Document:
		output.ID, output.Date, output.MIMEType, output.Size = document.ID, document.Date, document.MimeType, document.Size
		fillHistoryDocumentAttributes(output, document.Attributes)
	}
}

func fillHistoryDocumentAttributes(output *tgdtos.Media, attributes []tg.DocumentAttributeClass) {
	for _, attribute := range attributes {
		switch attribute := attribute.(type) {
		case *tg.DocumentAttributeFilename:
			output.FileName = attribute.FileName
		case *tg.DocumentAttributeImageSize:
			output.Width, output.Height = attribute.W, attribute.H
		case *tg.DocumentAttributeVideo:
			output.Video, output.Round = true, output.Round || attribute.RoundMessage
			output.Width, output.Height, output.Duration = attribute.W, attribute.H, attribute.Duration
		case *tg.DocumentAttributeAudio:
			output.Audio, output.Voice = true, output.Voice || attribute.Voice
			output.Duration, output.Title, output.Performer = float64(attribute.Duration), attribute.Title, attribute.Performer
		case *tg.DocumentAttributeAnimated:
			output.Animated = true
		case *tg.DocumentAttributeSticker:
			output.Sticker, output.Emoji = true, attribute.Alt
		case *tg.DocumentAttributeCustomEmoji:
			output.CustomEmoji, output.Emoji = true, attribute.Alt
		case *tg.DocumentAttributeHasStickers:
			output.HasStickers = true
		}
	}
}
