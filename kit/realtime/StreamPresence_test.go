package realtime

import "testing"

func (fixture gatewayFixture) listen(connectionId string, token string) {
	ticket, err := fixture.gateway.Sessions.Tickets.Issue(testGrants()[token])
	if err != nil {
		panic(err)
	}
	_, err = fixture.gateway.Message(GatewayMessage{ConnectionId: connectionId, Body: `{"type":"ticket","ticket":"` + ticket.Ticket + `"}`})
	if err != nil {
		panic(err)
	}
}

func (fixture gatewayFixture) closed(connectionId string) {
	err := fixture.gateway.Disconnect(GatewayDisconnect{ConnectionId: connectionId, DomainId: "example.com"})
	if err != nil {
		panic(err)
	}
}

func (fixture gatewayFixture) settledState(t *testing.T) string {
	t.Helper()
	_, err := fixture.gateway.Presence.Settle("example.com", "2026-11-10T12:02:00Z", 25)
	record, _, failed := fixture.gateway.Presence.Book.Find("example.com", "ana")
	if err != nil || failed != nil {
		t.Fatalf("got %v, %v", err, failed)
	}
	return record.State
}

func TestAStreamDoesNotMakeAnOfflineMemberActive(t *testing.T) {
	fixture := newGatewayFixture()
	fixture.listen("s1", "ana-token")
	_, found, err := fixture.gateway.Presence.Book.Find("example.com", "ana")
	connection, missing := fixture.gateway.Connections.Find("example.com", "s1")
	if err != nil || found || missing != nil || connection.Kind != "stream" {
		t.Fatalf("got %v %v %+v %v", found, err, connection, missing)
	}
}

func TestAStreamDoesNotKeepAMemberOnlineAfterTheirSocketCloses(t *testing.T) {
	fixture := newGatewayFixture()
	fixture.authenticate("c1", "ana-token")
	fixture.listen("s1", "ana-token")
	fixture.closed("c1")
	if state := fixture.settledState(t); state != "offline" {
		t.Fatalf("got %s", state)
	}
}

func TestANewStreamDoesNotCancelAMembersDisconnect(t *testing.T) {
	fixture := newGatewayFixture()
	fixture.authenticate("c1", "ana-token")
	fixture.closed("c1")
	fixture.listen("s1", "ana-token")
	if state := fixture.settledState(t); state != "offline" {
		t.Fatalf("got %s", state)
	}
}
