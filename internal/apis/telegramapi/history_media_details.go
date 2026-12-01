package telegramapi

import (
	"bytes"
	"strconv"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/gotd/td/tg"
)

const (
	historyMediaTitleKey       = "title"
	historyMediaDescriptionKey = "description"
	historyMediaStarsKey       = "stars"
	historyMediaURLKey         = "url"
)

func historyMediaDetails(media tg.MessageMediaClass) map[string]any {
	switch media := media.(type) {
	case *tg.MessageMediaContact:
		return map[string]any{
			"phone": media.PhoneNumber, "first_name": media.FirstName, "last_name": media.LastName,
			"user_id": strconv.FormatInt(media.UserID, 10), "vcard": media.Vcard,
		}
	case *tg.MessageMediaGeo:
		return historyLocation(media.Geo)
	case *tg.MessageMediaGeoLive:
		return map[string]any{"location": historyLocation(media.Geo), "period": media.Period, "heading": media.Heading,
			"proximity_radius": media.ProximityNotificationRadius}
	case *tg.MessageMediaVenue:
		return map[string]any{"location": historyLocation(media.Geo),
			historyMediaTitleKey: media.Title, "address": media.Address,
			"provider": media.Provider, "venue_id": media.VenueID, "venue_type": media.VenueType}
	case *tg.MessageMediaInvoice:
		return map[string]any{
			historyMediaTitleKey: media.Title, historyMediaDescriptionKey: media.Description,
			"currency":     media.Currency,
			"total_amount": media.TotalAmount, "receipt_msg_id": media.ReceiptMsgID}
	case *tg.MessageMediaStory:
		return map[string]any{telegramPeerIDKey: strconv.FormatInt(int64(telegramPeerID(media.Peer)), 10), "id": media.ID}
	case *tg.MessageMediaGiveaway:
		return map[string]any{"channels": media.Channels, "countries": media.CountriesISO2, "quantity": media.Quantity,
			"months": media.Months, historyMediaStarsKey: media.Stars,
			historyMediaDescriptionKey: media.PrizeDescription, "until": media.UntilDate}
	case *tg.MessageMediaGiveawayResults:
		return map[string]any{"channel_id": strconv.FormatInt(media.ChannelID, 10), "message_id": media.LaunchMsgID,
			"winners": media.Winners, "winners_count": media.WinnersCount, "unclaimed": media.UnclaimedCount,
			"months": media.Months, historyMediaStarsKey: media.Stars,
			historyMediaDescriptionKey: media.PrizeDescription, "until": media.UntilDate}
	case *tg.MessageMediaToDo:
		return historyTodo(media)
	case *tg.MessageMediaVideoStream:
		details := map[string]any{"rtmp": media.RtmpStream}
		if call, ok := media.Call.(*tg.InputGroupCall); ok {
			details["call_id"] = strconv.FormatInt(call.ID, 10)
		}

		return details
	default:
		return nil
	}
}

func historyLocation(location tg.GeoPointClass) map[string]any {
	point, ok := location.(*tg.GeoPoint)
	if !ok {
		return nil
	}

	return map[string]any{"latitude": point.Lat, "longitude": point.Long, "accuracy_radius": point.AccuracyRadius}
}

func fillHistoryWebPage(output *tgdtos.Media, page tg.WebPageClass) {
	switch page := page.(type) {
	case *tg.WebPageEmpty:
		output.ID = page.ID
		output.Details = map[string]any{historyMediaURLKey: page.URL}
	case *tg.WebPagePending:
		output.ID, output.Date = page.ID, page.Date
		output.Details = map[string]any{historyMediaURLKey: page.URL}
	case *tg.WebPage:
		output.ID, output.Title, output.Duration = page.ID, page.Title, float64(page.Duration)
		output.Details = map[string]any{historyMediaURLKey: page.URL, historyMediaDescriptionKey: page.Description,
			"site": page.SiteName, "author": page.Author}
	}
}

func fillHistoryPoll(output *tgdtos.Media, media *tg.MessageMediaPoll) {
	output.ID = media.Poll.ID
	answers := make([]map[string]any, 0, len(media.Poll.Answers))

	for _, item := range media.Poll.Answers {
		answer, ok := item.(*tg.PollAnswer)
		if !ok {
			continue
		}

		details := map[string]any{"text": answer.Text.Text}
		for _, result := range media.Results.Results {
			if bytes.Equal(answer.Option, result.Option) {
				details["voters"], details["correct"], details["chosen"] = result.Voters, result.Correct, result.Chosen
			}
		}

		answers = append(answers, details)

		appendHistoryMedia(output, answer.Media)
	}

	output.Details = map[string]any{"question": media.Poll.Question.Text, "answers": answers,
		"total_voters": media.Results.TotalVoters, "closed": media.Poll.Closed, "quiz": media.Poll.Quiz,
		"multiple_choice": media.Poll.MultipleChoice}
	appendHistoryMedia(output, media.AttachedMedia)
}

func historyTodo(media *tg.MessageMediaToDo) map[string]any {
	items := make([]map[string]any, 0, len(media.Todo.List))
	for _, item := range media.Todo.List {
		entry := map[string]any{"id": item.ID, historyMediaTitleKey: item.Title.Text}
		for _, completion := range media.Completions {
			if completion.ID == item.ID {
				entry["completed_by"] = strconv.FormatInt(int64(telegramPeerID(completion.CompletedBy)), 10)
				entry["completed_at"] = completion.Date
			}
		}

		items = append(items, entry)
	}

	return map[string]any{historyMediaTitleKey: media.Todo.Title.Text, "items": items}
}
