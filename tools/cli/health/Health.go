package health

import (
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Health struct {
	Environment session.Environment
}

func (health Health) Command() command.Command {
	return command.Command{
		Name:      "health",
		Summary:   "Show which services of the server work, no sign-in needed",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "server", Type: command.Types{}.Text(), Summary: "Address of the server"},
			{Name: "services", Type: command.Types{}.List(), Summary: "Each service with ok, degraded or unavailable"},
		},
		Run: health.answer,
	}
}

func (health Health) answer(request command.Request) (command.Answer, error) {
	flag := request.Flags[command.GlobalFlags{}.Server().Name]
	address, err := session.Target{Environment: health.Environment}.Reachable(flag)
	if err != nil {
		return command.Answer{}, err
	}
	services, err := Probe{Client: health.client(address)}.Services()
	return command.Answer{Data: Report{Server: address.Text(), Services: services}}, err
}

func (health Health) client(address server.Address) server.Client {
	const patience = 5 * time.Second
	return server.Connector{Timeout: patience}.Connect(address, "")
}
