package files_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	leftover = ".mesail-part-ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbered = ".mesail-part-234567ABCDEFGHIJKLMNOPQRST"
)

func madeOld(t *testing.T, path string, age time.Duration) {
	t.Helper()
	then := time.Now().Add(-age)
	if err := os.Chtimes(path, then, then); err != nil {
		t.Fatal(err)
	}
}

func aged(t *testing.T, path string, age time.Duration) {
	t.Helper()
	if err := os.WriteFile(path, []byte("part"), 0o600); err != nil {
		t.Fatal(err)
	}
	madeOld(t, path, age)
}

func downloadedInto(t *testing.T, folder string) {
	t.Helper()
	expect(serving(t, named("report.pdf")), 0, "attachment", "get", "att_1", "--out", folder)
}

func TestAnOldPartFileIsRemovedByTheNextDownload(t *testing.T) {
	folder := t.TempDir()
	aged(t, filepath.Join(folder, leftover), 25*time.Hour)
	aged(t, filepath.Join(folder, numbered), 25*time.Hour)
	downloadedInto(t, folder)
	if got := entries(t, folder); got != "att_1-report.pdf" {
		t.Fatalf("got %q", got)
	}
}

func TestAPartFileThatMayStillBeInUseStays(t *testing.T) {
	folder := t.TempDir()
	aged(t, filepath.Join(folder, leftover), 23*time.Hour)
	downloadedInto(t, folder)
	holds(t, filepath.Join(folder, leftover), "part")
}

func TestNoOtherFileIsRemoved(t *testing.T) {
	folder := t.TempDir()
	others := []string{
		".mesail-part-SHORT", ".mesail-part-abcdefghijklmnopqrstuvwxyz", ".mesail-part-ABCDEFGHIJKLMNOPQRSTUVWXY1",
		".mesail-part-ABCDEFGHIJKLMNOPQRSTUVWXYZ.txt", "mesail-part-ABCDEFGHIJKLMNOPQRSTUVWXYZ", "notes.txt",
	}
	for _, name := range others {
		aged(t, filepath.Join(folder, name), 25*time.Hour)
	}
	if err := os.Mkdir(filepath.Join(folder, numbered), 0o700); err != nil {
		t.Fatal(err)
	}
	madeOld(t, filepath.Join(folder, numbered), 25*time.Hour)
	downloadedInto(t, folder)
	for _, name := range append(others, numbered, "att_1-report.pdf") {
		if _, err := os.Lstat(filepath.Join(folder, name)); err != nil {
			t.Errorf("%s is gone: %v", name, err)
		}
	}
}
