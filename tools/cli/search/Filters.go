package search

import (
	"maps"
	"net/url"

	"mesail.dev/tools/cli/command"
)

type Filters struct{}

func (filters Filters) Flags() []command.Flag {
	return filters.declared()
}

func (filters Filters) Query(request command.Request) url.Values {
	query := filters.asked(request.Flags)
	query.Set("q", request.Arguments[0])
	maps.DeleteFunc(query, filters.empty)
	return query
}

func (Filters) all() []Filter {
	return []Filter{
		{Parameter: "from", Flag: command.Flag{Name: "from", Summary: "Only from this date or time on", TakesValue: true}},
		{Parameter: "to", Flag: command.Flag{Name: "to", Summary: "Only up to this date or time", TakesValue: true}},
		{Parameter: "author", Flag: command.Flag{Name: "author", Summary: "Only from this address or member id", TakesValue: true}},
		{Parameter: "hasAttachment", Flag: command.Flag{Name: "attachment", Summary: "Only messages with an attachment"}},
		{Parameter: "isEmail", Flag: command.Flag{Name: "email", Summary: "Only email"}},
	}
}

func (filters Filters) declared() []command.Flag {
	flags := []command.Flag{}
	for _, each := range filters.all() {
		flags = append(flags, each.Flag)
	}
	return flags
}

func (filters Filters) asked(flags map[string]string) url.Values {
	query := url.Values{}
	for _, each := range filters.all() {
		query.Set(each.Parameter, flags[each.Flag.Name])
	}
	return query
}

func (Filters) empty(_ string, values []string) bool {
	return values[0] == ""
}
