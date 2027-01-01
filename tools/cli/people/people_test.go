package people_test

import (
	"testing"

	"mesail.dev/tools/cli/internal/fake"
	"mesail.dev/tools/cli/people"
)

const (
	member    = `{"memberId":"mem_1","displayName":"Eve\u001b]0;x\u0007","primaryAddress":"eve@example.test"}`
	recipient = `{"address":"eve@example.test","displayName":"Eve\u001b[2J","kind":"member","memberId":"mem_1","defaultDelivery":"chat","allowedDeliveries":["chat","email"]}`
)

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(people.Commands{Environment: world.Environment()}.List(), want, values...)
}

func TestFindSendsTheQueryAndThePage(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET directory/members?limit=2&query=ev+e": `{"items":[` + member + `],"nextCursor":"c2"}`})
	output := expect(world, 0, "people", "find", "ev e", "--limit", "2")
	world.Holds(output, "mem_1", "eve@example.test", "Eve]0;x", "next: --cursor c2")
	world.Clean(output)
}

func TestResolveAsksAboutOneAddress(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"POST directory/recipients/resolve": `{"recipients":[` + recipient + `]}`})
	output := expect(world, 0, "people", "resolve", "eve@example.test")
	world.Holds(output, "eve@example.test", "member", "mem_1", "chat, email", "Eve[2J")
	world.Clean(output)
	if want := `POST directory/recipients/resolve {"addresses":["eve@example.test"]}`; world.Received[0] != want {
		t.Fatalf("got %v", world.Received)
	}
}

func TestNoRecipientsGiveAnEmptyList(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"POST directory/recipients/resolve": `{"recipients":null}`})
	world.Holds(expect(world, 0, "people", "resolve", "a@example.test", "--json"), `"recipients":[]`)
}

func TestRefusalsAndBadInputKeepTheirExitCodes(t *testing.T) {
	world := fake.SignedIn(t, nil)
	expect(world, 5, "people", "find", "a")
	expect(world, 5, "people", "resolve", "a@example.test")
	expect(world, 2, "people", "find", "a", "--limit", "0")
	signedOut := fake.SignedOut(t, nil)
	expect(signedOut, 3, "people", "find", "a")
	expect(signedOut, 3, "people", "resolve", "a@example.test")
}

func TestPeopleTextIsMarkedUntrusted(t *testing.T) {
	for _, each := range (people.Commands{}).List() {
		if !each.Output[0].Untrusted {
			t.Fatalf("%s must be untrusted", each.Name)
		}
	}
}
