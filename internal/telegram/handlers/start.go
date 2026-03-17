package handlers

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func Start() bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		text := `📊 Bet Manager

Gerencie suas apostas de forma simples.

➕ /new Nome da pasta | banca
📂 /folders

Crie uma pasta para começar.`

		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   text,
		})
	}
}
