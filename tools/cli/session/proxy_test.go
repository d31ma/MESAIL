package session_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"mesail.dev/tools/cli/health"
	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/session"
)

const (
	farServer = "https://mail.example.test"
	tunnel    = "CONNECT mail.example.test:443 "
)

type recordingProxy struct {
	guard sync.Mutex
	asked []string
}

func (proxy *recordingProxy) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	proxy.guard.Lock()
	defer proxy.guard.Unlock()
	proxy.asked = append(proxy.asked, request.Method+" "+request.Host+" "+request.Header.Get("Authorization"))
	writer.WriteHeader(http.StatusBadGateway)
}

func (proxy *recordingProxy) seen() []string {
	proxy.guard.Lock()
	defer proxy.guard.Unlock()
	return slices.Clone(proxy.asked)
}

func proxied(t *testing.T, world *fake.World) *recordingProxy {
	t.Helper()
	proxy := &recordingProxy{}
	listening := httptest.NewServer(proxy)
	t.Cleanup(listening.Close)
	setProxy(world, listening.URL)
	return proxy
}

func setProxy(world *fake.World, address string) {
	world.Write(filepath.Join(world.Home, ".config", "mesail", "config.json"), `{"proxy":"`+address+`"}`, 0o600)
}

func onlyTunnels(t *testing.T, proxy *recordingProxy) {
	t.Helper()
	seen := proxy.seen()
	if len(seen) == 0 || slices.ContainsFunc(seen, func(each string) bool { return each != tunnel }) {
		t.Fatalf("the proxy was asked %q", seen)
	}
}

func healthOf(world *fake.World, want int, further ...string) string {
	world.T.Helper()
	return world.Expect(health.Commands{Environment: world.Environment()}.List(), want, append([]string{"health"}, further...)...)
}

func TestASignedInCommandGoesThroughTheProxy(t *testing.T) {
	world := fake.SignedIn(t, nil)
	world.Write(filepath.Join(world.Home, ".config", "mesail", "session.json"), `{"server":"`+farServer+`","username":"ada"}`, 0o600)
	proxy := proxied(t, world)
	world.Expect(session.Commands{Environment: world.Environment()}.List(), 8, "domain", "list")
	onlyTunnels(t, proxy)
}

func TestHealthGoesThroughTheProxy(t *testing.T) {
	world := fake.SignedOut(t, nil)
	proxy := proxied(t, world)
	healthOf(world, 8, "--server", farServer)
	onlyTunnels(t, proxy)
}

func TestALocalServerIsReachedWithoutTheProxy(t *testing.T) {
	world := fake.SignedOut(t, nil)
	proxy := proxied(t, world)
	healthOf(world, 8, "--server", world.Address)
	if len(proxy.seen()) != 0 || len(world.Received) == 0 {
		t.Fatalf("the proxy was asked %q, the server %q", proxy.seen(), world.Received)
	}
}

func TestAProxyWithANameAndPasswordIsRefused(t *testing.T) {
	world := fake.SignedOut(t, nil)
	setProxy(world, "http://person:hidden-word@proxy.example.test:3128")
	if output := healthOf(world, 2, "--server", farServer); strings.Contains(output, "hidden-word") {
		t.Fatalf("the setting was shown: %s", output)
	}
}
