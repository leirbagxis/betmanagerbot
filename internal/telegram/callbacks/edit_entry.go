package callbacks

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"betmanagerbot/internal/app"
	domain "betmanagerbot/internal/domain/bet"
	"betmanagerbot/internal/telegram/keyboard"
	"betmanagerbot/internal/telegram/render"
)

func EditEntryMenu(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "ee:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
			MessageID:   update.CallbackQuery.Message.Message.ID,
			Text:        "O que deseja editar?",
			ReplyMarkup: keyboard.EditEntryMenu(folderID, entryID),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryBack(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "eeb:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		showEntry(ctx, b, update, a, userID, folderID, entryID)
	}
}

func EditEntryName(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "een:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		err := a.StartEditEntry(userID, folderID, entryID, "name")
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.CallbackQuery.Message.Message.Chat.ID,
			Text:   "Digite o novo nome da entrada:",
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryDescription(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "eed:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		err := a.StartEditEntry(userID, folderID, entryID, "description")
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.CallbackQuery.Message.Message.Chat.ID,
			Text:   "Digite a nova descrição da entrada:",
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryStake(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "ees:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		if err := a.StartEditEntry(userID, folderID, entryID, "stake"); err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		_ = a.UpdateEditEntryBuffer(userID, "")

		details, err := a.ShowFolder(userID, folderID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		var current float64
		for _, e := range details.Entries {
			if e.ID == entryID {
				current = e.Stake
				break
			}
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text: fmt.Sprintf(
				"💰 Editando stake\n\nAtual: %.2f\n\nNovo: 0",
				current,
			),
			ReplyMarkup: keyboard.StakeEditor(folderID, entryID, ""),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryStakeKeyboard(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "esk:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 4 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		action := parts[3]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		session, err := a.GetEditEntry(userID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "sessão não encontrada",
				ShowAlert:       true,
			})
			return
		}

		buffer := session.Buffer

		switch action {
		case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
			buffer += action
		case "dot":
			if !strings.Contains(buffer, ".") {
				if buffer == "" {
					buffer = "0."
				} else {
					buffer += "."
				}
			}
		case "del":
			if len(buffer) > 0 {
				buffer = buffer[:len(buffer)-1]
			}
		case "ok":
			if buffer == "" {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            "informe um valor",
					ShowAlert:       true,
				})
				return
			}

			stake, err := strconv.ParseFloat(buffer, 64)
			if err != nil || stake <= 0 {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            "stake inválida",
					ShowAlert:       true,
				})
				return
			}

			if err := a.UpdateEntryStake(userID, entryID, stake); err != nil {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            err.Error(),
					ShowAlert:       true,
				})
				return
			}

			_ = a.CancelEditEntry(userID)
			showEntry(ctx, b, update, a, userID, folderID, entryID)

			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "stake atualizada",
			})
			return
		default:
			return
		}

		_ = a.UpdateEditEntryBuffer(userID, buffer)

		details, err := a.ShowFolder(userID, folderID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		var current float64
		for _, e := range details.Entries {
			if e.ID == entryID {
				current = e.Stake
				break
			}
		}

		display := buffer
		if display == "" {
			display = "0"
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text: fmt.Sprintf(
				"💰 Editando stake\n\nAtual: %.2f\n\nNovo: %s",
				current,
				display,
			),
			ReplyMarkup: keyboard.StakeEditor(folderID, entryID, buffer),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryOdd(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "eeo:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 3 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		if err := a.StartEditEntry(userID, folderID, entryID, "odd"); err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		_ = a.UpdateEditEntryBuffer(userID, "")

		details, err := a.ShowFolder(userID, folderID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		var current float64
		for _, e := range details.Entries {
			if e.ID == entryID {
				current = e.Odd
				break
			}
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text: fmt.Sprintf(
				"🎯 Editando odd\n\nAtual: %.2f\n\nNovo: 0",
				current,
			),
			ReplyMarkup: keyboard.OddEditor(folderID, entryID, ""),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func EditEntryOddKeyboard(a *app.App) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.CallbackQuery == nil {
			return
		}

		data := update.CallbackQuery.Data
		if !strings.HasPrefix(data, "eok:") {
			return
		}

		parts := strings.Split(data, ":")
		if len(parts) != 4 {
			return
		}

		folderID := parts[1]
		entryID := parts[2]
		action := parts[3]
		userID := fmt.Sprintf("%d", update.CallbackQuery.From.ID)

		session, err := a.GetEditEntry(userID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "sessão não encontrada",
				ShowAlert:       true,
			})
			return
		}

		buffer := session.Buffer

		switch action {
		case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
			buffer += action
		case "dot":
			if !strings.Contains(buffer, ".") {
				if buffer == "" {
					buffer = "0."
				} else {
					buffer += "."
				}
			}
		case "del":
			if len(buffer) > 0 {
				buffer = buffer[:len(buffer)-1]
			}
		case "ok":
			if buffer == "" {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            "informe um valor",
					ShowAlert:       true,
				})
				return
			}

			odd, err := strconv.ParseFloat(buffer, 64)
			if err != nil || odd < 1.01 {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            "odd inválida",
					ShowAlert:       true,
				})
				return
			}

			if err := a.UpdateEntryOdd(userID, entryID, odd); err != nil {
				_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
					CallbackQueryID: update.CallbackQuery.ID,
					Text:            err.Error(),
					ShowAlert:       true,
				})
				return
			}

			_ = a.CancelEditEntry(userID)
			showEntry(ctx, b, update, a, userID, folderID, entryID)

			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            "odd atualizada",
			})
			return
		default:
			return
		}

		_ = a.UpdateEditEntryBuffer(userID, buffer)

		details, err := a.ShowFolder(userID, folderID)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
				CallbackQueryID: update.CallbackQuery.ID,
				Text:            err.Error(),
				ShowAlert:       true,
			})
			return
		}

		var current float64
		for _, e := range details.Entries {
			if e.ID == entryID {
				current = e.Odd
				break
			}
		}

		display := buffer
		if display == "" {
			display = "0"
		}

		_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    update.CallbackQuery.Message.Message.Chat.ID,
			MessageID: update.CallbackQuery.Message.Message.ID,
			Text: fmt.Sprintf(
				"🎯 Editando odd\n\nAtual: %.2f\n\nNovo: %s",
				current,
				display,
			),
			ReplyMarkup: keyboard.OddEditor(folderID, entryID, buffer),
		})

		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
		})
	}
}

func showEntry(
	ctx context.Context,
	b *bot.Bot,
	update *models.Update,
	a *app.App,
	userID, folderID, entryID string,
) {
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
}
