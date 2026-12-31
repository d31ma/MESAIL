package session

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"mesail.dev/tools/cli/command"
)

type RecordFile struct {
	Path string
}

func (RecordFile) At(home string) RecordFile {
	return RecordFile{Path: Folder{Home: home}.File("session.json")}
}

func (file RecordFile) Read() (Record, error) {
	content, err := os.ReadFile(file.Path)
	return file.found(content, err)
}

func (file RecordFile) Absent() error {
	_, err := os.Stat(file.Path)
	return file.missing(err)
}

func (file RecordFile) Write(record Record) error {
	content, err := json.Marshal(record)
	if err != nil {
		return file.refused()
	}
	return file.stored(content)
}

func (file RecordFile) Remove() error {
	return file.removed(os.Remove(file.Path))
}

func (file RecordFile) found(content []byte, err error) (Record, error) {
	if errors.Is(err, fs.ErrNotExist) {
		return Record{}, command.ExitCodes{}.NotSignedIn().Failure("not signed in")
	}
	return file.decoded(content, err)
}

func (file RecordFile) missing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return command.ExitCodes{}.Conflict().Failure("a session is already kept, run mesail signout first")
}

func (file RecordFile) removed(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return file.checked(err)
}

func (file RecordFile) decoded(content []byte, err error) (Record, error) {
	record := Record{}
	if err != nil || json.Unmarshal(content, &record) != nil {
		return Record{}, file.damaged()
	}
	return record, nil
}

func (file RecordFile) stored(content []byte) error {
	return file.checked(os.WriteFile(file.Path, content, Folder{}.FileMode()))
}

func (file RecordFile) checked(err error) error {
	if err != nil {
		return file.refused()
	}
	return nil
}

func (RecordFile) damaged() error {
	return command.ExitCodes{}.Unexpected().Failure("the session file is damaged, delete ~/.config/mesail/session.json and sign in again")
}

func (RecordFile) refused() error {
	return command.ExitCodes{}.Unexpected().Failure("the session file cannot be used")
}
