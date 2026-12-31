package application

import "mesail.dev/tools/cli/command"

type Format interface {
	Succeed(answer command.Answer) error
	Refuse(failure command.Failure) error
}
