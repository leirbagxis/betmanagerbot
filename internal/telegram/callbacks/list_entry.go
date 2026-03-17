package callbacks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
	"betmanagerbot/internal/telegram/keyboard"
)

func ListEntries(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "el:") {
			return
		}

		folderID := strings.TrimPrefix(data, "el:")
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

		text := "📋 Entradas de hoje\n\n"
		today := time.Now().Format("2006-01-02")

		var pending []app.EntryView
		var settled []app.EntryView

		for _, e := range details.Entries {
			if e.CreatedAt.Format("2006-01-02") != today {
				continue
			}

			if string(e.Status) == "pending" {
				pending = append(pending, e)
			} else {
				settled = append(settled, e)
			}
		}

		entries := append(pending, settled...)
		items := make([][2]string, 0)

		for _, entry := range entries {
			items = append(items, [2]string{entry.ID, entry.Name})

			text += fmt.Sprintf(
				"%s %s\n%.2f @ %.2f • %.2f\n\n",
				statusEmoji(string(entry.Status)),
				entry.Name,
				entry.Stake,
				entry.Odd,
				entry.Profit,
			)
		}

		if len(entries) == 0 {
			text += "Nenhuma entrada registrada hoje."
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
			MessageID:   update.CallbackQuery.Message.Message.ID,
			Text:        text,
			ReplyMarkup: keyboard.EntriesList(folderID, items),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func statusEmoji(status string) string {
	switch status {
	case "green":
		return "🟢"
	case "red":
		return "🔴"
	case "void":
		return "⚪"
	case "pending":
		return "🕓"
	default:
		return "•"
	}
}
