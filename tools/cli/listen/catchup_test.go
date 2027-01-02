package listen_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"mesail.dev/tools/cli/internal/fake"
)

const (
	conversationsRoute = "GET messaging/conversations?limit=100"
	syncRoute          = "POST messaging/sync"
	before             = "2026-12-31T09:00:00Z"
	after              = "2026-12-31T10:00:00Z"
)

func conversation(id string, change string, read string) string {
	return `{"conversationId":"` + id + `","title":"Title secret","lastMessageAt":"` + before + `","lastChangeId":"` + change + `","readMessageId":"` + read + `"}`
}

func listed(conversations ...string) string {
	return `{"items":[` + strings.Join(conversations, ",") + `]}`
}

func emailAt(id string, created string, further string) string {
	return `{"messageId":"` + id + `","conversationId":"c1","createdAt":"` + created + `","email":{"subject":"Subject secret"}` + further + `}`
}

func synced(next string, messages ...string) string {
	return `{"conversations":[{"conversationId":"c1","state":"changed","messages":[` + strings.Join(messages, ",") + `],"next":"` + next + `","more":false}]}`
}

func inTurn(world *fake.World, route string, replies ...string) {
	world.Pages[route] = func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, replies[0])
		replies = replies[min(1, len(replies)-1):]
	}
}

func printed(output string) []string {
	found := []string{}
	for _, line := range lines(output) {
		found = append(found, line[:strings.Index(line, `,"time"`)])
	}
	return found
}

func notice(kind string, message string) string {
	return `{"type":"` + kind + `","conversationId":"c1","messageId":"` + message + `"`
}

func expect(t *testing.T, output string, want ...string) {
	t.Helper()
	if got := printed(output); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v: %s", got, want, output)
	}
}

func asked(world *fake.World) string {
	return strings.Join(world.Received, "\n")
}

func TestListenPrintsAChangeMadeDuringTheBreakOnce(t *testing.T) {
	world, _ := listening(t, map[string]string{syncRoute: synced("ch2", emailAt("m9", after, ""))}, over, over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	output := heard(world, 4, "--json")
	expect(t, output, notice("message.created", "m9"))
	world.Holds(asked(world), `{"cursors":[{"conversationId":"c1","after":"ch1"}]}`)
	if strings.Count(asked(world), syncRoute) != 1 || strings.Contains(output, "secret") {
		t.Fatalf("got %s %s", asked(world), output)
	}
}

func TestListenCatchesUpAfterItWasStopped(t *testing.T) {
	world, given := listening(t, map[string]string{syncRoute: synced("ch2", emailAt("m9", after, ""))}, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	expect(t, heard(world, 4, "--json"))
	given.frames = []string{over}
	expect(t, heard(world, 4, "--json"), notice("message.created", "m9"))
	kept, err := os.ReadFile(filepath.Join(world.Home, ".config", "mesail", "listen.json"))
	if err != nil || strings.Contains(string(kept), "secret") {
		t.Fatalf("got %v %s", err, kept)
	}
}

func TestListenPrintsAChangeOnceWhenTheNewStreamAlsoDeliversIt(t *testing.T) {
	world, _ := listening(t, map[string]string{syncRoute: synced("ch2", emailAt("m9", after, "")), read("m9"): emailAt("m9", after, "")},
		over, event("message.created", "m9")+over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	expect(t, heard(world, 4, "--json"), notice("message.created", "m9"))
}

func TestListenPrintsALaterChangeOfAnEmailItCaughtUp(t *testing.T) {
	missed := emailAt("m9", "2026-12-31T08:00:00Z", `,"editedAt":"`+after+`"`)
	later := emailAt("m9", "2026-12-31T08:00:00Z", `,"editedAt":"2026-12-31T11:00:00Z"`)
	world, _ := listening(t, map[string]string{syncRoute: synced("ch2", missed), read("m9"): later},
		over, event("message.edited", "m9")+over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	expect(t, heard(world, 4, "--json"), notice("message.edited", "m9"), notice("message.edited", "m9"))
}

func TestListenPrintsMissedEmailsInTimeOrderBeforeTheLiveOnes(t *testing.T) {
	missed := `{"conversations":[{"conversationId":"c1","state":"changed","messages":[` + emailAt("m2", after, "") + `],"next":"ch2"},` +
		`{"conversationId":"c2","state":"changed","messages":[{"messageId":"m1","conversationId":"c2","createdAt":"2026-12-31T09:30:00Z","email":{}}],"next":"d2"}]}`
	world, _ := listening(t, map[string]string{syncRoute: missed, read("m3"): emailAt("m3", "2026-12-31T11:00:00Z", "")},
		over, event("message.created", "m3")+over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", ""), conversation("c2", "d1", "")),
		listed(conversation("c1", "ch2", ""), conversation("c2", "d2", "")))
	expect(t, heard(world, 4, "--json"),
		`{"type":"message.created","conversationId":"c2","messageId":"m1"`, notice("message.created", "m2"), notice("message.created", "m3"))
}

func TestListenSaysWhatHappenedToEachMissedEmail(t *testing.T) {
	missed := synced("ch2",
		emailAt("old-edit", "2026-12-31T08:00:00Z", `,"editedAt":"`+after+`"`),
		emailAt("gone", "2026-12-31T08:00:00Z", `,"deletedAt":"`+after+`"`),
		emailAt("reacted", "2026-12-31T08:00:00Z", ""),
		`{"messageId":"talk","conversationId":"c1","createdAt":"`+after+`"}`,
		emailAt("seen", after, ""))
	world, _ := listening(t, map[string]string{syncRoute: missed, read("seen"): emailAt("seen", after, "")},
		event("message.created", "seen")+over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	expect(t, heard(world, 4, "--json"),
		notice("message.created", "seen"), notice("message.edited", "old-edit"), notice("message.deleted", "gone"))
}

func TestListenSaysAReadPositionThatMovedDuringTheBreak(t *testing.T) {
	world, _ := listening(t, map[string]string{read("m5"): emailAt("m5", before, "")}, over, over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "m4")), listed(conversation("c1", "ch1", "m5")))
	expect(t, heard(world, 4, "--json"), notice("read.moved", "m5"))
}

func TestListenReadsAConversationThatBeganDuringTheBreak(t *testing.T) {
	reset := `{"conversations":[{"conversationId":"c1","state":"reset","messages":[],"next":"ch7","more":false}]}`
	world, _ := listening(t, map[string]string{
		syncRoute: reset,
		"GET messaging/conversations/c1/messages?limit=100": `{"items":[` + emailAt("m7", after, "") + `,` + emailAt("m1", before, "") + `]}`,
	}, over, over)
	inTurn(world, conversationsRoute, listed(), listed(conversation("c1", "ch7", "")))
	expect(t, heard(world, 4, "--json"), notice("message.created", "m1"), notice("message.created", "m7"))
}

func TestListenAsksAgainWhileThereIsMoreAndForgetsAConversationThatIsGone(t *testing.T) {
	world, _ := listening(t, nil, over, over, over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", ""), conversation("c2", "d1", "")),
		listed(conversation("c1", "ch3", ""), conversation("c2", "d2", "")), listed(conversation("c1", "ch3", "")))
	inTurn(world, syncRoute,
		`{"conversations":[{"conversationId":"c1","state":"changed","messages":[`+emailAt("m2", after, "")+`],"next":"ch2","more":true},{"conversationId":"c2","state":"gone"}]}`,
		synced("ch3", emailAt("m3", after, "")))
	expect(t, heard(world, 4, "--json"), notice("message.created", "m2"), notice("message.created", "m3"))
}

func TestListenStartsAgainWhenTheKeptIdsCannotBeUsed(t *testing.T) {
	for _, content := range []string{"not json", `{"owner":"someone else","started":true,"cursors":{"c1":"old"}}`} {
		world, _ := listening(t, nil, over)
		world.Write(filepath.Join(world.Home, ".config", "mesail", "listen.json"), content, 0o600)
		inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")))
		expect(t, heard(world, 4, "--json"))
		if strings.Contains(asked(world), syncRoute) {
			t.Fatalf("got %s", asked(world))
		}
	}
}

func TestListenStopsWhenTheCatchUpFails(t *testing.T) {
	world, given := listening(t, nil, over, over)
	world.Pages[conversationsRoute] = func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusServiceUnavailable) }
	heard(world, 8)
	if len(given.signed) != 1 {
		t.Fatalf("got %d streams", len(given.signed))
	}
}

func TestListenKeepsAtMostTwoThousandToldMessages(t *testing.T) {
	world, _ := listening(t, nil, over)
	told := []string{}
	for number := range 2001 {
		told = append(told, fmt.Sprintf(`"m%d":"%s"`, number, time.Unix(int64(number), 0).UTC().Format(time.RFC3339)))
	}
	path := filepath.Join(world.Home, ".config", "mesail", "listen.json")
	world.Write(path, `{"owner":"`+world.Address+` ada","started":true,"told":{`+strings.Join(told, ",")+`}}`, 0o600)
	heard(world, 4, "--json")
	kept := struct {
		Since string            `json:"since"`
		Told  map[string]string `json:"told"`
	}{}
	content, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(content, &kept) != nil || len(kept.Told) != 1000 || kept.Since == "" {
		t.Fatalf("got %v %d %q", err, len(kept.Told), kept.Since)
	}
}
