package audit

import (
	"fmt"
	"time"
)

type Auditor interface {
	Log(user string, action string)
}

type SimpleAuditor struct{}

func (sa *SimpleAuditor) Log(user string, action string) {
	fmt.Println("AUDIT - Action: ", action, "User: ", user, "Date: ", time.Now())
}	
