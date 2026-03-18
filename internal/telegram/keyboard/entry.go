package keyboard

import (
	"fmt"

	"github.com/go-telegram/bot/models"
)

func EntriesList(folderID string, entryIDsAndNames [][2]string) *models.InlineKeyboardMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, len(entryIDsAndNames)+1)

	for _, item := range entryIDsAndNames {
		entryID := item[0]
		entryName := item[1]

		rows = append(rows, []models.InlineKeyboardButton{
			{
				Text:         fmt.Sprintf("🎯 %s", entryName),
				CallbackData: fmt.Sprintf("e:%s:%s", folderID, entryID),
			},
		})
	}

	rows = append(rows, []models.InlineKeyboardButton{
		{
			Text:         "🔙 Voltar para pasta",
			CallbackData: fmt.Sprintf("f:%s", folderID),
		},
	})

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: rows,
	}
}

func EntryDetails(folderID, entryID string, settled bool) *models.InlineKeyboardMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, 5)

	rows = append(rows, []models.InlineKeyboardButton{
		{
			Text:         "✏️ Editar",
			CallbackData: fmt.Sprintf("ee:%s:%s", folderID, entryID),
		},
	})

	if !settled {
		rows = append(rows, []models.InlineKeyboardButton{
			{
				Text:         "✅ Green",
				CallbackData: fmt.Sprintf("sg:%s:%s", folderID, entryID),
			},
			{
				Text:         "❌ Red",
				CallbackData: fmt.Sprintf("sr:%s:%s", folderID, entryID),
			},
		})

		rows = append(rows, []models.InlineKeyboardButton{
			{
				Text:         "⚪ Void",
				CallbackData: fmt.Sprintf("sv:%s:%s", folderID, entryID),
			},
		})
	}

	rows = append(rows, []models.InlineKeyboardButton{
		{
			Text:         "🗑 Deletar entrada",
			CallbackData: fmt.Sprintf("dc:%s:%s", folderID, entryID),
		},
	})

	rows = append(rows, []models.InlineKeyboardButton{
		{
			Text:         "🔙 Voltar para entradas",
			CallbackData: fmt.Sprintf("el:%s", folderID),
		},
	})

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: rows,
	}
}

func EditEntryMenu(folderID, entryID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "Nome",
					CallbackData: fmt.Sprintf("een:%s:%s", folderID, entryID),
				},
			},
			{
				{
					Text:         "Descrição",
					CallbackData: fmt.Sprintf("eed:%s:%s", folderID, entryID),
				},
			},
			{
				{
					Text:         "Stake",
					CallbackData: fmt.Sprintf("ees:%s:%s", folderID, entryID),
				},
			},
			{
				{
					Text:         "Odd",
					CallbackData: fmt.Sprintf("eeo:%s:%s", folderID, entryID),
				},
			},
			{
				{
					Text:         "🔙 Voltar",
					CallbackData: fmt.Sprintf("eeb:%s:%s", folderID, entryID),
				},
			},
		},
	}
}

func ConfirmDelete(folderID, entryID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{
					Text:         "✅ Confirmar",
					CallbackData: fmt.Sprintf("dd:%s:%s", folderID, entryID),
				},
				{
					Text:         "❌ Cancelar",
					CallbackData: fmt.Sprintf("e:%s:%s", folderID, entryID),
				},
			},
		},
	}
}
