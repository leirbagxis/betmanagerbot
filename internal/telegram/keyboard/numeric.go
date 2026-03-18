package keyboard

import (
	"fmt"

	"github.com/go-telegram/bot/models"
)

func StakeEditor(folderID, entryID, current string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "1", CallbackData: fmt.Sprintf("esk:%s:%s:1", folderID, entryID)},
				{Text: "2", CallbackData: fmt.Sprintf("esk:%s:%s:2", folderID, entryID)},
				{Text: "3", CallbackData: fmt.Sprintf("esk:%s:%s:3", folderID, entryID)},
			},
			{
				{Text: "4", CallbackData: fmt.Sprintf("esk:%s:%s:4", folderID, entryID)},
				{Text: "5", CallbackData: fmt.Sprintf("esk:%s:%s:5", folderID, entryID)},
				{Text: "6", CallbackData: fmt.Sprintf("esk:%s:%s:6", folderID, entryID)},
			},
			{
				{Text: "7", CallbackData: fmt.Sprintf("esk:%s:%s:7", folderID, entryID)},
				{Text: "8", CallbackData: fmt.Sprintf("esk:%s:%s:8", folderID, entryID)},
				{Text: "9", CallbackData: fmt.Sprintf("esk:%s:%s:9", folderID, entryID)},
			},
			{
				{Text: "0", CallbackData: fmt.Sprintf("esk:%s:%s:0", folderID, entryID)},
				{Text: ".", CallbackData: fmt.Sprintf("esk:%s:%s:dot", folderID, entryID)},
				{Text: "⌫", CallbackData: fmt.Sprintf("esk:%s:%s:del", folderID, entryID)},
			},
			{
				{Text: "⏎", CallbackData: fmt.Sprintf("esk:%s:%s:ok", folderID, entryID)},
				{Text: "↩️", CallbackData: fmt.Sprintf("e:%s:%s", folderID, entryID)},
			},
		},
	}
}

func OddEditor(folderID, entryID, current string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "1", CallbackData: fmt.Sprintf("eok:%s:%s:1", folderID, entryID)},
				{Text: "2", CallbackData: fmt.Sprintf("eok:%s:%s:2", folderID, entryID)},
				{Text: "3", CallbackData: fmt.Sprintf("eok:%s:%s:3", folderID, entryID)},
			},
			{
				{Text: "4", CallbackData: fmt.Sprintf("eok:%s:%s:4", folderID, entryID)},
				{Text: "5", CallbackData: fmt.Sprintf("eok:%s:%s:5", folderID, entryID)},
				{Text: "6", CallbackData: fmt.Sprintf("eok:%s:%s:6", folderID, entryID)},
			},
			{
				{Text: "7", CallbackData: fmt.Sprintf("eok:%s:%s:7", folderID, entryID)},
				{Text: "8", CallbackData: fmt.Sprintf("eok:%s:%s:8", folderID, entryID)},
				{Text: "9", CallbackData: fmt.Sprintf("eok:%s:%s:9", folderID, entryID)},
			},
			{
				{Text: "0", CallbackData: fmt.Sprintf("eok:%s:%s:0", folderID, entryID)},
				{Text: ".", CallbackData: fmt.Sprintf("eok:%s:%s:dot", folderID, entryID)},
				{Text: "⌫", CallbackData: fmt.Sprintf("eok:%s:%s:del", folderID, entryID)},
			},
			{
				{Text: "⏎", CallbackData: fmt.Sprintf("eok:%s:%s:ok", folderID, entryID)},
				{Text: "↩️", CallbackData: fmt.Sprintf("e:%s:%s", folderID, entryID)},
			},
		},
	}
}
