package transport

import (
	"fmt"

	"gopkg.in/telebot.v4"
)

type Stack struct {
	items []*telebot.Message
}

func NewStack() *Stack {
	return &Stack{
		items: make([]*telebot.Message, 0),
	}
}

func (s *Stack) Push(item *telebot.Message) {
	s.items = append(s.items, item)
}

func (s *Stack) Pop() (*telebot.Message, error) {
	if s.IsEmpty() {
		return nil, fmt.Errorf("стек пуст")
	}

	index := len(s.items) - 1
	item := s.items[index]
	s.items = s.items[:index]

	return item, nil
}

func (s *Stack) Peek() *telebot.Message {
	if s.IsEmpty() {
		return nil
	}

	return s.items[len(s.items)-1]
}

func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}
