package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func withPart(t *testing.T) (string, *os.Root) {
	t.Helper()
	folder := t.TempDir()
	write(t, filepath.Join(folder, "part"), "new")
	root, err := os.OpenRoot(folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return folder, root
}

func keeps(t *testing.T, path string, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s holds %q, want %q (%v)", path, got, want, err)
	}
}

func TestAFolderWithoutHardLinksStillGetsTheFile(t *testing.T) {
	folder, root := withPart(t)
	if err := (Saver{}).linkedOrMoved(root, "part", "report", errors.New("no hard links here")); err != nil {
		t.Fatal(err)
	}
	keeps(t, filepath.Join(folder, "report"), "new")
}

func TestWithoutHardLinksAFileIsStillNotReplaced(t *testing.T) {
	folder, root := withPart(t)
	write(t, filepath.Join(folder, "report"), "old")
	err := (Saver{}).linkedOrMoved(root, "part", "report", errors.New("no hard links here"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("got %v", err)
	}
	keeps(t, filepath.Join(folder, "report"), "old")
}
