package server

import (
	"encoding/json"
	"io"
	"net/http"

	"mesail.dev/tools/cli/command"
)

type Refusal struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

func (refusal Refusal) Read(received *http.Response) command.Failure {
	return refusal.explained(received, StatusExit{}.For(received.StatusCode))
}

func (refusal Refusal) explained(received *http.Response, exit command.ExitCode) command.Failure {
	if received.StatusCode == http.StatusUnauthorized {
		return exit.Failure(exit.Meaning)
	}
	return refusal.sent(received.Body).failure(exit)
}

func (refusal Refusal) sent(body io.Reader) Refusal {
	const largest = 64 << 10
	if json.NewDecoder(io.LimitReader(body, largest)).Decode(&refusal) != nil {
		return Refusal{}
	}
	return refusal
}

func (refusal Refusal) failure(exit command.ExitCode) command.Failure {
	if refusal.Code == "" {
		return exit.Failure(exit.Meaning)
	}
	return command.Failure{Code: refusal.Code, Message: refusal.Message, Field: refusal.Field, Exit: exit.Number}
}
