package server

type Page[Item any] struct {
	Items      []Item `json:"items"`
	NextCursor string `json:"nextCursor"`
}
