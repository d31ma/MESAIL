package server

import (
	"io"
	"net/http"
	"time"

	"mesail.dev/tools/cli/command"
)

type Client struct {
	Address     Address
	HTTP        *http.Client
	AccessToken string
}

func (client Client) Send(call Call, into any) error {
	request, err := Request{Address: client.Address, AccessToken: client.AccessToken}.Build(call)
	if err != nil {
		return err
	}
	response, err := client.answered(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return Response{Received: response}.Read(into)
}

func (client Client) Stream(call Call, longest time.Duration) (io.ReadCloser, error) {
	request, err := Request{Address: client.Address}.Build(call)
	if err != nil {
		return nil, err
	}
	response, err := client.lasting(longest).answered(request)
	if err != nil {
		return nil, err
	}
	return Response{Received: response}.Body()
}

func (client Client) lasting(longest time.Duration) Client {
	kept := *client.HTTP
	kept.Timeout = longest
	client.HTTP = &kept
	return client
}

func (client Client) answered(request *http.Request) (*http.Response, error) {
	response, err := client.HTTP.Do(request)
	if err != nil {
		return nil, command.ExitCodes{}.Unavailable().Failure("the server cannot be reached")
	}
	return response, nil
}
