package application

import (
	"fmt"
	"io"

	"mesail.dev/tools/cli/command"
)

type TextFormat struct {
	Output io.Writer
	Errors io.Writer
}

func (format TextFormat) Succeed(answer command.Answer) error {
	_, err := fmt.Fprintln(format.Output, answer.Data.Text())
	return err
}

func (format TextFormat) Refuse(failure command.Failure) error {
	_, err := fmt.Fprintln(format.Errors, command.Tool{}.Name()+": "+command.Plain{}.Text(failure.Message))
	return err
}
