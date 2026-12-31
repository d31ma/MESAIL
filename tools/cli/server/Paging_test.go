package server_test

import (
	"encoding/json"
	"testing"

	"mesail.dev/tools/cli/server"
)

func TestPagingBecomesTheQuery(t *testing.T) {
	cases := map[string]map[string]string{
		"":                      {},
		"limit=1":               {"limit": "1"},
		"cursor=a%26b":          {"cursor": "a&b"},
		"cursor=next&limit=100": {"cursor": "next", "limit": "100"},
	}
	for want, flags := range cases {
		paging, err := server.Paging{}.Read(flags)
		if err != nil || paging.Query().Encode() != want {
			t.Errorf("%v: got %s, %v", flags, paging.Query().Encode(), err)
		}
	}
}

func TestPagingRefusesAWrongLimit(t *testing.T) {
	for _, limit := range []string{"", "0", "101", "-1", "ten"} {
		_, err := server.Paging{}.Read(map[string]string{"limit": limit})
		assertExit(t, err, 2)
	}
}

func TestPagingFlagsTakeValues(t *testing.T) {
	flags := server.Paging{}.Flags()
	if len(flags) != 2 || flags[0].Name != "limit" || flags[1].Name != "cursor" || !flags[0].TakesValue || !flags[1].TakesValue {
		t.Fatalf("got %+v", flags)
	}
}

func TestPageReadsItemsAndNextCursor(t *testing.T) {
	page := server.Page[string]{}
	err := json.Unmarshal([]byte(`{"items":["a"],"nextCursor":"n"}`), &page)
	if err != nil || len(page.Items) != 1 || page.NextCursor != "n" {
		t.Fatalf("got %+v, %v", page, err)
	}
}
