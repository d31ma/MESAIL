package adminread

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Person struct {
	PersonID    string `json:"personId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	DomainIDs   Names  `json:"domainIds"`
	State       string `json:"state"`
}

func (person Person) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s  %s", person.PersonID, person.Username, person.State,
		person.DisplayName, person.DomainIDs.Joined()))
}
