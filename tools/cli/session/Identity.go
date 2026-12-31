package session

import (
	"net/http"

	"mesail.dev/tools/cli/server"
)

type Identity struct {
	Client server.Client
}

func (identity Identity) SignIn(request SignInRequest) (Granted, error) {
	return identity.granted(request)
}

func (identity Identity) Refresh(key string) (Granted, error) {
	return identity.granted(KeyRequest{SessionKey: key}, "refresh")
}

func (identity Identity) Switch(key string, domain string) (Granted, error) {
	return identity.granted(DomainRequest{SessionKey: key, DomainID: domain}, "domain")
}

func (identity Identity) End(key string) error {
	return identity.Client.Send(identity.call(http.MethodDelete, KeyRequest{SessionKey: key}), nil)
}

func (identity Identity) granted(body any, further ...string) (Granted, error) {
	granted := Granted{}
	err := identity.Client.Send(identity.call(http.MethodPost, body, further...), &granted)
	return granted, err
}

func (Identity) call(method string, body any, further ...string) server.Call {
	return server.Call{Method: method, Segments: append([]string{"identity", "session"}, further...), Body: body}
}
