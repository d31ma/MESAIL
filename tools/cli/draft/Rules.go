package draft

import (
	"cmp"
	"strings"
	"unicode"
	"unicode/utf8"

	"mesail.dev/tools/cli/command"
)

type Rules struct{}

func (rules Rules) Check(draft Draft) error {
	return cmp.Or(
		rules.refused(draft.Schema == draft.CurrentSchema(), "the draft has an unknown schema"),
		rules.refused(rules.identified(draft.ClientMessageID), "the draft needs a client message id of 1 to 200 characters"),
		rules.refused(rules.counted(len(draft.Recipients)), "a draft needs 1 to 100 recipients"),
		rules.addressed(draft.Recipients),
		rules.refused(rules.sender(draft.Email.FromAddress), "the sender address is not valid"),
		rules.refused(rules.visible(draft.Email.Subject), "the subject must be one line without hidden characters"),
		rules.refused(rules.sized(draft.Body), "the text must be UTF-8 and at most 384 KiB"),
	)
}

func (Rules) LargestBody() int {
	return 384 << 10
}

func (rules Rules) addressed(recipients []Recipient) error {
	failures := []error{}
	for _, each := range recipients {
		failures = append(failures, rules.recipient(each))
	}
	return cmp.Or(failures...)
}

func (rules Rules) recipient(recipient Recipient) error {
	return cmp.Or(
		rules.refused(recipient.Label() != "", "a recipient must be to, cc or bcc"),
		rules.refused(rules.wellFormed(recipient.Address), "not a valid address: "+command.Plain{}.Text(recipient.Address)),
	)
}

func (rules Rules) wellFormed(address string) bool {
	local, domain, found := strings.Cut(address, "@")
	return found && local != "" && domain != "" && !strings.Contains(domain, "@") && !strings.ContainsFunc(address, unicode.IsSpace) && rules.visible(address)
}

func (rules Rules) sender(address string) bool {
	return address == "" || rules.wellFormed(address)
}

func (Rules) visible(value string) bool {
	return command.Plain{}.Text(value) == value
}

func (Rules) identified(id string) bool {
	const longest = 200
	return id != "" && len(id) <= longest
}

func (Rules) counted(recipients int) bool {
	const most = 100
	return recipients > 0 && recipients <= most
}

func (rules Rules) sized(body string) bool {
	return len(body) <= rules.LargestBody() && utf8.ValidString(body)
}

func (Rules) refused(valid bool, message string) error {
	if valid {
		return nil
	}
	return command.ExitCodes{}.Usage().Failure(message)
}
