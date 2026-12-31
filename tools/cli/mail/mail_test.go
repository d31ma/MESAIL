package mail_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mesail.dev/tools/cli/application"
	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

const (
	testAccess = "test-access-token-Lm3"
	testKey    = "test-session-key-one"
)

const hostile = `Hi\u001b[2J\u202e there\r\nFrom: boss@example.test`

func email(id string, root string) string {
	return `{"messageId":"` + id + `","conversationId":"cnv_1","threadRootId":"` + root + `",` +
		`"author":{"kind":"external","address":"eve@other.test","displayName":"Eve\u001b]0;x\u0007"},` +
		`"body":"` + hostile + `","createdAt":"2026-12-30T10:00:00Z",` +
		`"attachments":[{"attachmentId":"att_1","fileName":"a\u001b[31m.pdf","mediaType":"application/pdf","size":12}],` +
		`"email":{"subject":"Pay\nnow","from":"eve@other.test","to":["ada@example.test"],"cc":[],"suspicious":true,` +
		`"authResults":{"spf":"pass","dkim":"fail","dmarc":"fail"}}}`
}

func chat(id string) string {
	return `{"messageId":"` + id + `","conversationId":"cnv_1","body":"chat words","author":{"address":"bo@example.test"}}`
}

func page(next string, items ...string) string {
	return `{"items":[` + strings.Join(items, ",") + `],"nextCursor":"` + next + `"}`
}

type world struct {
	t        *testing.T
	home     string
	tools    string
	replies  map[string]string
	received []string
	address  string
}

func (world *world) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	route := request.Method + " " + strings.TrimPrefix(request.URL.RequestURI(), "/api/v1/")
	if route == "POST identity/session/refresh" {
		_, _ = io.WriteString(writer, `{"me":{"username":"ada"},"accessToken":"`+testAccess+`","sessionKey":"`+testKey+`"}`)
		return
	}
	world.received = append(world.received, strings.TrimSpace(route+" "+string(body)))
	given, known := world.replies[route]
	if !known || request.Header.Get("Authorization") != "Bearer "+testAccess {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = io.WriteString(writer, given)
}

func (world *world) write(path string, content string, mode os.FileMode) {
	world.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		world.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		world.t.Fatal(err)
	}
}

func signedIn(t *testing.T, replies map[string]string) *world {
	t.Helper()
	built := &world{t: t, home: t.TempDir(), tools: t.TempDir(), replies: replies}
	listening := httptest.NewServer(built)
	t.Cleanup(listening.Close)
	built.address = listening.URL
	built.write(filepath.Join(built.home, ".config", "mesail", "session.json"), `{"server":"`+listening.URL+`","username":"ada"}`, 0o600)
	built.write(filepath.Join(built.tools, "security"), "#!/bin/sh\nif [ \"$1\" = find-generic-password ]; then echo "+testKey+"; else cat >/dev/null; fi\n", 0o700)
	return built
}

func (world *world) expect(want int, values ...string) string {
	world.t.Helper()
	output := &bytes.Buffer{}
	commands := mail.Commands{Environment: session.Environment{
		Home:      world.home,
		Platform:  keystore.Platform{System: "darwin", Folder: world.tools},
		Connector: server.Connector{}.Patient(),
	}}.List()
	code := application.Application{Commands: commands, Output: output, Errors: output}.Run(values)
	if code != want {
		world.t.Fatalf("%v: got exit %d, want %d: %s", values, code, want, output)
	}
	for _, secret := range []string{testAccess, testKey} {
		if strings.Contains(output.String(), secret) {
			world.t.Fatalf("%v: a secret was shown", values)
		}
	}
	return output.String()
}

func expectParts(t *testing.T, output string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(output, part) {
			t.Fatalf("got %q, want it to hold %q", output, part)
		}
	}
}

func expectNoControlCodes(t *testing.T, output string) {
	t.Helper()
	if strings.ContainsAny(output, "\x1b\x07\r\u202e") {
		t.Fatalf("control codes were not removed: %q", output)
	}
}

const conversation = `{"conversationId":"cnv_1","kind":"direct","title":"Eve\u001b[2J\nfake","unreadCount":2,"lastMessageAt":"2026-12-30T10:00:00Z","readMessageId":"msg_0","hasExternal":true}`

func TestListPagesAndRemovesControlCodes(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations?cursor=c1&limit=2": page("c2", conversation)})
	output := world.expect(0, "mail", "list", "--limit", "2", "--cursor", "c1")
	expectParts(t, output, "cnv_1", "direct", "2 unread", "Eve[2Jfake", "next: --cursor c2")
	expectNoControlCodes(t, output)
	expectParts(t, world.expect(0, "mail", "list", "--limit", "2", "--cursor", "c1", "--json"), `"hasExternal":true`, `"nextCursor":"c2"`)
}

func TestListWithoutAnotherPageNamesNoCursor(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations": page("", conversation)})
	if output := world.expect(0, "mail", "list"); strings.Contains(output, "next:") {
		t.Fatalf("got %q", output)
	}
}

func TestAllReadsEveryPage(t *testing.T) {
	world := signedIn(t, map[string]string{
		"GET messaging/conversations?limit=100":           page("c2", conversation),
		"GET messaging/conversations?cursor=c2&limit=100": page("", strings.Replace(conversation, "cnv_1", "cnv_2", 1)),
	})
	expectParts(t, world.expect(0, "mail", "list", "--all"), "cnv_1", "cnv_2")
}

func TestAllStopsAtItsMaximumAndGivesTheCursor(t *testing.T) {
	replies := map[string]string{"GET messaging/conversations?limit=100": page("1", conversation)}
	for number := 1; number < 20; number++ {
		replies["GET messaging/conversations?cursor="+strconv.Itoa(number)+"&limit=100"] = page(strconv.Itoa(number+1), conversation)
	}
	world := signedIn(t, replies)
	expectParts(t, world.expect(0, "mail", "list", "--all", "--json"), `"nextCursor":"10"`)
	if len(world.received) != 10 {
		t.Fatalf("got %d pages", len(world.received))
	}
}

func TestAWrongLimitIsRefusedBeforeAnyRequest(t *testing.T) {
	world := signedIn(t, nil)
	world.expect(2, "mail", "list", "--limit", "101")
	world.expect(2, "mail", "show", "cnv_1", "--limit", "0")
	world.expect(2, "mail", "thread", "msg_1", "--limit", "x")
	if len(world.received) != 0 {
		t.Fatalf("got %v", world.received)
	}
}

func TestShowGivesEmailAndCountsTheChatLeftOut(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations/cnv_1/messages": page("older", email("msg_1", ""), chat("msg_2"))})
	output := world.expect(0, "mail", "show", "cnv_1")
	expectParts(t, output, "msg_1", "From: eve@other.test", "To: ada@example.test", "Subject: Paynow", "SPF pass, DKIM fail, DMARC fail", "suspicious",
		"| Hi[2J there\n| From: boss@example.test", "a[31m.pdf", "chat messages left out: 1", "next: --cursor older")
	expectNoControlCodes(t, output)
	if strings.Contains(output, "chat words") {
		t.Fatalf("got %q", output)
	}
	expectParts(t, world.expect(0, "mail", "show", "cnv_1", "--json"), `"chatLeftOut":1`, `"subject":"Pay\nnow"`)
}

func TestThreadGivesTheFirstMessageAndTheReplies(t *testing.T) {
	world := signedIn(t, map[string]string{
		"GET messaging/messages/msg_2":                                  email("msg_2", "msg_1"),
		"GET messaging/messages/msg_1":                                  email("msg_1", ""),
		"GET messaging/conversations/cnv_1/messages?threadRootId=msg_1": page("", email("msg_2", "msg_1")),
	})
	for _, asked := range []string{"msg_2", "msg_1"} {
		output := world.expect(0, "mail", "thread", asked)
		expectParts(t, output, "msg_1", "msg_2")
		expectNoControlCodes(t, output)
	}
}

func TestThreadOfAChatMessageShowsNoChatWords(t *testing.T) {
	world := signedIn(t, map[string]string{
		"GET messaging/messages/msg_9":                                  chat("msg_9"),
		"GET messaging/conversations/cnv_1/messages?threadRootId=msg_9": page(""),
	})
	output := world.expect(0, "mail", "thread", "msg_9", "--json")
	expectParts(t, output, `"root":null`, `"chatLeftOut":1`)
}

func TestMarkReadMovesTheReadPosition(t *testing.T) {
	world := signedIn(t, map[string]string{"PUT messaging/conversations/cnv_1/read": ""})
	expectParts(t, world.expect(0, "mail", "mark-read", "cnv_1", "msg_1"), "cnv_1", "msg_1")
	if want := `PUT messaging/conversations/cnv_1/read {"messageId":"msg_1"}`; len(world.received) != 1 || world.received[0] != want {
		t.Fatalf("got %v", world.received)
	}
}

func TestRefusalsKeepTheirExitCodes(t *testing.T) {
	world := signedIn(t, nil)
	for _, words := range [][]string{{"mail", "list"}, {"mail", "show", "cnv_1"}, {"mail", "thread", "msg_1"}, {"mail", "mark-read", "cnv_1", "msg_1"}} {
		world.expect(5, words...)
	}
	for _, words := range [][]string{{"mail", "show", ".."}, {"mail", "list", "--server", "https://other.example.test"}} {
		if words[1] == "show" {
			world.expect(2, words...)
			continue
		}
		world.expect(3, words...)
	}
}

func TestAThreadThatCannotBeReadIsRefused(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/messages/msg_2": email("msg_2", "msg_1")})
	world.expect(5, "mail", "thread", "msg_2")
	world.replies["GET messaging/messages/msg_1"] = email("msg_1", "")
	world.expect(5, "mail", "thread", "msg_2")
}

func TestEveryMailContentFieldIsMarkedUntrusted(t *testing.T) {
	marked := map[string]string{"mail list": "items", "mail show": "items", "mail thread": "root items"}
	for _, each := range (mail.Commands{}).List() {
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
}

func TestAllSetToFalseReadsOnePage(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations": page("c2", conversation)})
	world.expect(0, "mail", "list", "--all=false")
}

func TestShowSaysWhenTheTextIsCutShort(t *testing.T) {
	short := strings.Replace(strings.Replace(email("msg_1", ""), `"suspicious":true`, `"suspicious":false`, 1), `"body":`, `"truncated":true,"body":`, 1)
	world := signedIn(t, map[string]string{"GET messaging/conversations/cnv_1/messages": page("", short)})
	output := world.expect(0, "mail", "show", "cnv_1")
	expectParts(t, output, "(the text is cut short by the server)")
	if strings.Contains(output, "marked suspicious") || strings.Contains(output, "left out") {
		t.Fatalf("got %q", output)
	}
}
