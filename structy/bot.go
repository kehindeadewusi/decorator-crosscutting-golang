package structy

type Bot struct {
	Name string
	Model string
}

func NewBot(name, model string) Bot {
	return Bot{Name: name, Model: model}
}

func (b Bot) Greet() string {
	return "Beep boop! I am " + b.Name + ", model " + b.Model
}


func (b Bot) Info() string {
	return "Bot Name: " + b.Name + ", Model: " + b.Model
}
