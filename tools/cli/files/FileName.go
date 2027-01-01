package files

import (
	"cmp"
	"mime"
	"net/http"
	"strings"

	"mesail.dev/tools/cli/command"
)

type FileName struct{}

func (name FileName) Offered(header http.Header, identifier string) string {
	_, parameters, _ := mime.ParseMediaType(header.Get("Content-Disposition"))
	joined := name.cleaned(identifier) + "-" + name.cleaned(parameters["filename"])
	return cmp.Or(name.short(strings.Trim(joined, "-")), name.unnamed())
}

func (name FileName) Email(identifier string) string {
	return cmp.Or(name.short(name.cleaned(identifier)), name.unnamed()) + ".eml"
}

func (name FileName) cleaned(given string) string {
	printable := command.Plain{}.Text(given)
	last := printable[strings.LastIndexAny(printable, `/\`)+1:]
	return strings.TrimLeft(last, ".- ")
}

func (FileName) short(given string) string {
	const mostBytes = 200
	return strings.ToValidUTF8(given[:min(len(given), mostBytes)], "")
}

func (FileName) unnamed() string {
	return "download"
}
