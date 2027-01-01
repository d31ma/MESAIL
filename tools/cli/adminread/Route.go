package adminread

import (
	"net/http"

	"mesail.dev/tools/cli/server"
)

type Route struct{}

func (Route) To(further ...string) server.Call {
	return server.Call{Method: http.MethodGet, Segments: append([]string{"directory"}, further...)}
}
