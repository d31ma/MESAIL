package session_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"mesail.dev/tools/cli/application"
	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

const (
	testPassword = "test-password-Zq81"
	testCode     = "test-code-771204"
	testAccess   = "test-access-token-Lm3"
	firstKey     = "-test-session-key-one"
	secondKey    = "test-session-key-two"
)

const keychainScript = `#!/bin/sh
cd '%s' || exit 99
if [ -e broken ]; then exit 1; fi
if [ "$1" = "-i" ]; then
	read -r line
	set -f
	set -- $line
	while [ $# -gt 0 ]; do
		case "$1" in
		-a) account=$2; shift ;;
		-w*) value=${1#-w} ;;
		esac
		shift
	done
	printf '%%s' "$value" > "item-$account"
	exit 0
fi
[ -e "item-$5" ] || exit 44
case "$1" in
find-generic-password) cat "item-$5"; echo ;;
delete-generic-password) rm "item-$5" ;;
esac
`

const sttyScript = `#!/bin/sh
cd '%s' || exit 99
[ -e not-a-terminal ] && exit 1
echo "$1" >> stty-calls
[ "$1" = "-g" ] && echo saved-settings
exit 0
`

type reply struct {
	status int
	body   string
}

type fakeServer struct {
	lock     sync.Mutex
	replies  map[string]reply
	received []string
}

func (fake *fakeServer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	fake.lock.Lock()
	defer fake.lock.Unlock()
	body, _ := io.ReadAll(request.Body)
	route := request.Method + " " + strings.TrimPrefix(request.URL.Path, "/api/v1/identity/")
	fake.received = append(fake.received, route+" "+string(body))
	given, known := fake.replies[route]
	if !known {
		given = reply{status: http.StatusNotFound}
	}
	writer.WriteHeader(given.status)
	_, _ = io.WriteString(writer, given.body)
}

type world struct {
	t       *testing.T
	home    string
	tools   string
	server  *fakeServer
	address string
	printed bytes.Buffer
}

func answered(key string, domain string) reply {
	body, _ := json.Marshal(map[string]any{
		"me": map[string]any{"username": "ada", "displayName": "Ada \x1b[31mL", "domainId": domain},
		"domains": []map[string]any{
			{"domainId": "example.test", "admin": true, "default": true},
			{"domainId": "other.test"},
		},
		"accessToken": testAccess, "sessionKey": key, "expiresIn": 60,
	})
	return reply{status: http.StatusOK, body: string(body)}
}

func refused(status int, code string) reply {
	return reply{status: status, body: `{"code":"` + code + `","message":"refused"}`}
}

func newWorld(t *testing.T) *world {
	t.Helper()
	fake := &fakeServer{replies: map[string]reply{
		"POST session":         answered(firstKey, "example.test"),
		"POST session/refresh": answered(secondKey, "example.test"),
		"POST session/domain":  answered(secondKey, "other.test"),
		"DELETE session":       {status: http.StatusNoContent},
	}}
	listening := httptest.NewServer(fake)
	t.Cleanup(listening.Close)
	built := &world{t: t, home: t.TempDir(), tools: t.TempDir(), server: fake, address: listening.URL}
	built.script("security", fmt.Sprintf(keychainScript, built.tools))
	built.script("stty", fmt.Sprintf(sttyScript, built.tools))
	return built
}

func (world *world) script(name string, content string) {
	world.t.Helper()
	if err := os.WriteFile(filepath.Join(world.tools, name), []byte(content), 0o700); err != nil {
		world.t.Fatal(err)
	}
}

func (world *world) run(typed string, values ...string) (int, string) {
	world.t.Helper()
	input := filepath.Join(world.t.TempDir(), "typed")
	if err := os.WriteFile(input, []byte(typed), 0o600); err != nil {
		world.t.Fatal(err)
	}
	opened, err := os.Open(input)
	if err != nil {
		world.t.Fatal(err)
	}
	defer opened.Close()
	output := &bytes.Buffer{}
	commands := session.Commands{Environment: session.Environment{
		Home:      world.home,
		Platform:  keystore.Platform{System: "darwin", Folder: world.tools},
		Terminal:  session.Terminal{Input: opened, Output: output, Stty: filepath.Join(world.tools, "stty")},
		Connector: server.Connector{}.Patient(),
	}}.List()
	code := application.Application{Commands: commands, Output: output, Errors: output}.Run(values)
	world.printed.Write(output.Bytes())
	return code, output.String()
}

func (world *world) expect(want int, typed string, values ...string) string {
	world.t.Helper()
	code, output := world.run(typed, values...)
	if code != want {
		world.t.Fatalf("%v: got exit %d, want %d: %s", values, code, want, output)
	}
	return output
}

func (world *world) signedIn() *world {
	world.t.Helper()
	world.expect(0, "ada\n"+testPassword+"\n"+testCode+"\n", "signin", "--server", world.address)
	return world
}

func (world *world) read(path string) string {
	content, _ := os.ReadFile(path)
	return string(content)
}

func (world *world) keys() []string {
	world.t.Helper()
	paths, err := filepath.Glob(filepath.Join(world.tools, "item-*"))
	if err != nil {
		world.t.Fatal(err)
	}
	contents := []string{}
	for _, path := range paths {
		contents = append(contents, world.read(path))
	}
	return contents
}

func (world *world) expectKeys(want ...string) {
	world.t.Helper()
	if got := strings.Join(world.keys(), " "); got != strings.Join(want, " ") {
		world.t.Fatalf("kept keys: got %q, want %v", got, want)
	}
}

func (world *world) expectNoSecretShown() {
	world.t.Helper()
	all := world.printed.String()
	err := filepath.WalkDir(world.home, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			all += world.read(path)
		}
		return err
	})
	if err != nil {
		world.t.Fatal(err)
	}
	for _, secret := range []string{testPassword, testCode, testAccess, firstKey, secondKey} {
		if strings.Contains(all, secret) {
			world.t.Errorf("a secret was shown or written: %s", secret)
		}
	}
}

func (world *world) expectReceived(want string) {
	world.t.Helper()
	for _, each := range world.server.received {
		if strings.HasPrefix(each, want) {
			return
		}
	}
	world.t.Fatalf("the server did not get %q: %v", want, world.server.received)
}

func expectText(t *testing.T, output string, want string) {
	t.Helper()
	if !strings.Contains(output, want) {
		t.Fatalf("got %q, want it to hold %q", output, want)
	}
}

func TestNoSecretIsShownOrWrittenInAWholeSession(t *testing.T) {
	world := newWorld(t).signedIn()
	world.expectKeys(firstKey)
	for _, words := range [][]string{{"status"}, {"status", "--json"}, {"domain", "list"}, {"domain", "list", "--json"}, {"domain", "use", "other.test"}, {"signout", "--json"}} {
		world.expect(0, "", words...)
	}
	world.expectKeys()
	world.expectNoSecretShown()
}

func TestSigninSendsWhatWasTypedWithEchoOff(t *testing.T) {
	world := newWorld(t)
	world.expect(0, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address, "--keep")
	world.expectReceived(`POST session {"login":"ada","password":"` + testPassword + `","keepSignedIn":true}`)
	calls := world.read(filepath.Join(world.tools, "stty-calls"))
	if want := "-g\n-echo\nsaved-settings\n"; calls != "-g\n"+want+want {
		t.Fatalf("got %q", calls)
	}
}

func TestSigninReadsTheServerFromTheSettingsFile(t *testing.T) {
	world := newWorld(t)
	folder := filepath.Join(world.home, ".config", "mesail")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "config.json"), []byte(`{"server":"`+world.address+`/"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	world.expect(0, "ada\n"+testPassword+"\n\n", "signin")
	world.expectKeys(firstKey)
}

func TestSigninNeverAsksForAProgram(t *testing.T) {
	world := newWorld(t)
	world.expect(7, testPassword+"\n", "signin", "--server", world.address, "--json")
	world.script("not-a-terminal", "")
	world.expect(7, testPassword+"\n", "signin", "--server", world.address)
	if len(world.server.received) != 0 {
		t.Fatalf("got %v", world.server.received)
	}
	world.expectNoSecretShown()
}

func TestSigninAsksNothingWithoutAKeyStoreOrAServer(t *testing.T) {
	world := newWorld(t)
	world.expect(2, "ada\n", "signin")
	world.expect(2, "ada\n", "signin", "--server", "http://mail.example.test")
	if err := os.Remove(filepath.Join(world.tools, "security")); err != nil {
		t.Fatal(err)
	}
	world.expect(1, "ada\n", "signin", "--server", world.address)
	if calls := world.read(filepath.Join(world.tools, "stty-calls")); calls != "" {
		t.Fatalf("got %q", calls)
	}
}

func TestSigninThatIsRefusedKeepsNothing(t *testing.T) {
	world := newWorld(t)
	world.server.replies["POST session"] = refused(http.StatusUnauthorized, "unauthenticated")
	output := world.expect(3, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
	expectText(t, output, "the sign-in was refused")
	world.expectKeys()
	world.expect(3, "", "status")
	world.expectNoSecretShown()
}

func TestSigninEndsTheSessionWhenTheKeyCannotBeKept(t *testing.T) {
	world := newWorld(t)
	world.script("broken", "")
	world.expect(1, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
	world.expectReceived(`DELETE session {"sessionKey":"` + firstKey + `"}`)
	world.expectNoSecretShown()
}

func TestSigninWithAKeptSessionIsRefused(t *testing.T) {
	world := newWorld(t).signedIn()
	world.expect(6, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
	world.expectKeys(firstKey)
}

func TestStatusKeepsTheNewKeyAndCleansNames(t *testing.T) {
	world := newWorld(t).signedIn()
	output := world.expect(0, "", "status")
	for _, want := range []string{world.address, "ada", "Ada [31mL", "example.test", "short"} {
		expectText(t, output, want)
	}
	world.expectReceived(`POST session/refresh {"sessionKey":"` + firstKey + `"}`)
	world.expectKeys(secondKey)
}

func TestRevokedSessionDeletesTheKey(t *testing.T) {
	for _, words := range [][]string{{"status"}, {"domain", "list"}, {"domain", "use", "other.test"}} {
		world := newWorld(t).signedIn()
		world.server.replies["POST session/refresh"] = refused(http.StatusForbidden, "access_revoked")
		world.server.replies["POST session/domain"] = refused(http.StatusForbidden, "access_revoked")
		output := world.expect(3, "", append(words, "--json")...)
		expectText(t, output, `"access_revoked"`)
		world.expectKeys()
		world.expect(3, "", "status")
	}
}

func TestOtherRefusalsKeepTheKey(t *testing.T) {
	for status, want := range map[int]int{http.StatusUnauthorized: 3, http.StatusForbidden: 4, http.StatusServiceUnavailable: 8} {
		world := newWorld(t).signedIn()
		world.server.replies["POST session/refresh"] = refused(status, "not_a_member")
		world.expect(want, "", "status")
		world.expectKeys(firstKey)
	}
}

func TestTheKeyIsNeverSentToAnotherServer(t *testing.T) {
	world := newWorld(t).signedIn()
	other := newWorld(t)
	for _, words := range [][]string{{"status"}, {"signout"}, {"domain", "list"}} {
		world.expect(3, "", append(words, "--server", other.address)...)
	}
	if len(other.server.received) != 0 {
		t.Fatalf("got %v", other.server.received)
	}
	world.expectKeys(firstKey)
	world.expect(0, "", "status", "--server", world.address+"/")
}

func TestDomainListMarksTheActiveDomain(t *testing.T) {
	world := newWorld(t).signedIn()
	output := world.expect(0, "", "domain", "list", "--json")
	expectText(t, output, `{"domainId":"example.test","admin":true,"default":true,"active":true}`)
	expectText(t, output, `{"domainId":"other.test","admin":false,"default":false,"active":false}`)
}

func TestDomainUseSwitchesAndKeepsTheNewKey(t *testing.T) {
	world := newWorld(t).signedIn()
	expectText(t, world.expect(0, "", "domain", "use", "other.test"), "other.test")
	world.expectReceived(`POST session/domain {"sessionKey":"` + firstKey + `","domainId":"other.test"}`)
	world.expectKeys(secondKey)
}

func TestSignoutRemovesTheKeyWhenTheSessionIsAlreadyGone(t *testing.T) {
	for _, given := range []reply{{status: http.StatusNoContent}, refused(http.StatusUnauthorized, ""), refused(http.StatusForbidden, "access_revoked")} {
		world := newWorld(t).signedIn()
		world.server.replies["DELETE session"] = given
		world.expect(0, "", "signout")
		world.expectKeys()
		world.expect(3, "", "signout")
	}
}

func TestSignoutRemovesTheKeyEvenWhenTheServerCannotBeTold(t *testing.T) {
	world := newWorld(t).signedIn()
	world.server.replies["DELETE session"] = refused(http.StatusServiceUnavailable, "unavailable")
	world.expect(8, "", "signout")
	world.expectKeys()
}

func TestTwoCommandsDoNotRefreshAtTheSameTime(t *testing.T) {
	home := t.TempDir()
	first, err := session.Lock{}.Held(home)
	if err != nil {
		t.Fatal(err)
	}
	second := make(chan error, 1)
	go func() {
		lock, err := session.Lock{}.Held(home)
		if err == nil {
			lock.Release()
		}
		second <- err
	}()
	select {
	case <-second:
		t.Fatal("the second command did not wait")
	case <-time.After(200 * time.Millisecond):
	}
	first.Release()
	if err := <-second; err != nil {
		t.Fatal(err)
	}
}

func TestInterruptAtAPasswordTurnsEchoOnAgain(t *testing.T) {
	world := newWorld(t)
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	terminal := session.Terminal{Input: reader, Output: io.Discard, Stty: filepath.Join(world.tools, "stty")}
	ended := make(chan error, 1)
	go func() {
		_, err := terminal.Hidden("Password: ")
		ended <- err
	}()
	calls := filepath.Join(world.tools, "stty-calls")
	for !strings.Contains(world.read(calls), "-echo") {
		time.Sleep(10 * time.Millisecond)
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err == nil {
		t.Fatal("the read did not stop")
	}
	if got := world.read(calls); got != "-g\n-echo\nsaved-settings\n" {
		t.Fatalf("got %q", got)
	}
}
