package server

import "net/url"

type Call struct {
	Method   string
	Segments []string
	Query    url.Values
	Body     any
}
