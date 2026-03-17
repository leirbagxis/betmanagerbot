package telegram

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
)

type Bot struct {
	api *bot.Bot
}

func New(token string, a *app.App) (*Bot, error) {
	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {}),
	}

	api, err := bot.New(token, opts...)
	if err != nil {
		return nil, err
	}

	r := NewRouter(api, a)
	r.Register()

	return &Bot{
		api: api,
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	b.api.Start(ctx)
}
