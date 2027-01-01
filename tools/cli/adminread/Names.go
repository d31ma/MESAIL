package adminread

import (
	"encoding/json"
	"strings"
)

type Names []string

func (names Names) MarshalJSON() ([]byte, error) {
	return json.Marshal(append([]string{}, names...))
}

func (names Names) Joined() string {
	return strings.Join(names, ",")
}
