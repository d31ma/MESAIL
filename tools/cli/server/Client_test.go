package server_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

const testToken = "test-access-token"

type health struct {
	Status string `json:"status"`
}

func assertExit(t *testing.T, err error, want int) {
	t.Helper()
	failure := command.Failure{}
	if !errors.As(err, &failure) || failure.Exit != want {
		t.Errorf("want exit %d, got %v", want, err)
	}
}

func client(t *testing.T, handler http.HandlerFunc) server.Client {
	fake := httptest.NewServer(handler)
	t.Cleanup(fake.Close)
	address, err := server.Address{}.Read(fake.URL)
	if err != nil {
		t.Fatal(err)
	}
	return server.Connector{}.Patient().Connect(address, testToken)
}

func answering(status int, body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)
		io.WriteString(writer, body)
	}
}

func read() server.Call {
	return server.Call{Method: http.MethodGet, Segments: []string{"mail-in", "health"}}
}

func TestClientSendsTheRequest(t *testing.T) {
	var seen *http.Request
	var sent []byte
	fake := client(t, func(writer http.ResponseWriter, request *http.Request) {
		seen = request.Clone(request.Context())
		sent, _ = io.ReadAll(request.Body)
		io.WriteString(writer, `{"status":"ok"}`)
	})
	got := health{}
	err := fake.Send(server.Call{
		Method:   http.MethodPost,
		Segments: []string{"messaging", "conversations", "a/b c?"},
		Query:    url.Values{"limit": {"5"}},
		Body:     map[string]string{"text": "hello"},
	}, &got)
	if err != nil || got.Status != "ok" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if seen.Method != http.MethodPost || seen.URL.EscapedPath() != "/api/v1/messaging/conversations/a%2Fb%20c%3F" {
		t.Errorf("got %s %s", seen.Method, seen.URL.EscapedPath())
	}
	if seen.URL.RawQuery != "limit=5" || string(sent) != `{"text":"hello"}` {
		t.Errorf("got %s %s", seen.URL.RawQuery, sent)
	}
	if seen.Header.Get("Authorization") != "Bearer "+testToken || seen.Header.Get("Content-Type") != "application/json" {
		t.Errorf("wrong headers")
	}
}

func TestClientWithoutTokenOrBodySendsNeither(t *testing.T) {
	var seen http.Header
	fake := client(t, func(_ http.ResponseWriter, request *http.Request) { seen = request.Header.Clone() })
	fake.AccessToken = ""
	if err := fake.Send(read(), nil); err != nil {
		t.Fatal(err)
	}
	if seen.Get("Authorization") != "" || seen.Get("Content-Type") != "" {
		t.Errorf("got %v", seen)
	}
}

func TestEachStatusMapsToItsExitCode(t *testing.T) {
	statuses := map[int]int{
		302: 1, 400: 2, 401: 3, 403: 4, 404: 5, 409: 6, 413: 2, 418: 1,
		422: 2, 429: 9, 500: 1, 502: 8, 503: 8, 504: 8,
	}
	for status, exit := range statuses {
		err := client(t, answering(status, "")).Send(read(), nil)
		assertExit(t, err, exit)
	}
}

func TestServerErrorKeepsItsCodeMessageAndField(t *testing.T) {
	body := `{"code":"recipients_changed","message":"[MS0001]: Check the recipients.","field":"to"}`
	err := client(t, answering(409, body)).Send(read(), nil)
	want := command.Failure{Code: "recipients_changed", Message: "[MS0001]: Check the recipients.", Field: "to", Exit: 6}
	if err != want {
		t.Fatalf("got %+v", err)
	}
}

func TestServerErrorWithoutAUsableBodyGetsTheExitName(t *testing.T) {
	want := command.Failure{Code: "not_found", Message: "not found", Exit: 5}
	for _, body := range []string{"", "<html>", `{"message":"no code"}`, `{"code":5}`} {
		if err := client(t, answering(404, body)).Send(read(), nil); err != want {
			t.Errorf("%s: got %+v", body, err)
		}
	}
}

func TestUnauthenticatedBodyIsNeverParsed(t *testing.T) {
	body := `{"code":"from_body","message":"from body","field":"from_body"}`
	err := client(t, answering(401, body)).Send(read(), nil)
	want := command.Failure{Code: "not_signed_in", Message: "not signed in, or the session ended", Exit: 3}
	if err != want {
		t.Fatalf("got %+v", err)
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	visits := 0
	fake := client(t, func(writer http.ResponseWriter, request *http.Request) {
		visits++
		http.Redirect(writer, request, "/elsewhere", http.StatusTemporaryRedirect)
	})
	assertExit(t, fake.Send(read(), nil), 1)
	if visits != 1 {
		t.Errorf("got %d requests", visits)
	}
}

func TestNoContentAnswerLeavesTheTarget(t *testing.T) {
	got := health{Status: "before"}
	if err := client(t, answering(204, "")).Send(read(), &got); err != nil || got.Status != "before" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestAnswerThatIsNotJSONIsUnexpected(t *testing.T) {
	err := client(t, answering(200, "<html>")).Send(read(), &health{})
	assertExit(t, err, 1)
}

func TestAnswerThatIsTooLargeIsUnexpected(t *testing.T) {
	body := `{"status":"` + strings.Repeat("a", 17<<20) + `"}`
	assertExit(t, client(t, answering(200, body)).Send(read(), &health{}), 1)
}

func TestAnswerThatStopsEarlyIsUnavailable(t *testing.T) {
	fake := client(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "100")
		io.WriteString(writer, "{")
	})
	assertExit(t, fake.Send(read(), &health{}), 8)
}

func TestServerThatCannotBeReachedIsUnavailable(t *testing.T) {
	fake := httptest.NewServer(http.NotFoundHandler())
	address, _ := server.Address{}.Read(fake.URL)
	fake.Close()
	err := server.Connector{Timeout: time.Second}.Connect(address, testToken).Send(read(), nil)
	assertExit(t, err, 8)
	if strings.Contains(err.Error(), testToken) || strings.Contains(err.Error(), "mail-in") {
		t.Errorf("the error repeats the request: %v", err)
	}
}

func TestPathThatLeavesItsPlaceIsRefused(t *testing.T) {
	fake := client(t, func(http.ResponseWriter, *http.Request) { t.Error("a request was sent") })
	for _, segment := range []string{"", ".", ".."} {
		call := server.Call{Method: http.MethodGet, Segments: []string{"messaging", segment}}
		assertExit(t, fake.Send(call, nil), 2)
	}
}

func TestRequestThatCannotBeBuiltIsUnexpected(t *testing.T) {
	fake := client(t, func(http.ResponseWriter, *http.Request) { t.Error("a request was sent") })
	wrongBody := server.Call{Method: http.MethodPost, Segments: []string{"search"}, Body: make(chan int)}
	wrongMethod := server.Call{Method: "no method", Segments: []string{"search"}}
	for _, call := range []server.Call{wrongBody, wrongMethod} {
		assertExit(t, fake.Send(call, nil), 1)
	}
}

func TestDefaultClientUsesNoProxyFromTheEnvironment(t *testing.T) {
	connected := server.Connector{}.Patient().Connect(server.Address{}, "")
	transport, ok := connected.HTTP.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil || connected.HTTP.Timeout != 30*time.Second {
		t.Errorf("got %+v", connected.HTTP)
	}
}

func TestAddressTextHasNoEndingSlash(t *testing.T) {
	address, err := server.Address{}.Read("https://mail.example.test/mesail/")
	if err != nil || address.Text() != "https://mail.example.test/mesail" {
		t.Fatalf("got %q, %v", address.Text(), err)
	}
}

func TestClientStreamGivesTheBodyWithoutTheToken(t *testing.T) {
	credential := "unset"
	fake := client(t, func(writer http.ResponseWriter, request *http.Request) {
		credential = request.Header.Get("Authorization")
		io.WriteString(writer, "data: {}\n")
	})
	body, err := fake.Stream(read(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	got, _ := io.ReadAll(body)
	if string(got) != "data: {}\n" || credential != "" || fake.HTTP.Timeout != 30*time.Second {
		t.Fatalf("got %q %q %v", got, credential, fake.HTTP.Timeout)
	}
}

func TestClientStreamKeepsTheRefusal(t *testing.T) {
	_, err := client(t, answering(http.StatusForbidden, "")).Stream(read(), time.Minute)
	assertExit(t, err, 4)
}

func TestClientStreamRefusesABadName(t *testing.T) {
	_, err := client(t, answering(http.StatusOK, "")).Stream(server.Call{Method: http.MethodGet, Segments: []string{".."}}, time.Minute)
	assertExit(t, err, 2)
}

func TestClientStreamSaysWhenTheServerCannotBeReached(t *testing.T) {
	fake := client(t, func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) })
	_, err := fake.Stream(read(), 20*time.Millisecond)
	assertExit(t, err, 8)
}
