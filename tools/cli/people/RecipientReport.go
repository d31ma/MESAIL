package people

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type RecipientReport struct {
	Recipients []Recipient `json:"recipients"`
}

func (report RecipientReport) Text() string {
	return strings.Join(report.lines(), "\n")
}

func (report RecipientReport) lines() []string {
	lines := []string{}
	for _, each := range report.Recipients {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (RecipientReport) line(recipient Recipient) string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s%s  %s  delivery: %s", recipient.Address, recipient.Kind,
		recipient.MemberID, recipient.ChannelID, recipient.DisplayName, strings.Join(recipient.AllowedDeliveries, ", ")))
}
