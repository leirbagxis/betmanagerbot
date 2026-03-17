package handlers

import (
	"fmt"

	"github.com/go-telegram/bot/models"
)

func openFolderKeyboard(folderID string) *models.InlineKeyboardMarkup {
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
