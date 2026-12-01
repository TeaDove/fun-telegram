package container

import (
	"context"

	"github.com/cockroachdb/errors"
	"github.com/rs/zerolog"

	"github.com/TeaDove/fun-telegram/internal/apis/telegramapi"
	"github.com/TeaDove/fun-telegram/internal/services/aiservice"
	"github.com/TeaDove/fun-telegram/internal/services/analyticsservice"
	"github.com/TeaDove/fun-telegram/internal/suppliers/llmsupplier"
	"github.com/TeaDove/fun-telegram/internal/utils"
)

type Container struct {
	Presentation *telegramapi.Presentation
}

func NewContainer(ctx context.Context, settings utils.Settings) (Container, error) {
	analiticsService, err := analyticsservice.New()
	if err != nil {
		return Container{}, errors.WithStack(err)
	}

	protoClient, err := telegramapi.NewProtoClient(ctx, settings.Telegram)
	if err != nil {
		return Container{}, errors.WithStack(err)
	}

	supplier, err := llmsupplier.New(settings.LLM)
	if err != nil {
		return Container{}, err
	}

	aiService, err := aiservice.New(supplier, settings.AI)
	if err != nil {
		return Container{}, err
	}

	telegramPresentation := telegramapi.MustNewTelegramPresentation(protoClient, analiticsService, aiService)

	container := Container{telegramPresentation}

	zerolog.Ctx(ctx).Info().Msg("container.built")

	return container, nil
}
