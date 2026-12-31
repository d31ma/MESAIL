package server

import (
	"maps"
	"net/url"
)

type Listing[Item any] struct {
	Client Client
	Call   Call
}

func (listing Listing[Item]) Read(selection Selection) (Page[Item], error) {
	return listing.chosen(selection)
}

func (listing Listing[Item]) chosen(selection Selection) (Page[Item], error) {
	const mostPages = 10
	if selection.All {
		return listing.every(selection.Paging.Cursor, mostPages)
	}
	return listing.one(selection.Paging)
}

func (listing Listing[Item]) one(paging Paging) (Page[Item], error) {
	call := listing.Call
	call.Query = listing.query(paging)
	page := Page[Item]{}
	err := listing.Client.Send(call, &page)
	page.Items = append([]Item{}, page.Items...)
	return page, err
}

func (listing Listing[Item]) query(paging Paging) url.Values {
	query := paging.Query()
	maps.Copy(query, listing.Call.Query)
	return query
}

func (listing Listing[Item]) every(cursor string, pages int) (Page[Item], error) {
	const largestPage = "100"
	first, err := listing.one(Paging{Cursor: cursor, Limit: largestPage})
	if err != nil {
		return Page[Item]{}, err
	}
	return listing.followed(first, pages-1)
}

func (listing Listing[Item]) followed(first Page[Item], pages int) (Page[Item], error) {
	if first.NextCursor == "" || pages == 0 {
		return first, nil
	}
	rest, err := listing.every(first.NextCursor, pages)
	return Page[Item]{Items: append(first.Items, rest.Items...), NextCursor: rest.NextCursor}, err
}
