package server

import (
	"bytes"
	"encoding/json"
	"net/http"

	"mesail.dev/tools/cli/command"
)

type Request struct {
	Address     Address
	AccessToken string
}

func (request Request) Build(call Call) (*http.Request, error) {
	target, err := request.Address.Join(call.Segments)
	if err != nil {
		return nil, err
	}
	content, err := request.content(call.Body)
	if err != nil {
		return nil, request.unbuilt()
	}
	return request.prepared(call, target, content)
}

func (Request) content(body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	return json.Marshal(body)
}

func (request Request) prepared(call Call, target string, content []byte) (*http.Request, error) {
	prepared, err := http.NewRequest(call.Method, target, bytes.NewReader(content))
	if err != nil {
		return nil, request.unbuilt()
	}
	prepared.URL.RawQuery = call.Query.Encode()
	request.describe(prepared, content)
	request.sign(prepared)
	return prepared, nil
}

func (Request) describe(prepared *http.Request, content []byte) {
	if len(content) > 0 {
		prepared.Header.Set("Content-Type", "application/json")
	}
}

func (request Request) sign(prepared *http.Request) {
	if request.AccessToken != "" {
		prepared.Header.Set("Authorization", "Bearer "+request.AccessToken)
	}
}

func (Request) unbuilt() error {
	return command.ExitCodes{}.Unexpected().Failure("the request cannot be built")
}
