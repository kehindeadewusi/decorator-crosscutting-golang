package caching

import (
	"fmt"

	"test.com/methodwrap/service"
	"test.com/methodwrap/structy"
)

type PersonCacheWrapper struct{
	PersonServiceInterface service.PersonServiceInterface
	Cacher Cacheable
}


func NewPersonCacheWrapper(personService service.PersonServiceInterface) *PersonCacheWrapper {
	return &PersonCacheWrapper{
		PersonServiceInterface: personService,
		Cacher: &SimpleCache{store: make(map[string]interface{})},
	}
}
func (aw *PersonCacheWrapper) Add(name string, age int) (structy.Person, error) {
	person, err := aw.PersonServiceInterface.Add(name, age)
	// Audit logic after
	if err == nil {
		aw.Cacher.Add(person, name)
	} 

	return person, err
}

func (aw *PersonCacheWrapper) Get(name string) (structy.Person, error) {
	// Audit logic before
	if cached, found := aw.Cacher.Get(name); found {
		if person, ok := cached.(structy.Person); ok {
			fmt.Println("system", "Cache hit for person "+name)
			return person, nil
		}
	}

	fmt.Println("system", "Cache miss for person "+name)

	return aw.PersonServiceInterface.Get(name)
}

func (aw *PersonCacheWrapper) Info(name string) string {
	return aw.PersonServiceInterface.Info(name)
}

func (aw *PersonCacheWrapper) IsAdult(name string) (bool, error) {
	isAdult, err := aw.PersonServiceInterface.IsAdult(name)
	// Audit logic after, assuming isadult caused some changes
	if err == nil {
		aw.Cacher.Remove(name)
	}
	return isAdult, err
}
