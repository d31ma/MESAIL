package server

import (
	"encoding/json"
	"io"
	"net/http"

	"mesail.dev/tools/cli/command"
)

type Response struct {
	Received *http.Response
}

func (response Response) Read(into any) error {
	return response.judged(into)
}

func (response Response) Body() (io.ReadCloser, error) {
	return response.opened()
}

func (response Response) opened() (io.ReadCloser, error) {
	if !response.succeeded() {
		defer response.Received.Body.Close()
		return nil, Refusal{}.Read(response.Received)
	}
	return response.Received.Body, nil
}

func (response Response) judged(into any) error {
	if !response.succeeded() {
		return Refusal{}.Read(response.Received)
	}
	return response.filled(into)
}

func (response Response) filled(into any) error {
	if response.empty(into) {
		return nil
	}
	return response.decode(into)
}

func (response Response) succeeded() bool {
	return response.Received.StatusCode >= http.StatusOK && response.Received.StatusCode < http.StatusMultipleChoices
}

func (response Response) empty(into any) bool {
	return into == nil || response.Received.StatusCode == http.StatusNoContent
}

func (response Response) decode(into any) error {
	const largest = 16 << 20
	content, err := io.ReadAll(io.LimitReader(response.Received.Body, largest))
	if err != nil {
		return command.ExitCodes{}.Unavailable().Failure("the answer of the server stopped early")
	}
	return response.parse(content, into)
}

func (Response) parse(content []byte, into any) error {
	if json.Unmarshal(content, into) != nil {
		return command.ExitCodes{}.Unexpected().Failure("the answer of the server cannot be read")
	}
	return nil
}
