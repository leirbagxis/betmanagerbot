package handlers

import (
	"context"
	"fmt"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
	"betmanagerbot/internal/telegram/keyboard"
	"betmanagerbot/internal/telegram/render"
)

func TextFlow(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil {
			return
		}

		text := update.Message.Text
		if text == "" {
			return
		}

		if text[0] == '/' {
			return
		}

		userID := fmt.Sprintf("%d", update.Message.From.ID)

		editSession, err := a.GetEditEntry(userID)
		if err == nil {
			switch editSession.Field {
			case "name":
				err := a.UpdateEntryName(userID, editSession.EntryID, text)
				if err != nil {
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: update.Message.Chat.ID,
						Text:   fmt.Sprintf("erro: %v", err),
					})
					return
				}

				_ = a.CancelEditEntry(userID)
				sendUpdatedEntry(ctx, b, update.Message.Chat.ID, a, userID, editSession.FolderID, editSession.EntryID)
				return

			case "description":
				err := a.UpdateEntryDescription(userID, editSession.EntryID, text)
				if err != nil {
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: update.Message.Chat.ID,
						Text:   fmt.Sprintf("erro: %v", err),
					})
					return
				}

				_ = a.CancelEditEntry(userID)
				sendUpdatedEntry(ctx, b, update.Message.Chat.ID, a, userID, editSession.FolderID, editSession.EntryID)
				return
			}
		}

		if _, err := a.GetCreateEntryDraft(userID); err == nil {
			result, err := a.ContinueCreateEntry(app.ContinueCreateEntryInput{
				UserID: userID,
				Value:  text,
			})
			if err != nil {
				_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: update.Message.Chat.ID,
					Text:   fmt.Sprintf("erro: %v", err),
				})
				return
			}

			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   result.PromptMessage,
			})
			return
		}

		result, err := a.ContinueCreateFolderFlow(app.ContinueCreateFolderInput{
			UserID: userID,
			Value:  text,
		})
		if err == nil {
			params := &bot.SendMessageParams{
				ChatID: update.Message.Chat.ID,
				Text:   result.PromptMessage,
			}

			if result.Done && result.CreatedFolder != nil {
				params.ReplyMarkup = openFolderKeyboard(result.CreatedFolder.ID)
			}

			_, _ = b.SendMessage(ctx, params)
			return
		}
	}
}

func sendUpdatedEntry(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	a *app.App,
	userID, folderID, entryID string,
) {
	details, err := a.ShowFolder(userID, folderID)
	if err != nil {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   fmt.Sprintf("erro: %v", err),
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

	if found != nil {
		entryText := render.EntryDetails(details.Name, *found)

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:      chatID,
			Text:        entryText,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: keyboard.EntryDetails(folderID, entryID, string(found.Status) != "pending"),
		})
	}
}
