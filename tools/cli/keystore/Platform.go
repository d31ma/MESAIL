package keystore

import (
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type Platform struct {
	System string
	Folder string
}

func (Platform) Current() Platform {
	const folder = "/usr/bin"
	return Platform{System: runtime.GOOS, Folder: folder}
}

func (platform Platform) Store() (Store, error) {
	dialect, known := platform.dialects()[platform.System]
	return platform.installed(dialect, known)
}

func (Platform) dialects() map[string]Dialect {
	return map[string]Dialect{"darwin": Keychain{}, "linux": SecretService{}}
}

func (platform Platform) installed(dialect Dialect, known bool) (Store, error) {
	if !known || !platform.present(dialect) {
		return Store{}, Failures{}.NoStore()
	}
	return Store{Tool: platform.tool(dialect), Dialect: dialect}, nil
}

func (platform Platform) present(dialect Dialect) bool {
	_, err := os.Stat(platform.path(dialect))
	return err == nil
}

func (platform Platform) path(dialect Dialect) string {
	return filepath.Join(platform.Folder, dialect.Name())
}

func (platform Platform) tool(dialect Dialect) Tool {
	const unlockTime = 2 * time.Minute
	return Tool{Path: platform.path(dialect), Timeout: unlockTime}
}
