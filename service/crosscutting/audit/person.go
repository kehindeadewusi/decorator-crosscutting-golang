package audit

import (
	"fmt"

	"test.com/methodwrap/service"
	"test.com/methodwrap/structy"
)

type PersonAuditWrapper struct{
	PersonServiceInterface service.PersonServiceInterface
	Auditor Auditor
}


func NewPersonAuditWrapper(personService service.PersonServiceInterface) *PersonAuditWrapper {
	return &PersonAuditWrapper{
		PersonServiceInterface: personService,
		Auditor: &SimpleAuditor{},
	}
}

func (aw *PersonAuditWrapper) Add(name string, age int) (structy.Person, error) {
	// Audit logic before
	aw.Auditor.Log("system", "Adding person "+name)
	person, err := aw.PersonServiceInterface.Add(name, age)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Successfully added person "+name)
	} 
	
	return person, err
}

func (aw *PersonAuditWrapper) Get(name string) (structy.Person, error) {
	// Audit logic before
	aw.Auditor.Log("system", "Getting person "+name)
	person, err := aw.PersonServiceInterface.Get(name)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Successfully got person "+name)
	} 
	
	return person, err
}

func (aw *PersonAuditWrapper) Info(name string) string {
	info := aw.PersonServiceInterface.Info(name)
	// Audit logic after
	aw.Auditor.Log("system", "Retrieved info for person "+name)
	return info
}

func (aw *PersonAuditWrapper) IsAdult(name string) (bool, error) {
	isAdult, err := aw.PersonServiceInterface.IsAdult(name)
	// Audit logic after
	if err == nil {
		aw.Auditor.Log("system", "Checked if person "+name+" is adult: "+fmt.Sprint(isAdult))
	}
	
	return isAdult, err
}
