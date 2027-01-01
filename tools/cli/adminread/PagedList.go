package adminread

import (
	"net/url"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type PagedList[Item command.Data] struct {
	Environment session.Environment
	Segment     string
}

func (list PagedList[Item]) flags() []command.Flag {
	return append([]command.Flag{list.query()}, server.Selection{}.Flags()...)
}

func (list PagedList[Item]) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	client, err := session.Access{Environment: list.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	call := Route{}.To(list.Segment)
	call.Query = list.filter(request.Flags[list.query().Name])
	page, err := server.Listing[Item]{Client: client, Call: call}.Read(selection)
	return command.Answer{Data: Report[Item]{Items: page.Items, next: page.NextCursor}, NextCursor: page.NextCursor}, err
}

func (list PagedList[Item]) filter(text string) url.Values {
	if text == "" {
		return nil
	}
	return url.Values{list.query().Name: {text}}
}

func (PagedList[Item]) query() command.Flag {
	return command.Flag{Name: "query", Summary: "Only names that match this text", TakesValue: true}
}
