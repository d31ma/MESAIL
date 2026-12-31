package mail

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type MessageText struct {
	Message Message
}

func (text MessageText) String() string {
	return strings.Join(append(append(text.headers(), text.attachments()...), text.body()...), "\n")
}

func (text MessageText) headers() []string {
	email, plain := text.Message.Email, command.Plain{}
	return []string{
		plain.Text("message " + text.Message.MessageID + "  " + text.Message.CreatedAt),
		plain.Text("From: " + email.From + " (" + text.Message.Author.DisplayName + ")"),
		plain.Text("To: " + strings.Join(email.To, ", ")),
		plain.Text("Cc: " + strings.Join(email.Cc, ", ")),
		plain.Text("Subject: " + email.Subject),
		plain.Text(fmt.Sprintf("Checks: SPF %s, DKIM %s, DMARC %s", email.AuthResults.SPF, email.AuthResults.DKIM, email.AuthResults.DMARC)) + text.warning(),
	}
}

func (text MessageText) warning() string {
	if text.Message.Email.Suspicious {
		return ", marked suspicious"
	}
	return ""
}

func (text MessageText) attachments() []string {
	lines := []string{}
	for _, each := range text.Message.Attachments {
		lines = append(lines, command.Plain{}.Text(fmt.Sprintf("Attachment: %s %s (%d bytes)", each.AttachmentID, each.FileName, each.Size)))
	}
	return lines
}

func (text MessageText) body() []string {
	lines := command.Plain{}.Lines(text.Message.Body)
	for position, line := range lines {
		lines[position] = "| " + line
	}
	return append(lines, text.cut()...)
}

func (text MessageText) cut() []string {
	if text.Message.Truncated {
		return []string{"(the text is cut short by the server)"}
	}
	return nil
}
