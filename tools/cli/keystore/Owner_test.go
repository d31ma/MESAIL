package keystore_test

import (
	"regexp"
	"testing"

	"mesail.dev/tools/cli/keystore"
)

func TestAccountIsOneSafeWordForEachServerAndPerson(t *testing.T) {
	owners := []keystore.Owner{
		owner(),
		{Server: "https://other.example.test", Person: "ada@example.test"},
		{Server: "https://mail.example.test", Person: "bo@example.test"},
		{Server: "ab", Person: "c"},
		{Server: "a", Person: "bc"},
	}
	seen := map[string]bool{}
	for _, each := range owners {
		account := each.Account()
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(account) || seen[account] {
			t.Errorf("got %s", account)
		}
		seen[account] = true
	}
}
