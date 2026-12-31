package command_test

import (
	"testing"

	"mesail.dev/tools/cli/command"
)

func TestPlainTextHasNoControlOrHiddenCharacters(t *testing.T) {
	given := "Ada\x1b[31m\r\n\t\x00\u202eLovelace\u200b \u00e9"
	if got := (command.Plain{}).Text(given); got != "Ada[31mLovelace \u00e9" {
		t.Fatalf("got %q", got)
	}
}
