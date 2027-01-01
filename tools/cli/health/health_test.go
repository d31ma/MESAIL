package health_test

import (
	"path/filepath"
	"testing"

	"mesail.dev/tools/cli/health"
	"mesail.dev/tools/cli/internal/fake"
)

var services = []string{"identity", "directory", "channels", "messaging", "attachments", "realtime", "notify", "search", "mail-in", "mail-out", "devicebox"}

func answering() map[string]string {
	replies := map[string]string{}
	for _, name := range services {
		replies["GET "+name+"/health"] = `{"service":"` + name + `","status":"ok"}`
	}
	return replies
}

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(health.Commands{Environment: world.Environment()}.List(), want, values...)
}

func TestHealthAsksEveryServiceWithoutSignIn(t *testing.T) {
	world := fake.SignedOut(t, answering())
	output := expect(world, 0, "health", "--server", world.Address)
	world.Holds(output, world.Address, "identity  ok", "devicebox  ok")
	if len(world.Received) != len(services) {
		t.Fatalf("got %v", world.Received)
	}
}

func TestAServiceThatIsNotAvailableIsNamed(t *testing.T) {
	replies := answering()
	delete(replies, "GET search/health")
	replies["GET notify/health"] = `{"service":"notify","status":"degraded\u001b[2J"}`
	world := fake.SignedOut(t, replies)
	output := expect(world, 0, "health", "--server", world.Address)
	world.Holds(output, "search  unavailable", "notify  degraded[2J")
	world.Clean(output)
}

func TestNoAnswerAtAllIsUnavailable(t *testing.T) {
	world := fake.SignedOut(t, nil)
	expect(world, 8, "health", "--server", world.Address)
}

func TestTheAddressComesFromTheSettingsFile(t *testing.T) {
	world := fake.SignedOut(t, answering())
	world.Write(filepath.Join(world.Home, ".config", "mesail", "config.json"), `{"server":"`+world.Address+`"}`, 0o600)
	world.Holds(expect(world, 0, "health", "--json"), `{"service":"identity","status":"ok"}`)
}

func TestTheAddressComesFromTheKeptSession(t *testing.T) {
	expect(fake.SignedIn(t, answering()), 0, "health")
}

func TestNoAddressIsAUsageError(t *testing.T) {
	expect(fake.SignedOut(t, nil), 2, "health")
}

func TestABadSettingsFileIsAUsageError(t *testing.T) {
	world := fake.SignedOut(t, nil)
	world.Write(filepath.Join(world.Home, ".config", "mesail", "config.json"), `{`, 0o600)
	expect(world, 2, "health")
}
