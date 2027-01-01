package draft

import (
	"cmp"
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/people"
)

type Checked struct {
	Address           string   `json:"address"`
	Role              string   `json:"role"`
	Kind              string   `json:"kind"`
	DisplayName       string   `json:"displayName"`
	AllowedDeliveries []string `json:"allowedDeliveries"`
}

func (Checked) Of(wanted Recipient, found people.Recipient) Checked {
	return Checked{
		Address:           wanted.Address,
		Role:              wanted.Role,
		Kind:              cmp.Or(found.Kind, "unknown"),
		DisplayName:       found.DisplayName,
		AllowedDeliveries: append([]string{}, found.AllowedDeliveries...),
	}
}

func (checked Checked) Line() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s  delivery: %s", checked.Role, checked.Address, checked.Kind,
		checked.DisplayName, strings.Join(checked.AllowedDeliveries, ", ")))
}
