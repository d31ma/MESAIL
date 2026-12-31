package session

import (
	"strings"

	"mesail.dev/tools/cli/command"
)

type DomainReport struct {
	Domains []DomainLine `json:"domains"`
}

func (report DomainReport) Of(domains []Domain, active string) DomainReport {
	return DomainReport{Domains: report.marked(domains, active)}
}

func (report DomainReport) Text() string {
	return strings.Join(report.lines(), "\n")
}

func (DomainReport) marked(domains []Domain, active string) []DomainLine {
	lines := []DomainLine{}
	for _, each := range domains {
		lines = append(lines, DomainLine{Domain: each, Active: each.DomainID == active})
	}
	return lines
}

func (report DomainReport) lines() []string {
	lines := []string{}
	for _, each := range report.Domains {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (DomainReport) line(domain DomainLine) string {
	name := command.Plain{}.Text(domain.DomainID)
	if domain.Active {
		return "* " + name
	}
	return "  " + name
}
