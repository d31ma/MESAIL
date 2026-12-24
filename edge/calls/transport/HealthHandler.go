package transport

import (
	"net/http"

	"mesail.dev/edge/calls/admission"
)

type HealthHandler struct {
	keys admission.KeyReadiness
}

func (handler HealthHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	Replies{}.Json(writer, Health{Service: "calls", Status: "ok"}, handler.keys.Readable())
}
