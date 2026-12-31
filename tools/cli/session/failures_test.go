package session_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

func (world *world) folder() string {
	world.t.Helper()
	folder := filepath.Join(world.home, ".config", "mesail")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		world.t.Fatal(err)
	}
	return folder
}

func (world *world) file(name string, content string) {
	world.t.Helper()
	if err := os.WriteFile(filepath.Join(world.folder(), name), []byte(content), 0o600); err != nil {
		world.t.Fatal(err)
	}
}

func (world *world) block(name string) {
	world.t.Helper()
	if err := os.MkdirAll(filepath.Join(world.folder(), name, "inside"), 0o700); err != nil {
		world.t.Fatal(err)
	}
}

func every() [][]string {
	return [][]string{{"status"}, {"signout"}, {"domain", "list"}, {"domain", "use", "other.test"}}
}

func TestMachineUsesTheRealHomeAndTool(t *testing.T) {
	t.Setenv("HOME", "/nowhere")
	machine := session.Environment{}.Machine()
	if machine.Home != "/nowhere" || machine.Terminal.Stty != "/bin/stty" || machine.Terminal.Input != os.Stdin {
		t.Fatalf("got %+v", machine)
	}
}

func TestNoHomeFolderStopsEveryCommand(t *testing.T) {
	world := newWorld(t)
	world.home = ""
	for _, words := range append(every(), []string{"signin", "--server", world.address}) {
		world.expect(2, "", words...)
	}
}

func TestASessionFileThatCannotBeReadStopsEveryCommand(t *testing.T) {
	for _, content := range []string{"not json", `{"server":"http://far.example.test"}`} {
		world := newWorld(t)
		world.file("session.json", content)
		for _, words := range every() {
			if code, output := world.run("", words...); code == 0 {
				t.Fatalf("%v: %s", words, output)
			}
		}
	}
}

func TestAHomeThatCannotBeUsedStopsEveryCommand(t *testing.T) {
	world := newWorld(t)
	world.home = filepath.Join(world.tools, "security")
	for _, words := range append(every(), []string{"signin", "--server", world.address}) {
		world.expect(1, "", words...)
	}
}

func TestALockFileThatCannotBeOpenedIsRefused(t *testing.T) {
	world := newWorld(t)
	world.block("session.lock")
	world.expect(1, "", "status")
}

func TestAWrongServerFlagIsRefused(t *testing.T) {
	world := newWorld(t).signedIn()
	world.expect(2, "", "status", "--server", "ftp://mail.example.test")
}

func TestAWrongSettingsFileStopsSignin(t *testing.T) {
	world := newWorld(t)
	world.file("config.json", "not json")
	world.expect(2, "", "signin", "--server", world.address)
}

func TestACommandWithoutAKeyStoreIsRefused(t *testing.T) {
	world := newWorld(t).signedIn()
	if err := os.Remove(filepath.Join(world.tools, "security")); err != nil {
		t.Fatal(err)
	}
	world.expect(1, "", "status")
}

func TestAMissingKeyIsNotSignedInAndSignoutCleansUp(t *testing.T) {
	world := newWorld(t).signedIn()
	items, err := filepath.Glob(filepath.Join(world.tools, "item-*"))
	if err != nil || len(items) != 1 || os.Remove(items[0]) != nil {
		t.Fatal(items, err)
	}
	world.expect(3, "", "status")
	world.expect(0, "", "signout")
	world.expect(3, "", "status")
}

func TestASessionFileThatCannotBeWrittenEndsTheSession(t *testing.T) {
	world := newWorld(t)
	folder := world.folder()
	world.file("session.lock", "")
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
	world.expect(1, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
	world.expectReceived("DELETE session")
	world.expectKeys()
}

func TestInputThatEndsEarlyStopsSignin(t *testing.T) {
	for _, typed := range []string{"", "ada\n", "ada\n" + testPassword + "\n"} {
		world := newWorld(t)
		world.expect(7, typed, "signin", "--server", world.address)
		world.expectNoSecretShown()
	}
}

func TestAServerThatIsBusyStopsSignin(t *testing.T) {
	world := newWorld(t)
	world.server.replies["POST session"] = refused(http.StatusTooManyRequests, "rate_limited")
	world.expect(9, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
}

func TestAPasswordThatMustChangeIsSaid(t *testing.T) {
	world := newWorld(t)
	world.server.replies["POST session"] = reply{status: http.StatusOK, body: `{"me":{"username":"ada"},"sessionKey":"` + firstKey + `","mustChangePassword":true}`}
	expectText(t, world.expect(0, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address, "--keep"), "Change your password")
}

func TestEchoThatCannotBeTurnedOffStopsSignin(t *testing.T) {
	world := newWorld(t)
	world.script("stty", "#!/bin/sh\n[ \"$1\" = \"-echo\" ] && exit 1\nexit 0\n")
	world.expect(7, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address)
	if len(world.server.received) != 0 {
		t.Fatalf("got %v", world.server.received)
	}
}

func TestADamagedSessionFileSaysWhatToDo(t *testing.T) {
	world := newWorld(t)
	world.file("session.json", "not json")
	expectText(t, world.expect(1, "", "signout"), "delete ~/.config/mesail/session.json")
}

func TestSignoutSaysThatTheKeyIsGoneWhenTheServerWasNotTold(t *testing.T) {
	world := newWorld(t).signedIn()
	world.server.replies["DELETE session"] = refused(http.StatusServiceUnavailable, "unavailable")
	expectText(t, world.expect(8, "", "signout"), "the key here was deleted, but the server was not told")
}

func TestACommandWaitsForTheLock(t *testing.T) {
	world := newWorld(t).signedIn()
	first, err := session.Lock{}.Held(world.home)
	if err != nil {
		t.Fatal(err)
	}
	ended := make(chan int, 1)
	go func() {
		code, _ := world.run("", "status")
		ended <- code
	}()
	select {
	case <-ended:
		t.Fatal("status did not wait")
	case <-time.After(200 * time.Millisecond):
	}
	first.Release()
	if code := <-ended; code != 0 {
		t.Fatalf("got %d", code)
	}
}

func TestTheSystemToolRefusesInputThatIsNotATerminal(t *testing.T) {
	nothing, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer nothing.Close()
	terminal := session.Environment{}.Machine().Terminal
	terminal.Input = nothing
	if err := terminal.Check(); err == nil {
		t.Fatal("no error")
	}
}

func TestKeepSetToFalseDoesNotKeepTheSession(t *testing.T) {
	world := newWorld(t)
	world.expect(0, "ada\n"+testPassword+"\n\n", "signin", "--server", world.address, "--keep=false")
	world.expectReceived(`POST session {"login":"ada","password":"` + testPassword + `"}`)
}

func TestAccessGivesAClientWithTheNewTokenAndKeepsTheNewKey(t *testing.T) {
	world := newWorld(t)
	access := session.Access{Environment: session.Environment{
		Home:      world.home,
		Platform:  keystore.Platform{System: "darwin", Folder: world.tools},
		Connector: server.Connector{}.Patient(),
	}}
	if _, err := access.Client(""); err == nil {
		t.Fatal("a client without a session")
	}
	world.signedIn()
	client, err := access.Client("")
	if err != nil || client.AccessToken != testAccess {
		t.Fatal(client.AccessToken == testAccess, err)
	}
	world.expectKeys(secondKey)
}
