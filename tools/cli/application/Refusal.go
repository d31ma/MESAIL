package application

import "mesail.dev/tools/cli/command"

type Refusal struct {
	Schema int             `json:"schema"`
	Ok     bool            `json:"ok"`
	Error  command.Failure `json:"error"`
}
