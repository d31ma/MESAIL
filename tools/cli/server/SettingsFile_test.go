package server_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mesail.dev/tools/cli/server"
)

func written(t *testing.T, content string) server.SettingsFile {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return server.SettingsFile{Path: path}
}

func TestSettingsFileSitsInTheHomeFolder(t *testing.T) {
	want := filepath.Join("home", ".config", "mesail", "config.json")
	if got := (server.SettingsFile{}).At("home").Path; got != want {
		t.Fatalf("got %s", got)
	}
}

func TestSettingsFileReadsServerAndOutput(t *testing.T) {
	got, err := written(t, `{"server":"https://mail.example.test","output":"json"}`).Read()
	want := server.Settings{Server: "https://mail.example.test", Output: "json"}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestSettingsFileThatIsMissingGivesEmptySettings(t *testing.T) {
	got, err := server.SettingsFile{Path: filepath.Join(t.TempDir(), "none.json")}.Read()
	if err != nil || got != (server.Settings{}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestSettingsFileThatCannotBeReadIsRefusedWithoutItsContent(t *testing.T) {
	broken := written(t, `{"server": hidden`)
	folder := server.SettingsFile{Path: t.TempDir()}
	for _, file := range []server.SettingsFile{broken, folder} {
		_, err := file.Read()
		assertExit(t, err, 2)
		if err != nil && strings.Contains(err.Error(), "hidden") {
			t.Errorf("the error repeats the content: %v", err)
		}
	}
}

func TestServerFlagWinsOverTheFile(t *testing.T) {
	file := server.Settings{Server: "https://file.example.test", Output: "json"}
	if got := file.Overridden(""); got != file {
		t.Errorf("got %+v", got)
	}
	want := server.Settings{Server: "https://flag.example.test", Output: "json"}
	if got := file.Overridden("https://flag.example.test"); got != want {
		t.Errorf("got %+v", got)
	}
}
