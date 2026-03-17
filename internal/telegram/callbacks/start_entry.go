package callbacks

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
)

func StartEntry(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "es:") {
			return
		}

		folderID := strings.TrimPrefix(data, "es:")
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		message, err := a.StartCreateEntry(app.StartCreateEntryInput{
			UserID:   userID,
			FolderID: folderID,
		})
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.CallbackQuery.Message.Message.Chat.ID,
			Text:   message,
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "Fluxo iniciado",
		})
	}
}
