package telegram

import (
	"github.com/go-telegram/bot"

	"betmanagerbot/internal/app"
	"betmanagerbot/internal/telegram/callbacks"
	"betmanagerbot/internal/telegram/handlers"
)

type Router struct {
	bot *bot.Bot
	app *app.App
}

func NewRouter(b *bot.Bot, a *app.App) *Router {
	return &Router{
		bot: b,
		app: a,
	}
}

func (r *Router) Register() {
	r.bot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypePrefix, handlers.Start())
	r.bot.RegisterHandler(bot.HandlerTypeMessageText, "/new", bot.MatchTypePrefix, handlers.NewFolder(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeMessageText, "/folders", bot.MatchTypePrefix, handlers.ListFolders(r.app))

	r.bot.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, handlers.TextFlow(r.app))

	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "f:", bot.MatchTypePrefix, callbacks.OpenFolder(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "fl", bot.MatchTypeExact, callbacks.ListFolders(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "fd:", bot.MatchTypePrefix, callbacks.DeleteFolder(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "fdc:", bot.MatchTypePrefix, callbacks.DeleteFolder(r.app))

	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "es:", bot.MatchTypePrefix, callbacks.StartEntry(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "el:", bot.MatchTypePrefix, callbacks.ListEntries(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "e:", bot.MatchTypePrefix, callbacks.OpenEntry(r.app))

	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "ee:", bot.MatchTypePrefix, callbacks.EditEntryMenu(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "eeb:", bot.MatchTypePrefix, callbacks.EditEntryBack(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "een:", bot.MatchTypePrefix, callbacks.EditEntryName(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "eed:", bot.MatchTypePrefix, callbacks.EditEntryDescription(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "ees:", bot.MatchTypePrefix, callbacks.EditEntryStake(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "esk:", bot.MatchTypePrefix, callbacks.EditEntryStakeKeyboard(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "eeo:", bot.MatchTypePrefix, callbacks.EditEntryOdd(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "eok:", bot.MatchTypePrefix, callbacks.EditEntryOddKeyboard(r.app))

	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "sg:", bot.MatchTypePrefix, callbacks.SettleEntry(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "sr:", bot.MatchTypePrefix, callbacks.SettleEntry(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "sv:", bot.MatchTypePrefix, callbacks.SettleEntry(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "dc:", bot.MatchTypePrefix, callbacks.DeleteEntry(r.app))
	r.bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, "dd:", bot.MatchTypePrefix, callbacks.DeleteEntry(r.app))
}
