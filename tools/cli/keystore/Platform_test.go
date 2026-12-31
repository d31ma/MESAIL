package keystore_test

import (
	"runtime"
	"testing"

	"mesail.dev/tools/cli/keystore"
)

func TestCurrentPlatformLooksInTheSystemFolder(t *testing.T) {
	want := keystore.Platform{System: runtime.GOOS, Folder: "/usr/bin"}
	if got := (keystore.Platform{}).Current(); got != want {
		t.Errorf("got %+v", got)
	}
}

func TestPlatformWithoutAKeyStoreIsRefused(t *testing.T) {
	without := []keystore.Platform{
		{System: "darwin", Folder: t.TempDir()},
		{System: "linux", Folder: t.TempDir()},
		{System: "windows", Folder: "/usr/bin"},
	}
	for _, platform := range without {
		_, err := platform.Store()
		assertExit(t, err, 1)
	}
}

func TestPlatformGivesAPersonTimeToUnlock(t *testing.T) {
	store := fake(t, "security", answer{}).store(t, "darwin")
	if store.Tool.Timeout.Minutes() != 2 {
		t.Errorf("got %v", store.Tool.Timeout)
	}
}
