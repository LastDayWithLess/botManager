package transport

import "gopkg.in/telebot.v4"

type RestoredMessage struct {
	ID   int
	Chat *telebot.Chat
}

func (m *RestoredMessage) MessageSig() (int, int64) {
	return m.ID, m.Chat.ID
}
