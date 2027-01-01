package draft

import (
	"crypto/rand"
	"io"
	"os"
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Composer struct{}

func (composer Composer) Compose(request command.Request) (Draft, error) {
	body, err := composer.text(request.Flags[Options{}.BodyFile().Name])
	if err != nil {
		return Draft{}, err
	}
	draft := Draft{
		Schema:          Draft{}.CurrentSchema(),
		ClientMessageID: rand.Text(),
		Recipients:      composer.recipients(request),
		Email:           composer.email(request),
		Body:            body,
	}
	return draft, Rules{}.Check(draft)
}

func (composer Composer) text(path string) (string, error) {
	opened, err := os.Open(path)
	if err != nil {
		return "", composer.unread()
	}
	defer opened.Close()
	content, err := io.ReadAll(io.LimitReader(opened, int64(Rules{}.LargestBody())+1))
	return composer.whole(content, err)
}

func (composer Composer) whole(content []byte, err error) (string, error) {
	if err != nil || len(content) > (Rules{}).LargestBody() {
		return "", composer.unread()
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n"), nil
}

func (Composer) unread() error {
	return command.ExitCodes{}.Usage().Failure("--body-file must name a readable file of at most 384 KiB")
}

func (Composer) email(request command.Request) Email {
	return Email{Subject: request.Flags[Options{}.Subject().Name], FromAddress: request.Flags[Options{}.From().Name]}
}

func (composer Composer) recipients(request command.Request) []Recipient {
	options := Options{}
	return slices.Concat(
		composer.named(request, options.To()),
		composer.named(request, options.Cc()),
		composer.named(request, options.Bcc()),
	)
}

func (composer Composer) named(request command.Request, role command.Flag) []Recipient {
	all := []Recipient{}
	for _, each := range strings.FieldsFunc(request.Flags[role.Name], composer.separates) {
		all = append(all, Recipient{Address: strings.TrimSpace(each), Role: role.Name})
	}
	return all
}

func (Composer) separates(letter rune) bool {
	return letter == ','
}
