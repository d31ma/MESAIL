package draft

import "mesail.dev/tools/cli/command"

type Options struct{}

func (options Options) All() []command.Flag {
	return []command.Flag{options.Out(), options.To(), options.Cc(), options.Bcc(), options.Subject(), options.From(), options.BodyFile()}
}

func (Options) Out() command.Flag {
	return command.Flag{Name: "out", Summary: "The new draft file, it must not exist", TakesValue: true}
}

func (Options) To() command.Flag {
	return command.Flag{Name: "to", Summary: "Addresses with commas between them, give the flag once", TakesValue: true}
}

func (Options) Cc() command.Flag {
	return command.Flag{Name: "cc", Summary: "Copy addresses with commas between them, give the flag once", TakesValue: true}
}

func (Options) Bcc() command.Flag {
	return command.Flag{Name: "bcc", Summary: "Hidden copy addresses with commas between them, give the flag once", TakesValue: true}
}

func (Options) Subject() command.Flag {
	return command.Flag{Name: "subject", Summary: "The subject of the email, one line", TakesValue: true}
}

func (Options) From() command.Flag {
	return command.Flag{Name: "from", Summary: "The sender address of the email", TakesValue: true}
}

func (Options) BodyFile() command.Flag {
	return command.Flag{Name: "body-file", Summary: "The file with the text of the message", TakesValue: true}
}
