package channels_test

import (
	"strings"
	"testing"

	"mesail.dev/tools/cli/channels"
	"mesail.dev/tools/cli/internal/fake"
)

const channel = `{"channelId":"ch_1","name":"ops\u001b[2J","topic":"run\u202e\nbooks","visibility":"private","emailAddress":"ops@example.test","archived":true,"conversationId":"cnv_1"}`

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(channels.Commands{Environment: world.Environment()}.List(), want, values...)
}

func TestListShowsEveryChannel(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET channels": `[` + channel + `]`})
	output := expect(world, 0, "channel", "list")
	world.Holds(output, "ch_1", "cnv_1", "private", "archived", "ops[2J", "ops@example.test", "runbooks")
	world.Clean(output)
	world.Holds(expect(world, 0, "channel", "list", "--json"), `"conversationId":"cnv_1"`)
}

func TestNoChannelsGiveAnEmptyList(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET channels": `[]`})
	world.Holds(expect(world, 0, "channel", "list", "--json"), `"items":[]`)
}

func TestAnAnswerOfNullGivesAnEmptyList(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET channels": `null`})
	world.Holds(expect(world, 0, "channel", "list", "--json"), `"items":[]`)
}

func TestAnOpenChannelIsNotCalledArchived(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET channels": `[{"channelId":"ch_2","visibility":"public"}]`})
	output := expect(world, 0, "channel", "list")
	world.Holds(output, "ch_2", "public")
	if strings.Contains(output, "archived") {
		t.Fatalf("got %q", output)
	}
}

func TestRefusalsKeepTheirExitCodes(t *testing.T) {
	expect(fake.SignedIn(t, nil), 5, "channel", "list")
	expect(fake.SignedOut(t, nil), 3, "channel", "list")
}

func TestChannelTextIsMarkedUntrusted(t *testing.T) {
	if !(channels.Commands{}).List()[0].Output[0].Untrusted {
		t.Fatal("items must be untrusted")
	}
}
