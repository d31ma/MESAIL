package application

import "mesail.dev/tools/cli/command"

type Format interface {
	Print(data command.Data) error
	Succeed(answer command.Answer) error
	Refuse(failure command.Failure) error
}
