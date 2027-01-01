package draft

import (
	"strings"

	"mesail.dev/tools/cli/people"
)

type CheckReport struct {
	Recipients []Checked `json:"recipients"`
}

func (report CheckReport) Of(wanted []Recipient, found []people.Recipient) CheckReport {
	return CheckReport{Recipients: report.matched(wanted, report.byAddress(found))}
}

func (report CheckReport) Text() string {
	return strings.Join(report.lines(), "\n")
}

func (CheckReport) byAddress(found []people.Recipient) map[string]people.Recipient {
	known := map[string]people.Recipient{}
	for _, each := range found {
		known[strings.ToLower(each.Address)] = each
	}
	return known
}

func (CheckReport) matched(wanted []Recipient, known map[string]people.Recipient) []Checked {
	matched := []Checked{}
	for _, each := range wanted {
		matched = append(matched, Checked{}.Of(each, known[strings.ToLower(each.Address)]))
	}
	return matched
}

func (report CheckReport) lines() []string {
	lines := []string{}
	for _, each := range report.Recipients {
		lines = append(lines, each.Line())
	}
	return lines
}
