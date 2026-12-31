package application

import "mesail.dev/tools/cli/command"

type Success struct {
	Schema     int          `json:"schema"`
	Ok         bool         `json:"ok"`
	Data       command.Data `json:"data"`
	NextCursor string       `json:"nextCursor"`
}
