package application

import (
	"testing"

	"mesail.dev/tools/cli/command"
)

type told string

func (line told) Text() string {
	return "told " + string(line)
}

func telling() []command.Command {
	return []command.Command{{Name: "tell", Run: func(request command.Request) (command.Answer, error) {
		if err := request.Print(told("one")); err != nil {
			return command.Answer{}, err
		}
		return command.Answer{}, command.ExitCodes{}.Unavailable().Failure("done")
	}}}
}

func TestACommandCanPrintATextLineWhileItRuns(t *testing.T) {
	expect(t, start(telling(), "tell"), run{code: 8, output: "told one\n", errors: "mesail: done\n"})
}

func TestACommandCanPrintAJSONLineWhileItRuns(t *testing.T) {
	expect(t, start(telling(), "tell", "--json"), run{code: 8,
		output: "\"one\"\n{\"schema\":1,\"ok\":false,\"error\":{\"code\":\"unavailable\",\"message\":\"done\",\"field\":\"\"}}\n"})
}
