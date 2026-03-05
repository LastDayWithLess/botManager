package transport

import (
	"botmanager/internal/service"
	"context"
	"fmt"
	"os"
	"time"

	"gopkg.in/telebot.v4"
)

type Bot struct {
	*telebot.Bot
	serv            *service.Service
	stackBotMessage Stack
}

func NewBot(serv *service.Service) (*Bot, error) {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("BOT_TOKEN environment variable not set")
	}

	pref := telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := telebot.NewBot(pref)
	if err != nil {
		return nil, err
	}

	return &Bot{Bot: b, serv: serv, stackBotMessage: *NewStack()}, nil
}

func (b *Bot) sendMessage(ctx context.Context, c telebot.Context, text string, opts ...interface{}) error {
	msg, err := b.Send(c.Sender(), text, opts...)
	if err != nil {
		return err
	}

	err = b.serv.CreateContextBot(ctx, c.Sender().ID, msg.ID)
	if err != nil {
		return err
	}

	b.stackBotMessage.Push(msg)
	return nil

}

func (b *Bot) updateMessage(ctx context.Context, c telebot.Context, text string, opts ...interface{}) error {
	if !b.stackBotMessage.IsEmpty() {
		lastMsg, err := b.stackBotMessage.Pop()
		if err != nil {
			return err
		}

		if text == lastMsg.Text {
			err = b.serv.CreateContextBot(ctx, c.Sender().ID, lastMsg.ID)
			if err != nil {
				return err
			}

			b.stackBotMessage.Push(lastMsg)
			return nil
		}

		msg, err := b.Edit(lastMsg, text, opts...)

		err = b.serv.CreateContextBot(ctx, c.Sender().ID, lastMsg.ID)
		if err != nil {
			return err
		}
		b.stackBotMessage.Push(msg)

		return err
	}
	return b.sendMessage(ctx, c, text, opts...)
}

func (b *Bot) sendWithReplyKeyboard(ctx context.Context, c telebot.Context, text string, markup *telebot.ReplyMarkup) error {
	for !b.stackBotMessage.IsEmpty() {
		b.stackBotMessage.Pop()
		// b.Delete(msg)
	}

	msg, err := b.Send(c.Sender(), text, markup)
	if err != nil {
		return err
	}

	err = b.serv.CreateContextBot(ctx, c.Sender().ID, msg.ID)
	if err != nil {
		return err
	}

	b.stackBotMessage.Push(msg)

	return nil
}

func (b *Bot) registerMarkup(ctx context.Context, c telebot.Context, msgInfo *service.MessageInfo) error {
	var menu *telebot.ReplyMarkup

	switch msgInfo.KeyboardType {
	case "inline":
		btn := telebot.InlineButton{
			Unique: "register_btn_user",
			Text:   msgInfo.KeyboardText,
		}
		menu = &telebot.ReplyMarkup{
			InlineKeyboard: [][]telebot.InlineButton{{btn}},
		}

		return b.updateMessage(ctx, c, msgInfo.Message, menu)

	case "reply":
		btn := telebot.ReplyButton{
			Text: msgInfo.KeyboardText,
		}
		if msgInfo.KeyboardText == "Отправить номер" {
			btn.Contact = true
		}
		menu = &telebot.ReplyMarkup{
			ReplyKeyboard:  [][]telebot.ReplyButton{{btn}},
			ResizeKeyboard: true,
		}

		return b.sendWithReplyKeyboard(ctx, c, msgInfo.Message, menu)

	case "remove":
		menu = &telebot.ReplyMarkup{
			RemoveKeyboard: true,
		}

		msg := b.stackBotMessage.Peek()
		if msg == nil {
			return nil
		}
		return b.sendWithReplyKeyboard(ctx, c, msgInfo.Message, menu)
	default:
		return b.updateMessage(ctx, c, msgInfo.Message, menu)
	}
}

func (b *Bot) registerButton() *telebot.InlineButton {
	return &telebot.InlineButton{
		Unique: "register_btn_user",
		Text:   "Регистрация",
	}
}

func (b *Bot) RegisterHandlers() {
	b.Handle("/start", b.handleStart)
	b.Handle(b.registerButton(), b.handleRegister)
	b.Handle(telebot.OnText, b.handleRegister)
	b.Handle(telebot.OnContact, b.handleRegister)
}

func (b *Bot) handleStart(c telebot.Context) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	isManager, err := b.serv.IsManager(ctx, c.Sender().ID)
	if err != nil {
		return err
	}

	if isManager {
		return c.Send("You manager")
	} else {

		existUser, err := b.serv.ExistsUser(ctx, c.Sender().ID)
		if err != nil {
			return err
		}

		if existUser {
			return b.updateMessage(ctx, c, "Вы уже зарегестрированы")
		}

		btnRegister := b.registerButton()
		inlineKeys := [][]telebot.InlineButton{
			{*btnRegister},
		}

		menu := &telebot.ReplyMarkup{
			InlineKeyboard: inlineKeys,
			ResizeKeyboard: true,
		}

		msg, err := b.Send(c.Sender(), "Привет, давай пройдем регистрацию", menu)
		if err != nil {
			return err
		}

		if b.stackBotMessage.IsEmpty() {
			msgIDContext, err := b.serv.GetContextBot(ctx, c.Sender().ID)
			if err == nil {
				restoredMsg := &RestoredMessage{
					ID: msgIDContext,
					Chat: &telebot.Chat{
						ID: c.Sender().ID,
					},
				}
			}
		}

		b.stackBotMessage.Push(msg)

		return err
	}
}

func (b *Bot) handleRegister(c telebot.Context) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// c.Delete()

	userID := c.Sender().ID
	username := c.Sender().Username
	text := c.Text()

	var msgInfo *service.MessageInfo
	var err error

	if c.Callback() != nil {
		existUser, err := b.serv.ExistsUser(ctx, c.Sender().ID)
		if err != nil {
			return err
		}

		if existUser {
			return b.updateMessage(ctx, c, "Вы уже зарегестрированы")
		}

		msgInfo, err = b.serv.CallbackProcessing(ctx, userID, username)
	} else {
		msg := b.stackBotMessage.Peek()
		if msg != nil {
			if msg.ReplyMarkup != nil {
				if msg.ReplyMarkup.InlineKeyboard != nil {
					return nil
				}
			}
		}

		if c.Message().Contact != nil {
			msgInfo, err = b.serv.TextProcessing(ctx, userID, c.Message().Contact.PhoneNumber)
		} else {
			msgInfo, err = b.serv.TextProcessing(ctx, userID, text)
		}
	}

	if err != nil {
		return nil
	}

	if msgInfo.KeyboardType != "" {
		return b.registerMarkup(ctx, c, msgInfo)
	}

	return b.updateMessage(ctx, c, msgInfo.Message)
}
