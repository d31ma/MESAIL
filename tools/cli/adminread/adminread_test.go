package adminread_test

import (
	"net/http"
	"strings"
	"testing"

	"mesail.dev/tools/cli/adminread"
	"mesail.dev/tools/cli/internal/fake"
)

const (
	domain = `{"domainId":"example.test","name":"Example\u001b[2J.test","state":"active","dkimSelector":"s1","dns":{"mx":"ok","spf":"missing","dkim":"wrong","dmarc":"unchecked"}}`
	person = `{"personId":"per_1","username":"ana","displayName":"Ana\u202e\nLee","domainIds":["example.test","other.test"],"state":"disabled"}`
	member = `{"memberId":"per_2","username":"bo","displayName":"Bo\u001b[2J","primaryAddress":"bo@example.test","admin":true,"accountManaged":true}`
	plain  = `{"memberId":"per_3","displayName":"Cy","primaryAddress":"cy@example.test"}`
)

func expect(world *fake.World, want int, values ...string) string {
	world.T.Helper()
	return world.Expect(adminread.Commands{Environment: world.Environment()}.List(), want, values...)
}

func forbidden(writer http.ResponseWriter, _ *http.Request) {
	writer.WriteHeader(http.StatusForbidden)
}

func refusing(t *testing.T, routes ...string) *fake.World {
	world := fake.SignedIn(t, nil)
	world.Pages = map[string]http.HandlerFunc{}
	for _, route := range routes {
		world.Pages[route] = forbidden
	}
	return world
}

func TestAnOperatorSeesDomainsAndPeople(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET directory/domains":              `[` + domain + `]`,
		"GET directory/domains/example.test": domain,
		"GET directory/people":               `{"items":[` + person + `],"nextCursor":""}`,
	})
	domains := expect(world, 0, "admin", "domain", "list")
	world.Holds(domains, "example.test", "active", "Example[2J.test", "s1", "mx=ok", "spf=missing", "dkim=wrong", "dmarc=unchecked")
	world.Clean(domains)
	world.Holds(expect(world, 0, "admin", "domain", "show", "example.test"), "example.test", "dmarc=unchecked")
	people := expect(world, 0, "admin", "person", "list")
	world.Holds(people, "per_1", "ana", "disabled", "AnaLee", "example.test,other.test")
	world.Clean(people)
	world.Holds(expect(world, 0, "admin", "domain", "list", "--json"), `"domainId":"example.test"`, `"dkimSelector":"s1"`, `"dmarc":"unchecked"`)
	world.Holds(expect(world, 0, "admin", "domain", "show", "example.test", "--json"), `"data":{"domainId":"example.test"`)
}

func TestADomainAdminSeesMembersWithAdminFields(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET directory/members":       `{"items":[` + member + `],"nextCursor":""}`,
		"GET directory/members/per_2": member,
	})
	listed := expect(world, 0, "admin", "member", "list")
	world.Holds(listed, "per_2", "bo@example.test", "Bo[2J", "(admin)", "(account managed)", "bo")
	world.Clean(listed)
	world.Holds(expect(world, 0, "admin", "member", "show", "per_2"), "per_2", "bo@example.test")
	world.Holds(expect(world, 0, "admin", "member", "list", "--json"), `"username":"bo"`, `"admin":true`, `"accountManaged":true`)
}

func TestAMemberSeesMembersWithoutAdminFields(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{"GET directory/members": `{"items":[` + plain + `],"nextCursor":""}`})
	world.Pages = map[string]http.HandlerFunc{"GET directory/people": forbidden, "GET directory/domains": forbidden}
	output := expect(world, 0, "admin", "member", "list")
	world.Holds(output, "per_3", "cy@example.test")
	if strings.Contains(output, "(admin)") || strings.Contains(output, "managed") {
		t.Fatalf("got %q", output)
	}
	expect(world, 4, "admin", "person", "list")
	expect(world, 4, "admin", "domain", "list")
}

func TestRefusalsKeepTheirExitCodes(t *testing.T) {
	expect(refusing(t, "GET directory/domains/example.test"), 4, "admin", "domain", "show", "example.test")
	expect(fake.SignedIn(t, nil), 5, "admin", "member", "show", "per_9")
	expect(fake.SignedOut(t, nil), 3, "admin", "domain", "list")
	expect(fake.SignedOut(t, nil), 3, "admin", "person", "list")
	expect(fake.SignedOut(t, nil), 3, "admin", "member", "show", "per_1")
}

func TestPagesAndQueryReachTheServer(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET directory/people?cursor=20&limit=1&query=an": `{"items":[` + person + `],"nextCursor":"21"}`,
		"GET directory/members?limit=100":                 `{"items":[` + plain + `],"nextCursor":"100"}`,
		"GET directory/members?cursor=100&limit=100":      `{"items":[` + member + `],"nextCursor":""}`,
	})
	world.Holds(expect(world, 0, "admin", "person", "list", "--query", "an", "--limit", "1", "--cursor", "20"), "next: --cursor 21")
	world.Holds(expect(world, 0, "admin", "member", "list", "--all"), "per_3", "per_2")
	world.Holds(expect(world, 0, "admin", "person", "list", "--query", "an", "--limit", "1", "--cursor", "20", "--json"), `"nextCursor":"21"`)
}

func TestWrongInputIsRefusedBeforeAnyCall(t *testing.T) {
	world := fake.SignedIn(t, nil)
	expect(world, 2, "admin", "person", "list", "--limit", "101")
	expect(world, 2, "admin", "member", "list", "--limit", "0")
	expect(world, 2, "admin", "member", "show", "..")
	expect(world, 2, "admin", "domain", "show", "")
	expect(world, 2, "admin", "domain", "show")
	if len(world.Received) != 0 {
		t.Fatalf("got %q", world.Received)
	}
}

func TestEmptyListsArePrintedAsLists(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{
		"GET directory/domains": `null`,
		"GET directory/people":  `{"items":[{"personId":"per_4","state":"deleted","domainIds":null}],"nextCursor":""}`,
		"GET directory/members": `{"items":null,"nextCursor":""}`,
	})
	world.Holds(expect(world, 0, "admin", "domain", "list", "--json"), `"items":[]`)
	world.Holds(expect(world, 0, "admin", "person", "list", "--json"), `"domainIds":[]`)
	world.Holds(expect(world, 0, "admin", "member", "list", "--json"), `"items":[]`)
}

func TestEveryCommandOnlyReadsAndMarksServerTextUntrusted(t *testing.T) {
	world := fake.SignedIn(t, map[string]string{})
	for _, each := range (adminread.Commands{Environment: world.Environment()}).List() {
		if each.Risk != "read" {
			t.Fatalf("%s must only read", each.Name)
		}
		for _, field := range each.Output {
			if !field.Untrusted {
				t.Fatalf("%s %s must be untrusted", each.Name, field.Name)
			}
		}
	}
}

func TestOnlyGetRequestsAreSent(t *testing.T) {
	world := fake.SignedIn(t, nil)
	for _, values := range [][]string{{"domain", "list"}, {"domain", "show", "a"}, {"person", "list"}, {"member", "list"}, {"member", "show", "a"}} {
		expect(world, 5, append([]string{"admin"}, values...)...)
	}
	for _, each := range world.Received {
		if !strings.HasPrefix(each, "GET directory/") {
			t.Fatalf("got %q", each)
		}
	}
	if len(world.Received) != 5 {
		t.Fatalf("got %q", world.Received)
	}
}
