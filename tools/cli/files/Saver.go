package files

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Saver struct {
	Folder   string
	Checksum string
	Largest  int64
}

func (saver Saver) Save(name string, content io.Reader) (Saved, error) {
	root, err := os.OpenRoot(saver.Folder)
	if err != nil {
		return Saved{}, saver.unusable()
	}
	defer root.Close()
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, saver.ownerOnly())
	if err != nil {
		return Saved{}, saver.uncreated(err)
	}
	saved, err := saver.filled(file, content)
	saved.Path = filepath.Join(saver.Folder, name)
	return saver.kept(root, name, saved, cmp.Or(err, file.Close()))
}

func (Saver) ownerOnly() os.FileMode {
	return 0o600
}

func (saver Saver) filled(file io.Writer, content io.Reader) (Saved, error) {
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, digest), io.LimitReader(content, saver.Largest+1))
	saved := Saved{Size: size, SHA256: hex.EncodeToString(digest.Sum(nil))}
	return saved, cmp.Or(saver.stopped(err), saver.oversized(size), saver.different(saved.SHA256))
}

func (Saver) stopped(err error) error {
	if err != nil {
		return command.ExitCodes{}.Unavailable().Failure("the file was not downloaded completely")
	}
	return nil
}

func (saver Saver) oversized(size int64) error {
	if size > saver.Largest {
		return command.ExitCodes{}.Unexpected().Failure("the file is larger than this tool accepts")
	}
	return nil
}

func (saver Saver) different(checksum string) error {
	if saver.Checksum != "" && !strings.EqualFold(saver.Checksum, checksum) {
		return command.ExitCodes{}.Conflict().Failure("the file does not have the expected checksum")
	}
	return nil
}

func (saver Saver) kept(root *os.Root, name string, saved Saved, failure error) (Saved, error) {
	if failure != nil {
		return Saved{}, errors.Join(failure, root.Remove(name))
	}
	return saved, nil
}

func (saver Saver) uncreated(err error) error {
	if errors.Is(err, fs.ErrExist) {
		return command.ExitCodes{}.Conflict().Failure("a file with that name is already in the folder")
	}
	return saver.unusable()
}

func (Saver) unusable() error {
	return command.ExitCodes{}.Unexpected().Failure("the file cannot be created in the folder")
}
