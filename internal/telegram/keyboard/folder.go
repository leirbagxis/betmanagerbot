package keyboard

import (
	"fmt"

	"github.com/go-telegram/bot/models"
)

func FolderDetails(folderID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "➕ Nova entrada",
					CallbackData: fmt.Sprintf("es:%s", folderID),
				},
				{
					Text:         "📋 Entradas",
					CallbackData: fmt.Sprintf("el:%s", folderID),
				},
			},
			{
				{
					Text:         "🔄 Atualizar",
					CallbackData: fmt.Sprintf("f:%s", folderID),
				},
				{
					Text:         "🔙 Pastas",
					CallbackData: "fl",
				},
			},
		},
	}
}
