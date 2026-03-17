package handlers

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
)

func NewFolder(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil {
			return
		}

		userID := fmt.Sprintf("%d", update.Message.From.ID)
		text := strings.TrimSpace(update.Message.Text)

		if text == "/new" {
			err := a.StartCreateFolderFlow(userID)
			if err != nil {
				_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: update.Message.Chat.ID,
					Text:   err.Error(),
				})
				return
			}

			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   "Vamos criar uma nova pasta.\n\nDigite o nome da pasta.",
			})
			return
		}

		payload := strings.TrimSpace(strings.TrimPrefix(text, "/new"))

		if !strings.Contains(payload, "|") {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   "Use:\n/new Nome da pasta | banca\n\nExemplo:\n/new Kings League | 100",
			})
			return
		}

		parts := strings.Split(payload, "|")
		if len(parts) != 2 {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   "Formato inválido.",
			})
			return
		}

		name := strings.TrimSpace(parts[0])
		bankrollStr := strings.TrimSpace(parts[1])

		bankroll, err := strconv.ParseFloat(bankrollStr, 64)
		if err != nil {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   "Banca inválida.",
			})
			return
		}

		folder, err := a.CreateFolderAutoID(userID, name, bankroll)
		if err != nil {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   err.Error(),
			})
			return
		}

		msg := fmt.Sprintf(
			"📂 Pasta criada\n\n%s\nBanca inicial: %.2f",
			folder.Name,
			folder.InitialBankroll,
		)

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        msg,
			ReplyMarkup: openFolderKeyboard(folder.ID),
		})
	}
}
