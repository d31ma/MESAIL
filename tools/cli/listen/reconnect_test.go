package listen_test

import (
	"io"
	"net/http"
	"testing"
	"time"

	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/listen"
)

func away(world *fake.World, statuses ...int) *int {
	asked := 0
	world.Pages[ticketRoute] = func(writer http.ResponseWriter, _ *http.Request) {
		status := statuses[min(asked, len(statuses)-1)]
		asked++
		writer.WriteHeader(status)
		_, _ = io.WriteString(writer, ticket)
	}
	return &asked
}

func patient(world *fake.World, limit time.Duration, want int) string {
	world.T.Helper()
	patience := listen.Patience{First: 20 * time.Millisecond, Longest: 80 * time.Millisecond, Limit: limit}
	commands := listen.Commands{Environment: world.Environment(), Spacing: time.Millisecond, Patience: patience}
	return world.Expect(commands.List(), want, "listen", "--json")
}

func TestListenTriesAgainAfterTheConnectionDropsAndCatchesUp(t *testing.T) {
	world, given := listening(t, map[string]string{syncRoute: synced("ch2", emailAt("m9", after, ""))}, ": keep-alive\n\n", over)
	inTurn(world, conversationsRoute, listed(conversation("c1", "ch1", "")), listed(conversation("c1", "ch2", "")))
	expect(t, patient(world, time.Second, 4), notice("message.created", "m9"))
	if len(given.signed) != 3 {
		t.Fatalf("got %d streams", len(given.signed))
	}
}

func TestListenWaitsLongerEachTimeUpToALimitAndThenGivesUp(t *testing.T) {
	world, _ := listening(t, nil)
	asked := away(world, http.StatusServiceUnavailable)
	started := time.Now()
	patient(world, 300*time.Millisecond, 8)
	if elapsed := time.Since(started); *asked != 6 || elapsed < 300*time.Millisecond {
		t.Fatalf("got %d attempts in %v", *asked, elapsed)
	}
}

func TestListenCountsAgainFromTheStartAfterItIsBack(t *testing.T) {
	world, given := listening(t, nil, over, over)
	down, up := http.StatusServiceUnavailable, http.StatusOK
	asked := away(world, down, down, up, down, down, up, down)
	patient(world, 60*time.Millisecond, 8)
	if *asked != 9 || len(given.signed) != 2 {
		t.Fatalf("got %d attempts and %d streams", *asked, len(given.signed))
	}
}

func TestListenStopsAtOnceWhenTheSignInIsRefused(t *testing.T) {
	world, _ := listening(t, nil)
	asked := away(world, http.StatusServiceUnavailable, http.StatusUnauthorized)
	patient(world, time.Second, 3)
	if *asked != 2 {
		t.Fatalf("got %d attempts", *asked)
	}
}

func TestListenIsPatientWithoutAPatience(t *testing.T) {
	want := listen.Patience{First: 10 * time.Second, Longest: time.Minute, Limit: 10 * time.Minute}
	if got := (listen.Commands{}).Steady(); got != want {
		t.Fatalf("got %+v", got)
	}
}
