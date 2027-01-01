package server

import (
	"net"
	"net/url"
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Address struct {
	base  *url.URL
	proxy Proxy
}

func (address Address) Read(text string) (Address, error) {
	return address.checked(url.Parse(text))
}

func (address Address) Through(setting string) (Address, error) {
	proxy, err := Proxy{}.Read(setting)
	return Address{base: address.base, proxy: proxy}, err
}

func (address Address) checked(base *url.URL, err error) (Address, error) {
	if err != nil || !address.plain(base) {
		return Address{}, address.refused("the server address is not set or not valid")
	}
	return address.secured(base)
}

func (address Address) secured(base *url.URL) (Address, error) {
	if !address.safe(base) {
		return Address{}, address.refused("the server address must use https, http is only for localhost")
	}
	return Address{base: base}, nil
}

func (Address) plain(base *url.URL) bool {
	extra := base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != ""
	return base.Hostname() != "" && !extra
}

func (address Address) safe(base *url.URL) bool {
	switch base.Scheme {
	case "https":
		return true
	case "http":
		return address.local(base.Hostname())
	}
	return false
}

func (Address) local(host string) bool {
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

func (address Address) Serves(link string) bool {
	return address.sameOrigin(url.Parse(link))
}

func (address Address) sameOrigin(other *url.URL, err error) bool {
	return err == nil && other.User == nil && other.Scheme == address.base.Scheme && strings.EqualFold(other.Host, address.base.Host)
}

func (address Address) Text() string {
	return strings.TrimRight(address.base.String(), "/")
}

func (address Address) Join(segments []string) (string, error) {
	return address.joined(segments)
}

func (address Address) joined(segments []string) (string, error) {
	if slices.ContainsFunc(segments, address.leaves) {
		return "", address.refused("a name in the request is not valid")
	}
	return address.base.JoinPath(address.escaped(segments)...).String(), nil
}

func (Address) leaves(segment string) bool {
	return segment == "" || segment == "." || segment == ".."
}

func (Address) escaped(segments []string) []string {
	parts := []string{"api", "v1"}
	for _, segment := range segments {
		parts = append(parts, url.PathEscape(segment))
	}
	return parts
}

func (Address) refused(message string) error {
	return command.ExitCodes{}.Usage().Failure(message)
}
