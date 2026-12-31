package mail

type Author struct {
	Kind        string `json:"kind"`
	Address     string `json:"address"`
	DisplayName string `json:"displayName"`
}
