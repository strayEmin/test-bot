package telegram

import (
	"context"

	"gopkg.in/telebot.v3"
)

type RegistrationService interface {
	HandleCommandStart(ctx context.Context, username string, userId int64) (string, error)
	HandleMessage(ctx context.Context, userId int64, message string) (string, error)
}

type Deps struct {
	RegistrationService RegistrationService
}

type Handler struct {
	bot *telebot.Bot

	registration RegistrationService
}

func NewHandler(bot *telebot.Bot, deps Deps) Handler {
	return Handler{
		bot:          bot,
		registration: deps.RegistrationService,
	}
}

func (h Handler) RegisterRoutes() {
	h.bot.Handle("/start", h.HandleStart)
	h.bot.Handle(telebot.OnText, h.HandleText)
}

func (h Handler) HandleStart(c telebot.Context) error {
	ctx := context.Background()
	userID := c.Sender().ID
	username := c.Sender().Username

	reply, err := h.registration.HandleCommandStart(ctx, username, userID)
	if err != nil {
		return c.Send("Ошибка, попробуй позже.")
	}

	return c.Send(reply)
}

func (h Handler) HandleText(c telebot.Context) error {
	ctx := context.Background()
	userID := c.Sender().ID
	text := c.Text()

	reply, err := h.registration.HandleMessage(ctx, userID, text)
	if err != nil {
		return c.Send("Ошибка, попробуй позже.")
	}

	return c.Send(reply)
}
