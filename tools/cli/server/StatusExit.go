package server

import (
	"net/http"

	"mesail.dev/tools/cli/command"
)

type StatusExit struct{}

func (statuses StatusExit) For(status int) command.ExitCode {
	return statuses.listed(status)
}

func (statuses StatusExit) listed(status int) command.ExitCode {
	chosen, known := statuses.table()[status]
	if !known {
		return command.ExitCodes{}.Unexpected()
	}
	return chosen
}

func (StatusExit) table() map[int]command.ExitCode {
	codes := command.ExitCodes{}
	return map[int]command.ExitCode{
		http.StatusBadRequest:            codes.Usage(),
		http.StatusUnauthorized:          codes.NotSignedIn(),
		http.StatusForbidden:             codes.NotAllowed(),
		http.StatusNotFound:              codes.NotFound(),
		http.StatusConflict:              codes.Conflict(),
		http.StatusRequestEntityTooLarge: codes.Usage(),
		http.StatusUnprocessableEntity:   codes.Usage(),
		http.StatusTooManyRequests:       codes.TooManyAttempts(),
		http.StatusBadGateway:            codes.Unavailable(),
		http.StatusServiceUnavailable:    codes.Unavailable(),
		http.StatusGatewayTimeout:        codes.Unavailable(),
	}
}
