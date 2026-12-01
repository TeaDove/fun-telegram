package telegramapi

import (
	"context"

	"github.com/TeaDove/fun-telegram/internal/dtos/tgdtos"
	"github.com/cockroachdb/errors"
	"github.com/gotd/td/tg"
)

func aiUser(user *tg.User) tgdtos.Author {
	return tgdtos.Author{ID: user.ID, Name: userDisplayName(user), Username: user.Username}
}

func (r *Presentation) aiParticipants(
	ctx context.Context, c *Context, chat historyChat, arguments aiToolArguments,
) (aiParticipantPage, error) {
	if arguments.Offset < 0 || arguments.Limit < 1 || arguments.Limit > 200 {
		return aiParticipantPage{}, errors.New("participant offset or limit invalid")
	}

	switch input := chat.peer.(type) {
	case *tg.InputPeerChannel:
		return r.aiChannelParticipants(ctx, input, arguments)
	case *tg.InputPeerChat:
		response, err := r.telegramAPI.MessagesGetFullChat(ctx, input.ChatID)
		if err != nil {
			return aiParticipantPage{}, errors.Wrap(err, "read group participants")
		}

		full, ok := response.FullChat.(*tg.ChatFull)
		if !ok {
			return aiParticipantPage{}, errors.New("group participants unavailable")
		}

		participants, ok := full.Participants.(*tg.ChatParticipants)
		if !ok {
			return aiParticipantPage{}, errors.New("group participants hidden")
		}

		return aiBasicParticipants(participants, response.Users, arguments), nil
	default:
		users := []aiParticipant{{User: aiUser(c.extCtx.Self)}}
		if int64(chat.id) != c.extCtx.Self.ID {
			users = append(users, aiParticipant{User: tgdtos.Author{ID: int64(chat.id), Name: chat.name}})
		}

		page := aiParticipantPage{Total: len(users)}
		start := min(arguments.Offset, len(users))
		end := min(start+arguments.Limit, len(users))
		page.Participants, page.NextOffset = users[start:end], end

		return page, nil
	}
}

func (r *Presentation) aiChannelParticipants(
	ctx context.Context, input *tg.InputPeerChannel, arguments aiToolArguments,
) (aiParticipantPage, error) {
	response, err := r.telegramAPI.ChannelsGetParticipants(ctx, &tg.ChannelsGetParticipantsRequest{
		Channel: &tg.InputChannel{ChannelID: input.ChannelID, AccessHash: input.AccessHash},
		Filter:  &tg.ChannelParticipantsRecent{}, Offset: arguments.Offset, Limit: arguments.Limit,
	})
	if err != nil {
		return aiParticipantPage{}, errors.Wrap(err, "read channel participants")
	}

	participants, ok := response.(*tg.ChannelsChannelParticipants)
	if !ok {
		return aiParticipantPage{}, errors.New("channel participants unavailable")
	}

	page := aiParticipantPage{Total: participants.Count, NextOffset: arguments.Offset + len(participants.Participants)}

	users := aiParticipantUsers(participants.Users)
	for _, participant := range participants.Participants {
		var id int64

		switch participant := participant.(type) {
		case *tg.ChannelParticipant:
			id = participant.UserID
		case *tg.ChannelParticipantSelf:
			id = participant.UserID
		case *tg.ChannelParticipantAdmin:
			id = participant.UserID
		case *tg.ChannelParticipantCreator:
			id = participant.UserID
		}

		if id != 0 {
			user := users[id]
			user.ID = id
			page.Participants = append(page.Participants, aiParticipant{User: user})
		}
	}

	return page, nil
}

func aiParticipantUsers(users []tg.UserClass) map[int64]tgdtos.Author {
	output := make(map[int64]tgdtos.Author)

	for _, item := range users {
		if user, ok := item.(*tg.User); ok {
			output[user.ID] = aiUser(user)
		}
	}

	return output
}

func aiBasicParticipants(
	participants *tg.ChatParticipants, users []tg.UserClass, arguments aiToolArguments,
) aiParticipantPage {
	byID := aiParticipantUsers(users)
	page := aiParticipantPage{Total: len(participants.Participants)}
	start := min(arguments.Offset, page.Total)

	end := min(start+arguments.Limit, page.Total)
	for _, participant := range participants.Participants[start:end] {
		var (
			id   int64
			role string
		)

		switch participant := participant.(type) {
		case *tg.ChatParticipant:
			id, role = participant.UserID, "member"
		case *tg.ChatParticipantAdmin:
			id, role = participant.UserID, "admin"
		case *tg.ChatParticipantCreator:
			id, role = participant.UserID, "creator"
		}

		if id != 0 {
			user := byID[id]
			user.ID = id
			page.Participants = append(page.Participants, aiParticipant{User: user, Role: role})
		}
	}

	page.NextOffset = end

	return page
}
