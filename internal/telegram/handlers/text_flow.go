package handlers

import (
	"context"
	"fmt"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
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

		// Fluxo de criação de entrada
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

		// Fluxo de criação de pasta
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
				params.ReplyMarkup = folderCreatedKeyboard(result.CreatedFolder.ID)
			}

			_, _ = b.SendMessage(ctx, params)
			return
		}
	}
}

func folderCreatedKeyboard(folderID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "📂 Abrir pasta",
					CallbackData: fmt.Sprintf("f:%s", folderID),
				},
			},
		},
	}
}
