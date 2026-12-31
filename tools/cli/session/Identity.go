package session

import (
	"net/http"

	"mesail.dev/tools/cli/server"
)

type Identity struct {
	Client server.Client
}

func (identity Identity) SignIn(request SignInRequest) (Granted, error) {
	return identity.granted(request, "session")
}

func (identity Identity) Refresh(key string) (Granted, error) {
	return identity.granted(KeyRequest{SessionKey: key}, "session", "refresh")
}

func (identity Identity) Switch(key string, domain string) (Granted, error) {
	return identity.granted(DomainRequest{SessionKey: key, DomainID: domain}, "session", "domain")
}

func (identity Identity) End(key string) error {
	return identity.Client.Send(identity.call(http.MethodDelete, KeyRequest{SessionKey: key}, "session"), nil)
}

func (identity Identity) granted(body any, path ...string) (Granted, error) {
	granted := Granted{}
	err := identity.Client.Send(identity.call(http.MethodPost, body, path...), &granted)
	return granted, err
}

func (Identity) call(method string, body any, path ...string) server.Call {
	return server.Call{Method: method, Segments: append([]string{"identity"}, path...), Body: body}
}
