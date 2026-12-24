//go:build blackbox

package blackbox

import (
	"encoding/base64"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func callsUrl(t *testing.T) string {
	t.Helper()
	address := os.Getenv("MESAIL_CALLS_URL")
	if address == "" {
		t.Skip("MESAIL_CALLS_URL is not set; this test needs a running calls server")
	}
	return address
}

func madeUpJoinToken() string {
	encode := base64.RawURLEncoding.EncodeToString
	header := encode([]byte(`{"alg":"ES256","typ":"JWT","kid":"made-up"}`))
	claims := encode([]byte(`{"callId":"call-1","deviceId":"device-1","domainId":"example.com","aud":"calls","iat":1800000000,"exp":4000000000}`))
	return header + "." + claims + "." + encode(make([]byte, 64))
}

func TestCallsAMadeUpJoinTokenIsRefused(t *testing.T) {
	request, err := http.NewRequest(http.MethodPost, callsUrl(t)+"/api/v1/calls/call-1/offer", strings.NewReader(`{"sdp":""}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Mesail-Join", madeUpJoinToken())
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusUnauthorized || !strings.Contains(string(raw), "MS6502") {
		t.Fatalf("want 401 MS6502, got %d: %s", response.StatusCode, raw)
	}
}
