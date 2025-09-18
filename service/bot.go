package service

import (
	"fmt"

	"test.com/methodwrap/structy"
)

type BotServiceInterface interface {
	Add(name, model string) (structy.Bot, error)
	Get(name string) (structy.Bot, error)
	Info(name string) string
	Greet(name string) (string, error)
}

type BotService struct{
	store map[string]structy.Bot
}

func NewBotService() *BotService {
	return &BotService{
		store: make(map[string]structy.Bot),
	}
}

func (bs *BotService) Add(name, model string) (structy.Bot, error) {
	bot := structy.Bot{Name: name, Model: model}
	bs.store[name] = bot
	return bot, nil
}

func (bs *BotService) Get(name string) (structy.Bot, error) {
	bot, exists := bs.store[name]
	if !exists {
		return structy.Bot{}, fmt.Errorf("bot not found")
	}
	return bot, nil
}

func (bs *BotService) Info(name string) string {
	bot, err := bs.Get(name)
	if err != nil {
		return err.Error()
	}
	return bot.Info()
}

func (bs *BotService) Greet(name string) (string, error) {
	bot, err := bs.Get(name)
	if err != nil {
		return "", err
	}
	return bot.Greet(), nil
}	
