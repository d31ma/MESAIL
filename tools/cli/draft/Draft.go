package draft

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"mesail.dev/tools/cli/command"
)

type Draft struct {
	Schema          int         `json:"schema"`
	ClientMessageID string      `json:"clientMessageId"`
	Recipients      []Recipient `json:"recipients"`
	Email           Email       `json:"email"`
	Body            string      `json:"body"`
}

func (Draft) CurrentSchema() int {
	return 1
}

func (draft Draft) Addresses() []string {
	return draft.addresses()
}

func (draft Draft) Text() string {
	lines := []string{"From: " + command.Plain{}.Text(draft.Email.FromAddress)}
	lines = append(lines, draft.addressed()...)
	lines = append(lines, "Subject: "+command.Plain{}.Text(draft.Email.Subject))
	lines = append(lines, draft.hidden()...)
	lines = append(lines, draft.quoted()...)
	return strings.Join(lines, "\n")
}

func (draft Draft) addresses() []string {
	all := []string{}
	for _, each := range draft.Recipients {
		all = append(all, each.Address)
	}
	return all
}

func (draft Draft) addressed() []string {
	lines := []string{}
	for _, each := range draft.Recipients {
		lines = append(lines, each.Line())
	}
	return lines
}

func (draft Draft) quoted() []string {
	lines := []string{}
	for _, each := range (command.Plain{}).Lines(draft.Body) {
		lines = append(lines, "| "+each)
	}
	return lines
}

func (draft Draft) hidden() []string {
	shown := strings.Join(command.Plain{}.Lines(draft.Body), "\n")
	removed := utf8.RuneCountInString(draft.Body) - utf8.RuneCountInString(shown)
	if removed == 0 {
		return nil
	}
	return []string{fmt.Sprintf("Hidden characters in the text that are not shown: %d", removed)}
}
