package search

import (
	"net/url"

	"mesail.dev/tools/cli/command"
)

type Filters struct{}

func (filters Filters) Flags() []command.Flag {
	return []command.Flag{
		{Name: "from", Summary: "Only from this date or time on", TakesValue: true},
		{Name: "to", Summary: "Only up to this date or time", TakesValue: true},
		{Name: "author", Summary: "Only from this address or member id", TakesValue: true},
		{Name: "attachment", Summary: "Only messages with an attachment"},
		{Name: "email", Summary: "Only email"},
	}
}

func (filters Filters) Query(request command.Request) url.Values {
	query := url.Values{}
	filters.addWords(query, request.Arguments[0])
	filters.addFlags(query, request.Flags)
	return query
}

func (Filters) addWords(query url.Values, words string) {
	if words != "" {
		query.Set("q", words)
	}
}

func (filters Filters) addFlags(query url.Values, flags map[string]string) {
	for flag, parameter := range filters.parameters() {
		filters.add(query, parameter, flags[flag])
	}
}

func (Filters) add(query url.Values, parameter string, value string) {
	if value != "" {
		query.Set(parameter, value)
	}
}

func (Filters) parameters() map[string]string {
	return map[string]string{"from": "from", "to": "to", "author": "author", "attachment": "hasAttachment", "email": "isEmail"}
}
