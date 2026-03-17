package callbacks

import (
	"context"
	"fmt"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
)

func ListFolders(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		if update.CallbackQuery.Data != "fl" {
			return
		}

		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		folders, err := a.ListFolders(userID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		if len(folders) == 0 {
			_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
				ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
				MessageID: update.CallbackQuery.Message.Message.ID,
				Text:      "você ainda não possui pastas",
			})
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
			})
			return
		}

		var rows [][]models.InlineKeyboardButton
		text := "📂 Suas pastas\n\n"

		for _, f := range folders {
			text += fmt.Sprintf("• %s — banca %.2f\n", f.Name, f.InitialBankroll)
			rows = append(rows, []models.InlineKeyboardButton{
				{
					Text:         fmt.Sprintf("📂 %s", f.Name),
					CallbackData: fmt.Sprintf("f:%s", f.ID),
				},
			})
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text:      text,
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: rows,
			},
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}
