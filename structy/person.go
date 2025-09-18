package structy

import "strconv"

type Person struct {
	Name string
	Age  int
}

func NewPerson(name string, age int) Person {
	return Person{Name: name, Age: age}
}

func (p Person) Greet() string {
	return "Hello, my name is " + p.Name
}

func (p Person) IsAdult() bool {
	return p.Age >= 18
}

func (p *Person) HaveBirthday() {
	p.Age += 1
}

func (p Person) Info() string {
	return p.Name + " is " + strconv.Itoa(p.Age) + " years old."
}

