package service

import (
	"fmt"

	"test.com/methodwrap/structy"
)

type PersonServiceInterface interface {
	Add(name string, age int) (structy.Person, error)
	Get(name string) (structy.Person, error)
	Info(name string) string
	IsAdult(name string) (bool, error)
}

type PersonService struct{
	store map[string]structy.Person
}

func NewPersonService() *PersonService {
	return &PersonService{
		store: make(map[string]structy.Person),
	}
}

func (ps *PersonService) Add(name string, age int) (structy.Person, error) {
	person := structy.Person{Name: name, Age: age}
	ps.store[name] = person
	return person, nil
}

func (ps *PersonService) Get(name string) (structy.Person, error) {
	person, exists := ps.store[name]
	if !exists {
		return structy.Person{}, fmt.Errorf("person not found")
	}
	return person, nil
}

func (ps *PersonService) Info(name string) string {
	person, err := ps.Get(name)
	if err != nil {
		return err.Error()
	}
	return person.Info()
}

func (ps *PersonService) IsAdult(name string) (bool, error) {
	person, err := ps.Get(name)
	if err != nil {
		return false, err
	}
	return person.IsAdult(), nil
}
