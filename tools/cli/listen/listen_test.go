package listen_test

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/listen"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

const (
	ticketRoute = "POST realtime/tickets"
	streamRoute = "GET realtime/stream?ticket=ticket-secret-7"
	ticket      = `{"ticket":"ticket-secret-7","expiresAt":"2026-12-31T10:00:30Z"}`
	mail        = `{"conversationId":"c1","body":"Body secret","email":{"subject":"Subject secret","from":"eve@other.test"}}`
	chat        = `{"conversationId":"c1","body":"Chat secret"}`
	over        = "event: close\ndata: {\"code\":4401}\n\n"
)

type streams struct {
	world  *fake.World
	frames []string
	signed []string
}

func (given *streams) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	given.signed = append(given.signed, request.Header.Get("Authorization"))
	if len(given.frames) == 0 {
		writer.WriteHeader(http.StatusForbidden)
		return
	}
	_, _ = io.WriteString(writer, given.frames[0])
	given.frames = given.frames[1:]
}

func listening(t *testing.T, replies map[string]string, frames ...string) (*fake.World, *streams) {
	t.Helper()
	all := map[string]string{ticketRoute: ticket, conversationsRoute: `{"items":[]}`}
	for route, reply := range replies {
		all[route] = reply
	}
	world := fake.SignedIn(t, all)
	given := &streams{world: world, frames: frames}
	world.Pages = map[string]http.HandlerFunc{streamRoute: given.ServeHTTP}
	return world, given
}

func run(world *fake.World, environment session.Environment, want int, values ...string) string {
	world.T.Helper()
	never := listen.Patience{First: time.Millisecond, Longest: time.Millisecond, Limit: time.Nanosecond}
	commands := listen.Commands{Environment: environment, Spacing: time.Millisecond, Patience: never}
	return world.Expect(commands.List(), want, append([]string{"listen"}, values...)...)
}

func heard(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return run(world, world.Environment(), want, values...)
}

func event(kind string, message string) string {
	return `data: {"type":"` + kind + `","conversationId":"c1","messageId":"` + message + `","memberId":"mem_secret","state":"state-secret"}` + "\n\n"
}

func lines(output string) []string {
	return regexp.MustCompile(`(?m)^\{"type":.*$`).FindAllString(output, -1)
}

func read(message string) string {
	return "GET messaging/messages/" + message
}

func TestListenPrintsOneLineOfIdsAndTimeForEachEmailChangeAcrossTwoReconnects(t *testing.T) {
	world, given := listening(t, map[string]string{read("m1"): mail, read("m2"): mail, read("m3"): mail, read("m4"): mail},
		": keep-alive\n\n"+event("message.created", "m1")+event("message.edited", "m2")+over,
		event("message.deleted", "m3")+"data: {\"type\":\"auth.expired\",\"state\":\"4401\"}\n\n"+over,
		event("read.moved", "m4"))
	output := heard(world, 8, "--json")
	got := lines(output)
	if len(got) != 4 {
		t.Fatalf("got %d lines: %s", len(got), output)
	}
	shape := regexp.MustCompile(`^\{"type":"[a-z.]+","conversationId":"c1","messageId":"m[1-4]","time":"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ"\}$`)
	for _, line := range got {
		if !shape.MatchString(line) {
			t.Fatalf("got %q", line)
		}
	}
	world.Holds(output, `"message.created"`, `"message.edited"`, `"message.deleted"`, `"read.moved"`, "the live stream ended")
	for _, secret := range []string{"ticket-secret-7", "Body secret", "Subject secret", "eve@other.test", "mem_secret", "state-secret"} {
		if strings.Contains(output, secret) {
			t.Fatalf("got %q in %s", secret, output)
		}
	}
	if len(given.signed) != 3 || strings.Join(given.signed, "") != "" {
		t.Fatalf("the stream takes the ticket only, got %q", given.signed)
	}
}

func TestListenPrintsTextLines(t *testing.T) {
	world, _ := listening(t, map[string]string{read("m1"): mail}, event("message.created", "m1"))
	output := heard(world, 8)
	if !regexp.MustCompile(`(?m)^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ  message\.created  c1  m1$`).MatchString(output) {
		t.Fatalf("got %q", output)
	}
	world.Clean(output)
}

func TestListenSaysNothingOfChat(t *testing.T) {
	world, _ := listening(t, map[string]string{read("m1"): chat}, event("message.created", "m1")+over)
	if got := lines(heard(world, 4, "--json")); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestListenDoesNotReadOtherEvents(t *testing.T) {
	world, _ := listening(t, nil, event("typing", "m1")+event("presence.changed", "m1")+event("reaction.changed", "m1")+
		event("hello", "m1")+event("notification", "m1")+event("message.created", "")+over)
	output := heard(world, 4, "--json")
	if len(lines(output)) != 0 || strings.Contains(strings.Join(world.Received, " "), "messaging/messages") {
		t.Fatalf("got %s %v", output, world.Received)
	}
}

func TestListenLeavesOutAMessageThatIsGone(t *testing.T) {
	world, _ := listening(t, map[string]string{read("m2"): mail}, event("message.created", "m1")+event("message.created", "m2")+over)
	got := lines(heard(world, 4, "--json"))
	if len(got) != 1 || !strings.Contains(got[0], `"m2"`) {
		t.Fatalf("got %v", got)
	}
}

func TestListenStopsWhenAMessageCannotBeRead(t *testing.T) {
	world, given := listening(t, nil, event("message.created", "m1")+over)
	world.Pages[read("m1")] = func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusServiceUnavailable) }
	heard(world, 8)
	if len(given.signed) != 1 {
		t.Fatalf("got %d streams", len(given.signed))
	}
}

func TestListenStopsWhenTheStreamIsRefused(t *testing.T) {
	world, _ := listening(t, nil)
	heard(world, 4)
}

func TestListenStopsWhenAnotherCloseCodeArrives(t *testing.T) {
	world, given := listening(t, nil, "event: close\ndata: {\"code\":1011}\n\n", over)
	world.Holds(heard(world, 8), "the live stream ended")
	if len(given.signed) != 1 {
		t.Fatalf("got %d streams", len(given.signed))
	}
}

func TestListenStopsWhenTheTicketIsRefused(t *testing.T) {
	world := fake.SignedIn(t, nil)
	heard(world, 5)
}

func TestListenNeedsASession(t *testing.T) {
	world := fake.SignedOut(t, nil)
	heard(world, 3)
}

func TestListenKeepsTheStreamOpenLongerThanAnOrdinaryRequest(t *testing.T) {
	world, _ := listening(t, map[string]string{read("m1"): mail})
	world.Pages[streamRoute] = func(writer http.ResponseWriter, _ *http.Request) {
		_ = http.NewResponseController(writer).Flush()
		time.Sleep(1200 * time.Millisecond)
		_, _ = io.WriteString(writer, event("message.created", "m1"))
	}
	environment := world.Environment()
	environment.Connector = server.Connector{Timeout: time.Second}
	if got := lines(run(world, environment, 8, "--json")); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestListenWaitsBetweenStreams(t *testing.T) {
	world, _ := listening(t, nil, over, over, over)
	commands := listen.Commands{Environment: world.Environment(), Spacing: 300 * time.Millisecond}
	started := time.Now()
	world.Expect(commands.List(), 4, "listen")
	if elapsed := time.Since(started); elapsed < 600*time.Millisecond {
		t.Fatalf("got %v", elapsed)
	}
}

func TestListenIsCalmWithoutASpacing(t *testing.T) {
	if calm := (listen.Commands{}).Calm(); calm != 10*time.Second {
		t.Fatalf("got %v", calm)
	}
}
