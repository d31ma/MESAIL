package draft

import "mesail.dev/tools/cli/command"

type Written struct {
	Path            string `json:"path"`
	ClientMessageID string `json:"clientMessageId"`
}

func (written Written) Text() string {
	return "draft written to " + command.Plain{}.Text(written.Path) + ", nothing was sent"
}
