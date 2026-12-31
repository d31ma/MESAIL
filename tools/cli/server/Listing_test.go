package server_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

func listing(t *testing.T, replies map[string]string) server.Listing[string] {
	t.Helper()
	listening := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		given, known := replies[request.URL.RawQuery]
		if !known {
			writer.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(writer, given)
	}))
	t.Cleanup(listening.Close)
	address, err := server.Address{}.Read(listening.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := server.Connector{}.Patient().Connect(address, "")
	return server.Listing[string]{Client: client, Call: server.Call{Method: http.MethodGet, Segments: []string{"names"}}}
}

func selected(t *testing.T, flags map[string]string) server.Selection {
	t.Helper()
	selection, err := server.Selection{}.Read(command.Request{Flags: flags})
	if err != nil {
		t.Fatal(err)
	}
	return selection
}

func TestListingReadsOnePageOrEveryPage(t *testing.T) {
	replies := map[string]string{
		"limit=2":            `{"items":["a","b"],"nextCursor":"n"}`,
		"limit=100":          `{"items":["a"],"nextCursor":"n"}`,
		"cursor=n&limit=100": `{"items":["c"],"nextCursor":""}`,
	}
	cases := []struct {
		flags map[string]string
		items []string
		next  string
	}{
		{map[string]string{"limit": "2"}, []string{"a", "b"}, "n"},
		{map[string]string{"all": "true"}, []string{"a", "c"}, ""},
	}
	for _, each := range cases {
		page, err := listing(t, replies).Read(selected(t, each.flags))
		if err != nil || !slices.Equal(page.Items, each.items) || page.NextCursor != each.next {
			t.Errorf("%v: got %v, %v", each.flags, page, err)
		}
	}
}

func TestListingWithoutItemsGivesAnEmptyList(t *testing.T) {
	page, err := listing(t, map[string]string{"": `{}`}).Read(selected(t, nil))
	if err != nil || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("got %#v, %v", page.Items, err)
	}
}

func TestListingReportsAPageThatFails(t *testing.T) {
	for _, replies := range []map[string]string{nil, {"limit=100": `{"items":["a"],"nextCursor":"n"}`}} {
		if _, err := listing(t, replies).Read(selected(t, map[string]string{"all": "true"})); err == nil {
			t.Errorf("%v: no error", replies)
		}
	}
}

func TestSelectionNamesItsFlagsAndRefusesAWrongLimit(t *testing.T) {
	names := []string{}
	for _, each := range (server.Selection{}).Flags() {
		names = append(names, each.Name)
	}
	if !slices.Equal(names, []string{"limit", "cursor", "all"}) {
		t.Fatalf("got %v", names)
	}
	if _, err := (server.Selection{}).Read(command.Request{Flags: map[string]string{"limit": "0"}}); err == nil {
		t.Fatal("no error")
	}
}
