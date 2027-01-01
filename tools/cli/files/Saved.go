package files

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Saved struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func (saved Saved) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %d bytes  sha256 %s", saved.Path, saved.Size, saved.SHA256))
}

func (Saved) Fields() []command.Field {
	return []command.Field{
		{Name: "path", Type: command.Types{}.Text(), Summary: "The file that was written, its name can come from the sender", Untrusted: true},
		{Name: "size", Type: command.Types{}.Number(), Summary: "Bytes in the file"},
		{Name: "sha256", Type: command.Types{}.Text(), Summary: "SHA-256 of the file that was written"},
	}
}
