package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Proxy struct {
	address *url.URL
}

func (proxy Proxy) Read(text string) (Proxy, error) {
	return proxy.given(text)
}

func (proxy Proxy) given(text string) (Proxy, error) {
	if text == "" {
		return Proxy{}, nil
	}
	return proxy.checked(url.Parse(text))
}

func (proxy Proxy) checked(address *url.URL, err error) (Proxy, error) {
	if err != nil || !proxy.plain(address) {
		return Proxy{}, command.ExitCodes{}.Usage().Failure("the proxy setting must be http://host:port with no name or password")
	}
	return Proxy{address: address}, nil
}

func (Proxy) plain(address *url.URL) bool {
	extra := address.User != nil || address.RawQuery != "" || address.ForceQuery || address.Fragment != ""
	deeper := strings.Trim(address.Path, "/") != ""
	web := slices.Contains([]string{"http", "https"}, address.Scheme)
	return web && address.Hostname() != "" && !extra && !deeper
}

func (proxy Proxy) route() func(*http.Request) (*url.URL, error) {
	if proxy.address == nil {
		return nil
	}
	return proxy.chosen
}

func (proxy Proxy) chosen(request *http.Request) (*url.URL, error) {
	if (Address{}).local(request.URL.Hostname()) {
		return nil, nil
	}
	return proxy.address, nil
}
