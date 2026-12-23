package main

type ViewStyles struct {
	Own     map[string]bool
	Wrapped []StyleRegion
}

func (styles ViewStyles) At(offset int) map[string]bool {
	for _, region := range styles.Wrapped {
		if region.Holds(offset) {
			return region.Styled
		}
	}
	return styles.Own
}
