package main

import (
	"fmt"

	"test.com/methodwrap/service"
	auditWrapper "test.com/methodwrap/service/crosscutting/audit"
	cacheWrapper "test.com/methodwrap/service/crosscutting/caching"
)

func main() {
	ops := service.NewPersonService()
	aps := auditWrapper.NewPersonAuditWrapper(ops)
	ps := cacheWrapper.NewPersonCacheWrapper(aps)
	ps.Add("Alice", 30)
	ps.Add("Bob", 15)

	fmt.Println(ps.Info("Alice")) // Output: Alice is 30 years old.
	fmt.Println(ps.Info("Bob"))   // Output: Bob is 15 years old.

	isAdult, _ := ps.IsAdult("Alice")
	fmt.Println("Is Alice an adult?", isAdult) // Output: Is Alice an adult? true

	isAdult, _ = ps.IsAdult("Bob")
	fmt.Println("Is Bob an adult?", isAdult) // Output: Is Bob an adult? false

	obs := service.NewBotService()
	abs := auditWrapper.NewBotAuditWrapper(obs)
	bs := cacheWrapper.NewBotCacheWrapper(abs)
	bs.Add("Robo1", "X1000")
	bs.Add("Robo2", "Y2000")

	greet, _ := bs.Greet("Robo1")
	fmt.Println(greet) // Output: Beep boop! I am Robo1, model X1000

	greet, _ = bs.Greet("Robo2")
	fmt.Println(greet) // Output: Beep boop! I am Robo2, model Y2000

	fmt.Println(bs.Info("Robo1")) // Output: Bot Name: Robo1, Model: X1000
	fmt.Println(bs.Info("Robo2")) // Output: Bot Name: Robo2, Model: Y2000
}
