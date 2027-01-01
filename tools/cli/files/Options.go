package files

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"mesail.dev/tools/cli/command"
)

type Options struct {
	Folder   string
	Checksum string
}

func (options Options) Flags() []command.Flag {
	return []command.Flag{
		{Name: options.out(), Summary: "The folder to save in, it must exist", TakesValue: true},
		{Name: options.expected(), Summary: "Keep the file only if it has this SHA-256", TakesValue: true},
	}
}

func (options Options) Read(request command.Request) (Options, error) {
	folder, err := options.folder(request.Flags[options.out()])
	if err != nil {
		return Options{}, err
	}
	checksum, given := request.Flags[options.expected()]
	return Options{Folder: folder, Checksum: checksum}, options.valid(checksum, given)
}

func (Options) out() string {
	return "out"
}

func (Options) expected() string {
	return "sha256"
}

func (options Options) folder(given string) (string, error) {
	info, err := os.Stat(given)
	if err != nil || !info.IsDir() {
		return "", options.refused("--out must name a folder that exists")
	}
	return filepath.Abs(given)
}

func (options Options) valid(checksum string, given bool) error {
	digest, err := hex.DecodeString(checksum)
	if given && (err != nil || len(digest) != sha256.Size) {
		return options.refused("--sha256 must be 64 hex characters")
	}
	return nil
}

func (Options) refused(message string) error {
	return command.ExitCodes{}.Usage().Failure(message)
}
