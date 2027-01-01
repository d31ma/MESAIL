package draft_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mesail.dev/tools/cli/draft"
	"mesail.dev/tools/cli/internal/fake"
)

const stored = `{"schema":1,"clientMessageId":"id-1","recipients":[{"address":"Bob@Example.test","role":"to"},` +
	`{"address":"ops@example.test","role":"cc"},{"address":"gone@other.test","role":"bcc"}],` +
	`"email":{"subject":"Plan","fromAddress":"ada@example.test"},"body":"Hello\u001b[2J\nworld"}`

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(draft.Commands{Environment: world.Environment()}.List(), want, values...)
}

func file(world *fake.World, name string, content string) string {
	world.T.Helper()
	path := filepath.Join(world.Home, name)
	world.Write(path, content, 0o600)
	return path
}

func missing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("%s must not exist: %v", path, err)
	}
}

func silent(world *fake.World) {
	world.T.Helper()
	if len(world.Received) != 0 {
		world.T.Fatalf("got %v", world.Received)
	}
}

func rejected(t *testing.T, body string, flags ...string) {
	t.Helper()
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "draft.json")
	source := file(world, "body.txt", body)
	expect(world, 2, append([]string{"draft", "new", "--out", out, "--body-file", source}, flags...)...)
	missing(t, out)
}

func TestNewWritesADraftForItsOwnerOnlyWithoutSignIn(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "draft.json")
	source := file(world, "body.txt", "Hello\r\nworld\r\n")
	output := expect(world, 0, "draft", "new", "--out", out, "--to", "a@example.test, b@example.test", "--cc", "c@example.test",
		"--bcc", "d@example.test", "--subject", "Plan", "--from", "ada@example.test", "--body-file", source, "--json")
	world.Holds(output, `"path":"`+out+`"`, `"clientMessageId":"`)
	info, err := os.Stat(out)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("got %v %v", info, err)
	}
	world.Holds(expect(world, 0, "draft", "show", out, "--json"), `{"address":"b@example.test","role":"to"}`,
		`{"address":"d@example.test","role":"bcc"}`, `"subject":"Plan"`, `"fromAddress":"ada@example.test"`, `"body":"Hello\nworld\n"`)
	silent(world)
}

func TestNewSaysNothingWasSent(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "draft.json")
	world.Holds(expect(world, 0, "draft", "new", "--out", out, "--to", "a@example.test", "--body-file", file(world, "body.txt", "x")), out, "nothing was sent")
}

func TestTwoDraftsHaveTwoIdentifiers(t *testing.T) {
	world := fake.SignedOut(t, nil)
	source := file(world, "body.txt", "x")
	first := expect(world, 0, "draft", "new", "--out", filepath.Join(world.Home, "one"), "--to", "a@example.test", "--body-file", source, "--json")
	second := expect(world, 0, "draft", "new", "--out", filepath.Join(world.Home, "two"), "--to", "a@example.test", "--body-file", source, "--json")
	if strings.ReplaceAll(first, "/one", "") == strings.ReplaceAll(second, "/two", "") {
		t.Fatalf("got the same identifier: %s", first)
	}
}

func TestNewNeverReplacesAFile(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := file(world, "draft.json", "old")
	expect(world, 6, "draft", "new", "--out", out, "--to", "a@example.test", "--body-file", file(world, "body.txt", "x"))
	if content, _ := os.ReadFile(out); string(content) != "old" {
		t.Fatalf("got %q", content)
	}
}

func TestNewNeedsAFileName(t *testing.T) {
	world := fake.SignedOut(t, nil)
	expect(world, 2, "draft", "new", "--to", "a@example.test", "--body-file", file(world, "body.txt", "x"))
}

func TestNewNeedsABodyFile(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "draft.json")
	expect(world, 2, "draft", "new", "--out", out, "--to", "a@example.test")
	expect(world, 2, "draft", "new", "--out", out, "--to", "a@example.test", "--body-file", filepath.Join(world.Home, "none"))
	missing(t, out)
}

func TestNewNeedsARecipient(t *testing.T) {
	rejected(t, "x")
}

func TestNewRefusesAnAddressWithoutAt(t *testing.T) {
	rejected(t, "x", "--to", "bob")
}

func TestNewRefusesAnAddressWithASpace(t *testing.T) {
	rejected(t, "x", "--to", "bob @example.test")
}

func TestNewRefusesAHiddenCharacterInAnAddress(t *testing.T) {
	rejected(t, "x", "--to", "bob\u202e@example.test")
}

func TestNewRefusesASubjectOfTwoLines(t *testing.T) {
	rejected(t, "x", "--to", "a@example.test", "--subject", "a\r\nBcc: eve@other.test")
}

func TestNewRefusesAHiddenCharacterInTheSender(t *testing.T) {
	rejected(t, "x", "--to", "a@example.test", "--from", "ada\x1b@example.test")
}

func TestNewRefusesATextThatIsTooLarge(t *testing.T) {
	rejected(t, strings.Repeat("a", 384<<10+1), "--to", "a@example.test")
}

func TestNewNeverCutsATextWithWindowsLineEnds(t *testing.T) {
	rejected(t, strings.Repeat("a\r\n", 384<<10/3+1), "--to", "a@example.test")
}

func TestNewRefusesATextThatIsNotUTF8(t *testing.T) {
	rejected(t, "a\xff", "--to", "a@example.test")
}

func TestNewRefusesMoreThanOneHundredRecipients(t *testing.T) {
	many := []string{}
	for number := range 101 {
		many = append(many, strconv.Itoa(number)+"@example.test")
	}
	rejected(t, "x", "--to", strings.Join(many, ","))
}

func TestShowGivesEveryRecipientAndTheCleanText(t *testing.T) {
	world := fake.SignedOut(t, nil)
	output := expect(world, 0, "draft", "show", file(world, "d.json", stored))
	world.Holds(output, "From: ada@example.test", "To: Bob@Example.test", "Cc: ops@example.test", "Bcc: gone@other.test", "Subject: Plan", "| Hello[2J\n| world", "not shown: 1\n")
	world.Clean(output)
}

func unread(t *testing.T, content string) {
	t.Helper()
	world := fake.SignedOut(t, nil)
	expect(world, 2, "draft", "show", file(world, "d.json", content))
}

func TestShowRefusesAFieldItDoesNotKnow(t *testing.T) {
	unread(t, strings.Replace(stored, `"schema":1`, `"schema":1,"attachmentIds":["att_1"]`, 1))
}

func TestShowRefusesAnotherSchema(t *testing.T) {
	unread(t, strings.Replace(stored, `"schema":1`, `"schema":2`, 1))
}

func TestShowRefusesAnotherRole(t *testing.T) {
	unread(t, strings.Replace(stored, `"role":"cc"`, `"role":"reply-to"`, 1))
}

func TestShowRefusesAnEmptyIdentifier(t *testing.T) {
	unread(t, strings.Replace(stored, `"id-1"`, `""`, 1))
}

func TestShowRefusesAFileThatIsNoDraft(t *testing.T) {
	unread(t, "Hello")
}

func TestShowRefusesAMissingFile(t *testing.T) {
	world := fake.SignedOut(t, nil)
	expect(world, 2, "draft", "show", filepath.Join(world.Home, "none"))
}

func TestCheckShowsEachRecipientAndSendsNothing(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"POST directory/recipients/resolve": `{"recipients":[` +
		`{"address":"bob@example.test","displayName":"Bob\u001b[2J","kind":"member","allowedDeliveries":["chat","email","both"]},` +
		`{"address":"ops@example.test","displayName":"Ops","kind":"channel","allowedDeliveries":["chat"]}]}`})
	output := expect(world, 0, "draft", "check", file(world, "d.json", stored))
	world.Holds(output, "to  Bob@Example.test  member  Bob[2J  delivery: chat, email, both", "cc  ops@example.test  channel  Ops  delivery: chat", "bcc  gone@other.test  unknown    delivery: ")
	world.Clean(output)
	want := `POST directory/recipients/resolve {"addresses":["Bob@Example.test","ops@example.test","gone@other.test"]}`
	if len(world.Received) != 1 || world.Received[0] != want {
		t.Fatalf("got %v", world.Received)
	}
}

func TestCheckGivesJSON(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"POST directory/recipients/resolve": `{"recipients":[]}`})
	world.Holds(expect(world, 0, "draft", "check", file(world, "d.json", stored), "--json"),
		`{"address":"gone@other.test","role":"bcc","kind":"unknown","displayName":"","allowedDeliveries":[]}`)
}

func TestCheckKeepsTheRefusalOfTheServer(t *testing.T) {
	world := fake.SignedIn(t, nil)
	expect(world, 5, "draft", "check", file(world, "d.json", stored))
}

func TestCheckRefusesABadDraftBeforeAnyRequest(t *testing.T) {
	world := fake.SignedIn(t, nil)
	expect(world, 2, "draft", "check", file(world, "d.json", "Hello"))
	silent(world)
}

func TestCheckNeedsASession(t *testing.T) {
	world := fake.SignedOut(t, nil)
	expect(world, 3, "draft", "check", file(world, "d.json", stored))
}

func TestDraftTextIsMarkedUntrustedAndNoCommandSends(t *testing.T) {
	marked := map[string]string{"draft new": "", "draft show": "clientMessageId recipients email body", "draft check": "recipients"}
	for _, each := range (draft.Commands{}).List() {
		untrusted := []string{}
		for _, field := range each.Output {
			if field.Untrusted {
				untrusted = append(untrusted, field.Name)
			}
		}
		if got := strings.Join(untrusted, " "); got != marked[each.Name] {
			t.Errorf("%s: got %q", each.Name, got)
		}
	}
	if count := len((draft.Commands{}).List()); count != 3 {
		t.Fatalf("got %d commands", count)
	}
}

func TestNewRefusesAFolderThatIsNotThere(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "none", "draft.json")
	expect(world, 2, "draft", "new", "--out", out, "--to", "a@example.test", "--body-file", file(world, "body.txt", "x"))
	missing(t, out)
}

func TestNewRefusesAFolderAsTheText(t *testing.T) {
	world := fake.SignedOut(t, nil)
	out := filepath.Join(world.Home, "draft.json")
	expect(world, 2, "draft", "new", "--out", out, "--to", "a@example.test", "--body-file", world.Home)
	missing(t, out)
}

func TestShowSaysNothingOfHiddenCharactersInACleanText(t *testing.T) {
	world := fake.SignedOut(t, nil)
	output := expect(world, 0, "draft", "show", file(world, "d.json", strings.Replace(stored, `\u001b[2J`, "\\t", 1)))
	if strings.Contains(output, "not shown") {
		t.Fatalf("got %q", output)
	}
}

func TestShowRefusesTextAfterTheDraft(t *testing.T) {
	unread(t, stored+`{"body":"more"}`)
}

func TestShowRefusesADraftWithoutARecipient(t *testing.T) {
	unread(t, `{"schema":1,"clientMessageId":"id-1","recipients":[],"email":{"subject":""},"body":""}`)
}

func TestShowRefusesAHiddenAddress(t *testing.T) {
	unread(t, strings.Replace(stored, "ops@example.test", "ops\\u202e@example.test", 1))
}
