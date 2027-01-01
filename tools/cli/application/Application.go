package application

import (
	"errors"
	"io"

	"mesail.dev/tools/cli/command"
)

type Application struct {
	Commands []command.Command
	Output   io.Writer
	Errors   io.Writer
}

func (application Application) Run(values []string) int {
	line := Line{}.Read(values)
	format := application.format(line)
	answer, err := application.respond(line, format)
	return application.finish(format, answer, err)
}

func (application Application) respond(line Line, format Format) (answer command.Answer, err error) {
	defer application.recovered(&err)
	chosen, request, err := Reader{Commands: application.Commands}.Read(line)
	if err != nil {
		return command.Answer{}, err
	}
	request.Print = format.Print
	return chosen.Run(request)
}

func (application Application) recovered(err *error) {
	if recover() != nil {
		*err = application.unexpected()
	}
}

func (application Application) format(line Line) Format {
	if line.JSON {
		return JSONFormat{Output: application.Output}
	}
	return TextFormat{Output: application.Output, Errors: application.Errors}
}

func (application Application) finish(format Format, answer command.Answer, err error) int {
	if err != nil {
		return application.refuse(format, application.known(err))
	}
	return application.succeed(format, answer)
}

func (application Application) succeed(format Format, answer command.Answer) int {
	return application.written(command.ExitCodes{}.Done().Number, format.Succeed(answer))
}

func (application Application) refuse(format Format, failure command.Failure) int {
	return application.written(failure.Exit, format.Refuse(failure))
}

func (application Application) known(err error) command.Failure {
	failure := application.unexpected()
	errors.As(err, &failure)
	return failure
}

func (Application) unexpected() command.Failure {
	exit := command.ExitCodes{}.Unexpected()
	return exit.Failure(exit.Meaning)
}

func (application Application) written(number int, err error) int {
	if err != nil {
		return application.unexpected().Exit
	}
	return number
}
