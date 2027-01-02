package listen

type SyncRequest struct {
	Cursors []SyncCursor `json:"cursors"`
}
