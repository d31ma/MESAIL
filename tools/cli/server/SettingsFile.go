package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"mesail.dev/tools/cli/command"
)

type SettingsFile struct {
	Path string
}

func (SettingsFile) At(home string) SettingsFile {
	return SettingsFile{Path: filepath.Join(home, ".config", "mesail", "config.json")}
}

func (file SettingsFile) Read() (Settings, error) {
	content, err := file.content()
	if err != nil {
		return Settings{}, file.refused()
	}
	return file.decoded(content)
}

func (file SettingsFile) content() ([]byte, error) {
	content, err := os.ReadFile(file.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return []byte("{}"), nil
	}
	return content, err
}

func (file SettingsFile) decoded(content []byte) (Settings, error) {
	settings := Settings{}
	if json.Unmarshal(content, &settings) != nil {
		return Settings{}, file.refused()
	}
	return settings, nil
}

func (SettingsFile) refused() error {
	return command.ExitCodes{}.Usage().Failure("the settings file cannot be read")
}
