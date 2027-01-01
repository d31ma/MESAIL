package mail_test

import (
	"strconv"
	"strings"
	"testing"

	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/mail"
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

type world struct{ *fake.World }

func signedIn(t *testing.T, replies map[string]string) world {
	t.Helper()
	return world{fake.SignedIn(t, replies)}
}

func (world world) expect(want int, values ...string) string {
	world.T.Helper()
	return world.Expect(mail.Commands{Environment: world.Environment()}.List(), want, values...)
}

const conversation = `{"conversationId":"cnv_1","kind":"direct","title":"Eve\u001b[2J\nfake","unreadCount":2,"lastMessageAt":"2026-12-30T10:00:00Z","readMessageId":"msg_0","hasExternal":true}`

func TestListPagesAndRemovesControlCodes(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations?cursor=c1&limit=2": page("c2", conversation)})
	output := world.expect(0, "mail", "list", "--limit", "2", "--cursor", "c1")
	world.Holds(output, "cnv_1", "direct", "2 unread", "Eve[2Jfake", "next: --cursor c2")
	world.Clean(output)
	world.Holds(world.expect(0, "mail", "list", "--limit", "2", "--cursor", "c1", "--json"), `"hasExternal":true`, `"nextCursor":"c2"`)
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
	world.Holds(world.expect(0, "mail", "list", "--all"), "cnv_1", "cnv_2")
}

func TestAllStopsAtItsMaximumAndGivesTheCursor(t *testing.T) {
	replies := map[string]string{"GET messaging/conversations?limit=100": page("1", conversation)}
	for number := 1; number < 20; number++ {
		replies["GET messaging/conversations?cursor="+strconv.Itoa(number)+"&limit=100"] = page(strconv.Itoa(number+1), conversation)
	}
	world := signedIn(t, replies)
	world.Holds(world.expect(0, "mail", "list", "--all", "--json"), `"nextCursor":"10"`)
	if len(world.Received) != 10 {
		t.Fatalf("got %d pages", len(world.Received))
	}
}

func TestAWrongLimitIsRefusedBeforeAnyRequest(t *testing.T) {
	world := signedIn(t, nil)
	world.expect(2, "mail", "list", "--limit", "101")
	world.expect(2, "mail", "show", "cnv_1", "--limit", "0")
	world.expect(2, "mail", "thread", "msg_1", "--limit", "x")
	if len(world.Received) != 0 {
		t.Fatalf("got %v", world.Received)
	}
}

func TestShowGivesEmailAndCountsTheChatLeftOut(t *testing.T) {
	world := signedIn(t, map[string]string{"GET messaging/conversations/cnv_1/messages": page("older", email("msg_1", ""), chat("msg_2"))})
	output := world.expect(0, "mail", "show", "cnv_1")
	world.Holds(output, "msg_1", "From: eve@other.test", "To: ada@example.test", "Subject: Paynow", "SPF pass, DKIM fail, DMARC fail", "suspicious",
		"| Hi[2J there\n| From: boss@example.test", "a[31m.pdf", "chat messages left out: 1", "next: --cursor older")
	world.Clean(output)
	if strings.Contains(output, "chat words") {
		t.Fatalf("got %q", output)
	}
	world.Holds(world.expect(0, "mail", "show", "cnv_1", "--json"), `"chatLeftOut":1`, `"subject":"Pay\nnow"`)
}

func TestThreadGivesTheFirstMessageAndTheReplies(t *testing.T) {
	world := signedIn(t, map[string]string{
		"GET messaging/messages/msg_2":                                  email("msg_2", "msg_1"),
		"GET messaging/messages/msg_1":                                  email("msg_1", ""),
		"GET messaging/conversations/cnv_1/messages?threadRootId=msg_1": page("", email("msg_2", "msg_1")),
	})
	for _, asked := range []string{"msg_2", "msg_1"} {
		output := world.expect(0, "mail", "thread", asked)
		world.Holds(output, "msg_1", "msg_2")
		world.Clean(output)
	}
}

func TestThreadOfAChatMessageShowsNoChatWords(t *testing.T) {
	world := signedIn(t, map[string]string{
		"GET messaging/messages/msg_9":                                  chat("msg_9"),
		"GET messaging/conversations/cnv_1/messages?threadRootId=msg_9": page(""),
	})
	output := world.expect(0, "mail", "thread", "msg_9", "--json")
	world.Holds(output, `"root":null`, `"chatLeftOut":1`)
}

func TestMarkReadMovesTheReadPosition(t *testing.T) {
	world := signedIn(t, map[string]string{"PUT messaging/conversations/cnv_1/read": ""})
	world.Holds(world.expect(0, "mail", "mark-read", "cnv_1", "msg_1"), "cnv_1", "msg_1")
	if want := `PUT messaging/conversations/cnv_1/read {"messageId":"msg_1"}`; len(world.Received) != 1 || world.Received[0] != want {
		t.Fatalf("got %v", world.Received)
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
	world.Replies["GET messaging/messages/msg_1"] = email("msg_1", "")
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
	world.Holds(output, "(the text is cut short by the server)")
	if strings.Contains(output, "marked suspicious") || strings.Contains(output, "left out") {
		t.Fatalf("got %q", output)
	}
}
