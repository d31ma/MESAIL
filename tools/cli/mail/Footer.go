package mail

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Footer struct {
	ChatLeftOut int
	Next        string
}

func (footer Footer) Lines() []string {
	return append(footer.left(), footer.following()...)
}

func (footer Footer) left() []string {
	if footer.ChatLeftOut == 0 {
		return nil
	}
	return []string{fmt.Sprintf("chat messages left out: %d (chat is not in this version)", footer.ChatLeftOut)}
}

func (footer Footer) following() []string {
	if footer.Next == "" {
		return nil
	}
	return []string{"next: --cursor " + command.Plain{}.Text(footer.Next)}
}
