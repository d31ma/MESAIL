//go:build responsive

package responsive

import (
	"net/http"
	"sync/atomic"
	"time"
)

type FakeTurns struct {
	Failures int32
	Stalls   bool
	Delay    time.Duration
	Answer   any
	calls    atomic.Int32
}

func (turns *FakeTurns) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if turns.Stalls {
		<-request.Context().Done()
		return
	}
	time.Sleep(turns.Delay)
	if turns.calls.Add(1) <= turns.Failures {
		writeJson(writer, http.StatusInternalServerError, fakeApiError{Code: "unavailable", Message: "unavailable"})
		return
	}
	writeJson(writer, http.StatusOK, turns.Answer)
}
