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

func SettleEntry(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		var status domain.Status
		switch {
		case strings.HasPrefix(data, "sg:"):
			status = domain.StatusGreen
		case strings.HasPrefix(data, "sr:"):
			status = domain.StatusRed
		case strings.HasPrefix(data, "sv:"):
			status = domain.StatusVoid
		default:
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]

		_, err := a.SettleEntry(app.SettleEntryInput{
			UserID:  userID,
			EntryID: entryID,
			Status:  status,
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
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text:      text,
			ReplyMarkup: keyboard.EntryDetails(
				folderID,
				entryID,
				true,
			),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "entrada finalizada",
		})
	}
}
