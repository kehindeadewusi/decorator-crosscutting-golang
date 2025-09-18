package audit

import (
	"test.com/methodwrap/service"
	"test.com/methodwrap/structy"
)

type BotAuditWrapper struct{
	BotServiceInterface service.BotServiceInterface
	Auditor Auditor
}

func NewBotAuditWrapper(botService service.BotServiceInterface) *BotAuditWrapper {
	return &BotAuditWrapper{
		BotServiceInterface: botService,
		Auditor: &SimpleAuditor{},
	}
}

func (aw *BotAuditWrapper) Add(name string, model string) (structy.Bot, error) {
	// Audit logic before
	aw.Auditor.Log("system", "Adding bot "+name)
	bot, err := aw.BotServiceInterface.Add(name, model)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Successfully added bot "+name)
	} 
	
	return bot, err
}

func (aw *BotAuditWrapper) Get(name string) (structy.Bot, error) {
	// Audit logic before
	aw.Auditor.Log("system", "Getting bot "+name)
	bot, err := aw.BotServiceInterface.Get(name)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Successfully got bot "+name)
	} 
	
	return bot, err
}

func (aw *BotAuditWrapper) Info(name string) string {
	// Audit logic before
	aw.Auditor.Log("system", "Retrieving info for bot "+name)
	info := aw.BotServiceInterface.Info(name)
	// Audit logic after
	aw.Auditor.Log("system", "Retrieved info for bot "+name)
	return info
}

func (aw *BotAuditWrapper) Greet(name string) (string, error) {
	// Audit logic before
	aw.Auditor.Log("system", "Greeting bot "+name)
	greet, err := aw.BotServiceInterface.Greet(name)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Successfully greeted bot "+name)
	} 
	
	return greet, err
}
