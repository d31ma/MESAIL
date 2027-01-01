package fake

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mesail.dev/tools/cli/application"
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

const (
	testAccess = "test-access-token-Lm3"
	testKey    = "test-session-key-one"
)

type World struct {
	T        *testing.T
	Home     string
	Tools    string
	Address  string
	Replies  map[string]string
	Pages    map[string]http.HandlerFunc
	Received []string
}

func SignedOut(t *testing.T, replies map[string]string) *World {
	t.Helper()
	built := &World{T: t, Home: t.TempDir(), Tools: t.TempDir(), Replies: replies}
	listening := httptest.NewServer(built)
	t.Cleanup(listening.Close)
	built.Address = listening.URL
	built.Write(filepath.Join(built.Tools, "security"), "#!/bin/sh\nif [ \"$1\" = find-generic-password ]; then echo "+testKey+"; else cat >/dev/null; fi\n", 0o700)
	return built
}

func SignedIn(t *testing.T, replies map[string]string) *World {
	t.Helper()
	built := SignedOut(t, replies)
	built.Write(filepath.Join(built.Home, ".config", "mesail", "session.json"), `{"server":"`+built.Address+`","username":"ada"}`, 0o600)
	return built
}

func (world *World) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	route := request.Method + " " + strings.TrimPrefix(request.URL.RequestURI(), "/api/v1/")
	if route == "POST identity/session/refresh" {
		_, _ = io.WriteString(writer, `{"me":{"username":"ada"},"accessToken":"`+testAccess+`","sessionKey":"`+testKey+`"}`)
		return
	}
	world.routed(writer, request, route)
}

func (world *World) routed(writer http.ResponseWriter, request *http.Request, route string) {
	page, known := world.Pages[route]
	if known {
		page(writer, request)
		return
	}
	world.reply(writer, request, route)
}

func (world *World) reply(writer http.ResponseWriter, request *http.Request, route string) {
	body, _ := io.ReadAll(request.Body)
	world.Received = append(world.Received, strings.TrimSpace(route+" "+string(body)))
	given, known := world.Replies[route]
	if !known || request.Header.Get("Authorization") != world.credential(route) {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = io.WriteString(writer, given)
}

func (world *World) credential(route string) string {
	if strings.HasSuffix(route, "/health") {
		return ""
	}
	return "Bearer " + testAccess
}

func (world *World) Write(path string, content string, mode os.FileMode) {
	world.T.Helper()
	world.must(os.MkdirAll(filepath.Dir(path), 0o700))
	world.must(os.WriteFile(path, []byte(content), mode))
}

func (world *World) must(err error) {
	world.T.Helper()
	if err != nil {
		world.T.Fatal(err)
	}
}

func (world *World) Environment() session.Environment {
	return session.Environment{
		Home:      world.Home,
		Platform:  keystore.Platform{System: "darwin", Folder: world.Tools},
		Connector: server.Connector{}.Patient(),
	}
}

func (world *World) Expect(commands []command.Command, want int, values ...string) string {
	world.T.Helper()
	output := &bytes.Buffer{}
	code := application.Application{Commands: commands, Output: output, Errors: output}.Run(values)
	world.exited(code, want, output.String())
	world.private(output.String())
	return output.String()
}

func (world *World) exited(code int, want int, output string) {
	world.T.Helper()
	if code != want {
		world.T.Fatalf("got exit %d, want %d: %s", code, want, output)
	}
}

func (world *World) private(output string) {
	world.T.Helper()
	for _, secret := range []string{testAccess, testKey} {
		world.lacks(output, secret)
	}
}

func (world *World) lacks(output string, part string) {
	world.T.Helper()
	if strings.Contains(output, part) {
		world.T.Fatalf("got %q, want it without %q", output, part)
	}
}

func (world *World) Holds(output string, parts ...string) {
	world.T.Helper()
	for _, part := range parts {
		world.holds(output, part)
	}
}

func (world *World) holds(output string, part string) {
	world.T.Helper()
	if !strings.Contains(output, part) {
		world.T.Fatalf("got %q, want it to hold %q", output, part)
	}
}

func (world *World) Clean(output string) {
	world.T.Helper()
	if strings.ContainsAny(output, "\x1b\x07\r\u202e") {
		world.T.Fatalf("control codes were not removed: %q", output)
	}
}
