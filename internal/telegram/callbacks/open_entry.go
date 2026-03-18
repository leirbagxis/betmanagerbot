package callbacks

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
	domain "betmanagerbot/internal/domain/bet"
	"betmanagerbot/internal/telegram/keyboard"
	"betmanagerbot/internal/telegram/render"
)

func OpenEntry(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "e:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		details, err := a.ShowFolder(userID, folderID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		var found *app.EntryView
		for i := range details.Entries {
			if details.Entries[i].ID == entryID {
				found = &details.Entries[i]
				break
			}
		}

		if found == nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "entrada não encontrada",
				ShowAlert:       true,
			})
			return
		}

		text := render.EntryDetails(details.Name, *found)

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
			MessageID:   update.CallbackQuery.Message.Message.ID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: keyboard.EntryDetails(folderID, entryID, found.Status != domain.StatusPending),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}
