package files

import (
	"net/http"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

type Fetcher struct {
	Address server.Address
}

func (fetcher Fetcher) Open(link Link) (*http.Response, error) {
	if err := fetcher.allowed(link.URL); err != nil {
		return nil, err
	}
	response, err := fetcher.fetched(link.URL)
	if err != nil {
		return nil, err
	}
	return fetcher.judged(response)
}

func (fetcher Fetcher) allowed(link string) error {
	if !fetcher.Address.Serves(link) {
		return command.ExitCodes{}.Unexpected().Failure("the download link points to another address, it was not fetched")
	}
	return nil
}

func (fetcher Fetcher) fetched(link string) (*http.Response, error) {
	const patience = 5 * time.Minute
	client := server.Connector{Timeout: patience}.Connect(fetcher.Address, "")
	response, err := client.HTTP.Get(link)
	if err != nil {
		return nil, command.ExitCodes{}.Unavailable().Failure("the file cannot be downloaded")
	}
	return response, nil
}

func (Fetcher) judged(response *http.Response) (*http.Response, error) {
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		return nil, server.Refusal{}.Read(response)
	}
	return response, nil
}
