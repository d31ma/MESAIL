package session

import (
	"os"
	"path/filepath"

	"mesail.dev/tools/cli/command"
)

type Folder struct {
	Home string
}

func (folder Folder) Path() string {
	return filepath.Join(folder.Home, ".config", "mesail")
}

func (folder Folder) File(name string) string {
	return filepath.Join(folder.Path(), name)
}

func (Folder) FileMode() os.FileMode {
	return 0o600
}

func (folder Folder) Prepare() error {
	if err := folder.homeKnown(); err != nil {
		return err
	}
	return folder.made()
}

func (folder Folder) homeKnown() error {
	if folder.Home == "" {
		return command.ExitCodes{}.Usage().Failure("the home folder is not known")
	}
	return nil
}

func (folder Folder) made() error {
	const folderMode = 0o700
	if os.MkdirAll(folder.Path(), folderMode) != nil {
		return command.ExitCodes{}.Unexpected().Failure("the settings folder cannot be made")
	}
	return nil
}
