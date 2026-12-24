package transport

import "net/http"

type LiveHandler struct{}

func (LiveHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	Replies{}.Json(writer, Health{Service: "calls", Status: "ok"}, nil)
}
