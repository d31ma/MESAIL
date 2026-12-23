package main

type StyleRegion struct {
	Start  int
	End    int
	Styled map[string]bool
}

func (region StyleRegion) Holds(offset int) bool {
	return offset >= region.Start && offset < region.End
}
