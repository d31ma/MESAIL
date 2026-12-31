package session

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Report struct {
	Server             string `json:"server"`
	Username           string `json:"username"`
	DisplayName        string `json:"displayName"`
	DomainID           string `json:"domainId"`
	SessionKind        string `json:"sessionKind"`
	MustChangePassword bool   `json:"mustChangePassword"`
	domains            []Domain
}

func (report Report) Of(record Record, granted Granted) Report {
	return Report{
		Server:             record.Server,
		Username:           record.Username,
		DisplayName:        granted.Me.DisplayName,
		DomainID:           granted.Me.DomainID,
		SessionKind:        report.kind(record.Kept),
		MustChangePassword: granted.MustChangePassword,
		domains:            granted.Domains,
	}
}

func (report Report) Domains() DomainReport {
	return DomainReport{}.Of(report.domains, report.DomainID)
}

func (report Report) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s (%s) at %s, domain %s, %s session",
		report.Username, report.DisplayName, report.Server, report.DomainID, report.SessionKind)) + report.warning()
}

func (Report) Fields() []command.Field {
	text := command.Types{}.Text()
	return []command.Field{
		{Name: "server", Type: text, Summary: "Address of the server"},
		{Name: "username", Type: text, Summary: "Name of the signed-in person", Untrusted: true},
		{Name: "displayName", Type: text, Summary: "Shown name of the person", Untrusted: true},
		{Name: "domainId", Type: text, Summary: "Active domain", Untrusted: true},
		{Name: "sessionKind", Type: text, Summary: "short or kept"},
		{Name: "mustChangePassword", Type: command.Types{}.Truth(), Summary: "The password must be changed in the web app"},
	}
}

func (Report) kind(kept bool) string {
	if kept {
		return "kept"
	}
	return "short"
}

func (report Report) warning() string {
	if report.MustChangePassword {
		return "\nChange your password in the web app."
	}
	return ""
}
