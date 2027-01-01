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

func (format TextFormat) Print(data command.Data) error {
	_, err := fmt.Fprintln(format.Output, data.Text())
	return err
}

func (format TextFormat) Succeed(answer command.Answer) error {
	return format.Print(answer.Data)
}

func (format TextFormat) Refuse(failure command.Failure) error {
	_, err := fmt.Fprintln(format.Errors, command.Tool{}.Name()+": "+command.Plain{}.Text(failure.Message))
	return err
}
