package server

import (
	"net/url"
	"strconv"

	"mesail.dev/tools/cli/command"
)

type Paging struct {
	Cursor string
	Limit  string
}

func (Paging) Flags() []command.Flag {
	return []command.Flag{
		{Name: "limit", Summary: "How many items, 1 to 100", TakesValue: true},
		{Name: "cursor", Summary: "The nextCursor of the page before", TakesValue: true},
	}
}

func (paging Paging) Read(flags map[string]string) (Paging, error) {
	limit, given := flags["limit"]
	return paging.accepted(flags["cursor"], limit, given)
}

func (paging Paging) accepted(cursor string, limit string, given bool) (Paging, error) {
	if given && !paging.allowed(limit) {
		return Paging{}, command.ExitCodes{}.Usage().Failure("limit must be a number from 1 to 100")
	}
	return Paging{Cursor: cursor, Limit: limit}, nil
}

func (Paging) allowed(limit string) bool {
	const smallest, largest = 1, 100
	number, err := strconv.Atoi(limit)
	return err == nil && number >= smallest && number <= largest
}

func (paging Paging) Query() url.Values {
	query := url.Values{}
	paging.add(query, "cursor", paging.Cursor)
	paging.add(query, "limit", paging.Limit)
	return query
}

func (Paging) add(query url.Values, name string, value string) {
	if value != "" {
		query.Set(name, value)
	}
}
