package health

import (
	"net/http"
	"slices"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

type Probe struct {
	Client server.Client
}

func (probe Probe) Services() ([]Service, error) {
	services := probe.each()
	return services, probe.reached(services)
}

func (probe Probe) each() []Service {
	services := []Service{}
	for _, name := range probe.names() {
		services = append(services, probe.one(name))
	}
	return services
}

func (probe Probe) one(name string) Service {
	answered := Service{}
	err := probe.Client.Send(server.Call{Method: http.MethodGet, Segments: []string{name, "health"}}, &answered)
	return probe.judged(name, answered.Status, err)
}

func (probe Probe) judged(name string, status string, err error) Service {
	if err != nil {
		return Service{Service: name, Status: probe.silent()}
	}
	return Service{Service: name, Status: status}
}

func (probe Probe) reached(services []Service) error {
	if slices.ContainsFunc(services, probe.answering) {
		return nil
	}
	return command.ExitCodes{}.Unavailable().Failure("no service of the server is available")
}

func (probe Probe) answering(service Service) bool {
	return service.Status != probe.silent()
}

func (Probe) silent() string {
	return "unavailable"
}

func (Probe) names() []string {
	return []string{"identity", "directory", "channels", "messaging", "attachments", "realtime", "notify", "search", "mail-in", "mail-out", "devicebox"}
}
