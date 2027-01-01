package draft

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"

	"mesail.dev/tools/cli/command"
)

type File struct {
	Path string
}

func (file File) Create(draft Draft) error {
	opened, err := os.OpenFile(file.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, file.ownerOnly())
	if err != nil {
		return file.uncreated(err)
	}
	encoder := json.NewEncoder(opened)
	encoder.SetIndent("", "  ")
	return file.kept(cmp.Or(encoder.Encode(draft), opened.Close()))
}

func (file File) Read() (Draft, error) {
	opened, err := os.Open(file.Path)
	if err != nil {
		return Draft{}, file.unreadable()
	}
	defer opened.Close()
	draft, err := file.decoded(io.LimitReader(opened, file.largest()))
	if err != nil {
		return Draft{}, err
	}
	return draft, Rules{}.Check(draft)
}

func (file File) decoded(content io.Reader) (Draft, error) {
	decoder := json.NewDecoder(content)
	decoder.DisallowUnknownFields()
	draft := Draft{}
	first := decoder.Decode(&draft)
	_, further := decoder.Token()
	return draft, file.whole(first, further)
}

func (file File) whole(first error, further error) error {
	if first != nil || !errors.Is(further, io.EOF) {
		return file.unreadable()
	}
	return nil
}

func (File) ownerOnly() os.FileMode {
	return 0o600
}

func (File) largest() int64 {
	const mostBytes = 4 << 20
	return mostBytes
}

func (file File) kept(failure error) error {
	if failure != nil {
		return errors.Join(command.ExitCodes{}.Unexpected().Failure("the draft was not written completely"), os.Remove(file.Path))
	}
	return nil
}

func (File) uncreated(err error) error {
	if errors.Is(err, fs.ErrExist) {
		return command.ExitCodes{}.Conflict().Failure("that file is already there, a draft never replaces a file")
	}
	return command.ExitCodes{}.Usage().Failure("the draft file cannot be created there")
}

func (File) unreadable() error {
	return command.ExitCodes{}.Usage().Failure("the file cannot be read as a draft")
}
