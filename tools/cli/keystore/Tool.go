package keystore

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

type Tool struct {
	Path    string
	Timeout time.Duration
}

func (tool Tool) Run(step Step) (Result, error) {
	limited, cancel := context.WithTimeout(context.Background(), tool.Timeout)
	defer cancel()
	return tool.started(limited, step)
}

func (tool Tool) started(limited context.Context, step Step) (Result, error) {
	const closingTime = time.Second
	var output, complaint bytes.Buffer
	command := exec.CommandContext(limited, tool.Path, step.Arguments...)
	command.Stdin = strings.NewReader(step.Input)
	command.Stdout = &output
	command.Stderr = &complaint
	command.WaitDelay = closingTime
	failure := command.Run()
	return tool.judged(Result{Output: output.String(), Complained: complaint.Len() > 0}, failure)
}

func (Tool) judged(result Result, failure error) (Result, error) {
	ended := &exec.ExitError{}
	switch {
	case errors.As(failure, &ended):
		result.Code = ended.ExitCode()
	case failure != nil:
		return Result{}, Failures{}.Unusable()
	}
	return result, nil
}
