package session

type Granted struct {
	Me                 Member   `json:"me"`
	Domains            []Domain `json:"domains"`
	AccessToken        string   `json:"accessToken"`
	SessionKey         string   `json:"sessionKey"`
	MustChangePassword bool     `json:"mustChangePassword"`
}
