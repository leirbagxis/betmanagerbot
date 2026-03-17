package callbacks

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
	"betmanagerbot/internal/telegram/keyboard"
	"betmanagerbot/internal/telegram/render"
)

func DeleteEntry(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data

		if strings.HasPrefix(data, "dc:") {
			parts := strings.Split(data, ":")
			if len(parts) != 3 {
				return
			}

			folderID := parts[1]
			entryID := parts[2]

			_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
				ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
				MessageID: update.CallbackQuery.Message.Message.ID,
				Text:      "Tem certeza que deseja deletar?\n\n⚠️ Essa ação não pode ser desfeita.",
				ReplyMarkup: keyboard.ConfirmDelete(
					folderID,
					entryID,
				),
			})

			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
			})
			return
		}

		if strings.HasPrefix(data, "dd:") {
			parts := strings.Split(data, ":")
			if len(parts) != 3 {
				return
			}

			folderID := parts[1]
			entryID := parts[2]
			userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

			err := a.DeleteEntry(app.DeleteEntryInput{
				UserID:  userID,
				EntryID: entryID,
			})
			if err != nil {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            err.Error(),
					ShowAlert:       true,
				})
				return
			}

			details, err := a.ShowFolder(userID, folderID)
			if err != nil {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            err.Error(),
					ShowAlert:       true,
				})
				return
			}

			text := render.FolderDetails(details)

			_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
				ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
				MessageID:   update.CallbackQuery.Message.Message.ID,
				Text:        text,
				ReplyMarkup: keyboard.FolderDetails(folderID),
			})

			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "Entrada apagada com sucesso.",
				ShowAlert:       true,
			})
			return
		}
	}
}
