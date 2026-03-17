package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
)

func ListFolders(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		userID := fmt.Sprintf("%d", update.Message.From.ID)

		folders, err := a.ListFolders(userID)
		if err != nil {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   err.Error(),
			})
			return
		}

		if len(folders) == 0 {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   "você ainda não possui pastas",
			})
			return
		}

		var rows [][]models.InlineKeyboardButton
		var text strings.Builder

		text.WriteString("📂 Suas pastas\n\n")

		for _, f := range folders {
			text.WriteString(fmt.Sprintf("• %s — banca %.2f\n", f.Name, f.InitialBankroll))

			rows = append(rows, []models.InlineKeyboardButton{
				{
					Text:         fmt.Sprintf("📂 %s", f.Name),
					CallbackData: fmt.Sprintf("f:%s", f.ID),
				},
			})
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   text.String(),
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: rows,
			},
		})
	}
}
