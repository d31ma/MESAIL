package session

import "mesail.dev/tools/cli/keystore"

type Record struct {
	Server   string `json:"server"`
	Username string `json:"username"`
	Kept     bool   `json:"kept"`
}

func (record Record) Owner() keystore.Owner {
	return keystore.Owner{Server: record.Server, Person: record.Username}
}
