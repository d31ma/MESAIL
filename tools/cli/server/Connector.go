package server

import (
	"net/http"
	"time"
)

type Connector struct {
	Timeout time.Duration
}

func (Connector) Patient() Connector {
	const timeout = 30 * time.Second
	return Connector{Timeout: timeout}
}

func (connector Connector) Connect(address Address, accessToken string) Client {
	return Client{Address: address, HTTP: connector.direct(), AccessToken: accessToken}
}

func (connector Connector) direct() *http.Client {
	return &http.Client{
		Transport:     &http.Transport{Proxy: nil},
		Timeout:       connector.Timeout,
		CheckRedirect: connector.stay,
	}
}

func (Connector) stay(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}
