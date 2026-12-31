package keystore_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/keystore"
)

const testSecret = "test-session-key_ABC123"

type fakeTool struct {
	folder string
}

type answer struct {
	output    string
	complaint string
	code      int
}

func written(t *testing.T, path string, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func fake(t *testing.T, name string, given answer) fakeTool {
	t.Helper()
	folder := t.TempDir()
	written(t, filepath.Join(folder, "output"), given.output, 0o600)
	written(t, filepath.Join(folder, "complaint"), given.complaint, 0o600)
	script := fmt.Sprintf("#!/bin/sh\ncd '%s' || exit 99\nprintf '%%s\\n' \"$@\" > arguments\ncat > input\ncat output\ncat complaint >&2\nexit %d\n", folder, given.code)
	written(t, filepath.Join(folder, name), script, 0o700)
	return fakeTool{folder: folder}
}

func (tool fakeTool) store(t *testing.T, system string) keystore.Store {
	t.Helper()
	store, err := keystore.Platform{System: system, Folder: tool.folder}.Store()
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func (tool fakeTool) got(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(tool.folder, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func (tool fakeTool) arguments(t *testing.T) []string {
	return strings.Split(strings.TrimSuffix(tool.got(t, "arguments"), "\n"), "\n")
}

func assertExit(t *testing.T, err error, want int) {
	t.Helper()
	failure := command.Failure{}
	if !errors.As(err, &failure) || failure.Exit != want {
		t.Errorf("want exit %d, got %v", want, err)
	}
}

func owner() keystore.Owner {
	return keystore.Owner{Server: "https://mail.example.test", Person: "ada@example.test"}
}

func TestKeychainSavesTheSecretOnStandardInputOnly(t *testing.T) {
	tool := fake(t, "security", answer{})
	if err := tool.store(t, "darwin").Save(owner(), testSecret); err != nil {
		t.Fatal(err)
	}
	if got := tool.arguments(t); !slices.Equal(got, []string{"-i"}) {
		t.Errorf("got %v", got)
	}
	want := "add-generic-password -U -s mesail -a " + owner().Account() + " -w " + testSecret + "\n"
	if got := tool.got(t, "input"); got != want {
		t.Errorf("got %q", got)
	}
}

func TestSecretServiceSavesTheSecretOnStandardInputOnly(t *testing.T) {
	tool := fake(t, "secret-tool", answer{})
	if err := tool.store(t, "linux").Save(owner(), testSecret); err != nil {
		t.Fatal(err)
	}
	want := []string{"store", "--label=mesail session", "application", "mesail", "account", owner().Account()}
	if got := tool.arguments(t); !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if got := tool.got(t, "input"); got != testSecret {
		t.Errorf("got %q", got)
	}
}

func TestReadGivesTheSecretAndSendsNone(t *testing.T) {
	cases := []struct {
		system, name, output string
		arguments            []string
	}{
		{"darwin", "security", testSecret + "\n", []string{"find-generic-password", "-s", "mesail", "-a", owner().Account(), "-w"}},
		{"linux", "secret-tool", testSecret, []string{"lookup", "application", "mesail", "account", owner().Account()}},
	}
	for _, each := range cases {
		tool := fake(t, each.name, answer{output: each.output})
		got, err := tool.store(t, each.system).Read(owner())
		if err != nil || got != testSecret {
			t.Errorf("%s: got %q, %v", each.system, got, err)
		}
		if arguments := tool.arguments(t); !slices.Equal(arguments, each.arguments) || tool.got(t, "input") != "" {
			t.Errorf("%s: got %v", each.system, arguments)
		}
	}
}

func TestDeleteRemovesTheSecret(t *testing.T) {
	cases := []struct {
		system, name string
		arguments    []string
	}{
		{"darwin", "security", []string{"delete-generic-password", "-s", "mesail", "-a", owner().Account()}},
		{"linux", "secret-tool", []string{"clear", "application", "mesail", "account", owner().Account()}},
	}
	for _, each := range cases {
		tool := fake(t, each.name, answer{})
		if err := tool.store(t, each.system).Delete(owner()); err != nil {
			t.Fatal(err)
		}
		if got := tool.arguments(t); !slices.Equal(got, each.arguments) {
			t.Errorf("%s: got %v", each.system, got)
		}
	}
}

func TestMissingItemIsNotSignedInAndCanBeDeletedAgain(t *testing.T) {
	cases := []struct {
		system, name string
		given        answer
	}{
		{"darwin", "security", answer{complaint: "could not be found", code: 44}},
		{"linux", "secret-tool", answer{code: 1}},
	}
	for _, each := range cases {
		store := fake(t, each.name, each.given).store(t, each.system)
		_, err := store.Read(owner())
		assertExit(t, err, 3)
		if err := store.Delete(owner()); err != nil {
			t.Errorf("%s: %v", each.system, err)
		}
	}
}

func TestToolThatFailsIsReportedWithoutItsOutput(t *testing.T) {
	for system, name := range map[string]string{"darwin": "security", "linux": "secret-tool"} {
		store := fake(t, name, answer{output: testSecret, complaint: testSecret, code: 1}).store(t, system)
		_, readFailure := store.Read(owner())
		for _, err := range []error{store.Save(owner(), testSecret), readFailure, store.Delete(owner())} {
			assertExit(t, err, 1)
			if err != nil && strings.Contains(err.Error(), testSecret) {
				t.Errorf("%s: the error holds the secret", system)
			}
		}
	}
}

func TestStoredValueWithAWrongFormIsRefused(t *testing.T) {
	for _, output := range []string{"", "two words\n"} {
		_, err := fake(t, "security", answer{output: output}).store(t, "darwin").Read(owner())
		assertExit(t, err, 1)
	}
}

func TestSecretThatCouldChangeTheCommandIsNeverSent(t *testing.T) {
	refused := []string{"", "a b", "a\nb", "a\rb", "a\"b", "a'b", `a\b`, "a;b", "é", strings.Repeat("a", 3901)}
	for _, secret := range refused {
		tool := fake(t, "security", answer{})
		assertExit(t, tool.store(t, "darwin").Save(owner(), secret), 1)
		if _, err := os.Stat(filepath.Join(tool.folder, "arguments")); err == nil {
			t.Errorf("%d characters: the tool was started", len(secret))
		}
	}
}

func TestLongestSecretFitsInOneLineOfTheKeychainTool(t *testing.T) {
	tool := fake(t, "security", answer{})
	if err := tool.store(t, "darwin").Save(owner(), strings.Repeat("a", 3900)); err != nil {
		t.Fatal(err)
	}
	if got := len(tool.got(t, "input")); got >= 4096 {
		t.Errorf("the line has %d bytes", got)
	}
}

func TestToolThatDoesNotAnswerIsStopped(t *testing.T) {
	tool := fake(t, "security", answer{})
	written(t, filepath.Join(tool.folder, "security"), "#!/bin/sh\nexec sleep 30\n", 0o700)
	store := tool.store(t, "darwin")
	store.Tool.Timeout = 200 * time.Millisecond
	started := time.Now()
	_, err := store.Read(owner())
	assertExit(t, err, 1)
	if time.Since(started) > 10*time.Second {
		t.Errorf("the tool was not stopped")
	}
}

func TestToolThatCannotStartIsReported(t *testing.T) {
	store := fake(t, "security", answer{}).store(t, "darwin")
	store.Tool.Path = filepath.Join(t.TempDir(), "none")
	_, readFailure := store.Read(owner())
	for _, err := range []error{store.Save(owner(), testSecret), readFailure, store.Delete(owner())} {
		assertExit(t, err, 1)
	}
}
