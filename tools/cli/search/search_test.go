package search_test

import (
	"testing"

	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/search"
)

const hit = `{"messageId":"msg_1","conversationId":"cnv_1","snippet":"Hi\u001b[2J\u202e\r\nthere","createdAt":"2026-12-30T10:00:00Z"}`

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(search.Commands{Environment: world.Environment()}.List(), want, values...)
}

func TestFiltersBecomeTheRightQuery(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET search?author=bo%40example.test&cursor=c1&from=2026-11-01&hasAttachment=true&isEmail=true&limit=2&q=pay+now&to=2026-11-10": `{"items":[` + hit + `],"nextCursor":"c2"}`,
	})
	output := expect(world, 0, "search", "pay now", "--from", "2026-11-01", "--to", "2026-11-10", "--author", "bo@example.test", "--attachment", "--email", "--limit", "2", "--cursor", "c1")
	world.Holds(output, "msg_1", "cnv_1", "2026-12-30T10:00:00Z", "Hi[2Jthere", "next: --cursor c2")
	world.Clean(output)
}

func TestNoWordsAndNoFiltersSendNoQuery(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET search": `{"items":[],"nextCursor":""}`})
	world.Holds(expect(world, 0, "search", "", "--json"), `"items":[]`)
}

func TestAFilterSetToFalseIsSentAsFalse(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET search?hasAttachment=false&q=a": `{"items":[]}`})
	expect(world, 0, "search", "a", "--attachment=false")
}

func TestAllReadsEveryPageWithTheSameFilters(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET search?limit=100&q=a":           `{"items":[` + hit + `],"nextCursor":"c2"}`,
		"GET search?cursor=c2&limit=100&q=a": `{"items":[` + hit + `],"nextCursor":""}`,
	})
	world.Holds(expect(world, 0, "search", "a", "--all", "--json"), `"nextCursor":""`)
}

func TestAWrongLimitIsRefusedBeforeAnyRequest(t *testing.T) {
	world := fake.SignedIn(t, nil)
	expect(world, 2, "search", "a", "--limit", "101")
	if len(world.Received) != 0 {
		t.Fatalf("got %v", world.Received)
	}
}

func TestSearchNeedsASession(t *testing.T) {
	expect(fake.SignedOut(t, nil), 3, "search", "a")
}

func TestHitsAreMarkedUntrusted(t *testing.T) {
	if !(search.Commands{}).List()[0].Output[0].Untrusted {
		t.Fatal("items must be untrusted")
	}
}
