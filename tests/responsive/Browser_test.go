//go:build responsive

package responsive

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const noBrowser = "no Chromium found"

type recordingTest struct {
	testing.TB
	skipped string
	failed  string
}

func (recording *recordingTest) Helper() {}

func (recording *recordingTest) Skip(values ...any) { recording.skipped = fmt.Sprint(values...) }

func (recording *recordingTest) Fatal(values ...any) { recording.failed = fmt.Sprint(values...) }

func verdict(missing string, toolchains string) recordingTest {
	recording := recordingTest{}
	requireBrowser(&recording, missing, toolchains)
	return recording
}

func TestAMissingBrowserFailsWhenToolchainsAreRequired(t *testing.T) {
	if got := verdict(noBrowser, "1"); got.failed != noBrowser || got.skipped != "" {
		t.Errorf("failed=%q skipped=%q, want a failure", got.failed, got.skipped)
	}
}

func TestAMissingBrowserSkipsWhenToolchainsAreNotRequired(t *testing.T) {
	if got := verdict(noBrowser, ""); got.skipped != noBrowser || got.failed != "" {
		t.Errorf("failed=%q skipped=%q, want a skip", got.failed, got.skipped)
	}
}

func TestAFoundBrowserNeitherFailsNorSkips(t *testing.T) {
	if got := verdict("", "1"); got.failed != "" || got.skipped != "" {
		t.Errorf("failed=%q skipped=%q, want neither", got.failed, got.skipped)
	}
}

func TestPlaywrightArm64HeadlessShellIsFound(t *testing.T) {
	install := t.TempDir()
	wanted := filepath.Join(install, "chrome-linux", "headless_shell")
	if err := os.MkdirAll(filepath.Dir(wanted), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wanted, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if found := chromeInsideInstall(install); found != wanted {
		t.Errorf("found %q, want %q", found, wanted)
	}
}
