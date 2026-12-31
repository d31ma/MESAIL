package session

import (
	"os"
	"path/filepath"

	"mesail.dev/tools/cli/command"
)

type Folder struct {
	Home string
}

func (folder Folder) File(name string) string {
	return filepath.Join(folder.Home, ".config", "mesail", name)
}

func (Folder) OwnerOnly() os.FileMode {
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
	const ownerOnly = 0o700
	if os.MkdirAll(filepath.Dir(folder.File("session.json")), ownerOnly) != nil {
		return command.ExitCodes{}.Unexpected().Failure("the settings folder cannot be made")
	}
	return nil
}
