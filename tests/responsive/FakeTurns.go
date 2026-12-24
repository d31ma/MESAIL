//go:build responsive

package responsive

import (
	"net/http"
	"sync/atomic"
)

type FakeTurns struct {
	Failures int32
	Stalls   bool
	Answer   any
	calls    atomic.Int32
}

func (turns *FakeTurns) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if turns.Stalls {
		<-request.Context().Done()
		return
	}
	if turns.calls.Add(1) <= turns.Failures {
		writeJson(writer, http.StatusInternalServerError, fakeApiError{Code: "unavailable", Message: "unavailable"})
		return
	}
	writeJson(writer, http.StatusOK, turns.Answer)
}
