//go:build blackbox

package blackbox

import (
	"net/http"
	"strings"
	"testing"
)

func TestK3sRouterIsReady(t *testing.T) {
	stack := NewStack(t)
	stack.Call(t, http.MethodGet, "/_router/ready", "", nil).Expect(t, http.StatusOK)
}

func TestK3sWebIndexIsServed(t *testing.T) {
	stack := NewStack(t)
	reply := stack.Call(t, http.MethodGet, "/", "", nil).Expect(t, http.StatusOK)
	if !strings.Contains(strings.ToLower(string(reply.Body)), "<html") {
		t.Fatalf("the index is not a page: %.80s", reply.Body)
	}
}

func TestK3sIdentityHealthAnswersWithoutAToken(t *testing.T) {
	stack := NewStack(t)
	var health struct {
		Service string `json:"service"`
		Status  string `json:"status"`
	}
	stack.Call(t, http.MethodGet, "/api/v1/identity/health", "", nil).Expect(t, http.StatusOK).Decode(t, &health)
	if health.Service != "identity" || health.Status != "ok" {
		t.Fatalf("got %+v", health)
	}
}

func TestK3sWrongPasswordIsRefused(t *testing.T) {
	stack := NewStack(t)
	signInReply(t, stack, freshPrefix(), "not-the-password").Expect(t, http.StatusUnauthorized)
}
