package listen

type SyncResponse struct {
	Conversations []Synced `json:"conversations"`
}
