package adminread

import "fmt"

type DnsState struct {
	Mx    string `json:"mx"`
	Spf   string `json:"spf"`
	Dkim  string `json:"dkim"`
	Dmarc string `json:"dmarc"`
}

func (state DnsState) Text() string {
	return fmt.Sprintf("mx=%s spf=%s dkim=%s dmarc=%s", state.Mx, state.Spf, state.Dkim, state.Dmarc)
}
