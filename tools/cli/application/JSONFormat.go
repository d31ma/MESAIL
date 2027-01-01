package application

import (
	"encoding/json"
	"io"

	"mesail.dev/tools/cli/command"
)

type JSONFormat struct {
	Output io.Writer
}

func (format JSONFormat) Print(data command.Data) error {
	return format.write(data)
}

func (format JSONFormat) Succeed(answer command.Answer) error {
	return format.write(Success{Schema: format.schema(), Ok: true, Data: answer.Data, NextCursor: answer.NextCursor})
}

func (format JSONFormat) Refuse(failure command.Failure) error {
	return format.write(Refusal{Schema: format.schema(), Error: failure})
}

func (JSONFormat) schema() int {
	return 1
}

func (format JSONFormat) write(document any) error {
	return json.NewEncoder(format.Output).Encode(document)
}
