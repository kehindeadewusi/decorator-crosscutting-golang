package caching

import (
	"fmt"

	"test.com/methodwrap/service"
	"test.com/methodwrap/structy"
)

type BotCacheWrapper struct{
	BotServiceInterface service.BotServiceInterface
	Cacher Cacheable
}

func NewBotCacheWrapper(botService service.BotServiceInterface) *BotCacheWrapper {
	return &BotCacheWrapper{
		BotServiceInterface: botService,
		Cacher: &SimpleCache{store: make(map[string]interface{})},
	}
}

func (aw *BotCacheWrapper) Add(name string, model string) error {
	bot, err := aw.BotServiceInterface.Add(name, model)
	// Audit logic after
	if err == nil {
		aw.Cacher.Add(bot, name)
	} 
	
	return err
}

func (aw *BotCacheWrapper) Get(name string) (structy.Bot, error) {
	// Audit logic before
	if cached, found := aw.Cacher.Get(name); found {
		if bot, ok := cached.(structy.Bot); ok {
			fmt.Println("system", "Cache hit for bot "+name)
			return bot, nil
		}
	}

	fmt.Println("system", "Cache miss for bot "+name)

	return aw.BotServiceInterface.Get(name)
}

func (aw *BotCacheWrapper) Info(name string) string {
	return aw.BotServiceInterface.Info(name)
}

func (aw *BotCacheWrapper) Greet(name string) (string, error) {
	greet, err := aw.BotServiceInterface.Greet(name)
	// Audit logic after
	if err == nil {
		aw.Cacher.Remove(name)
	} 
	
	return greet, err
}
