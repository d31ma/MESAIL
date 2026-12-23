package main

import "regexp"

type SlotComponent struct {
	Tag    string
	Styled map[string]bool
}

func (component SlotComponent) Regions(source string) []StyleRegion {
	regions := []StyleRegion{}
	for _, match := range component.element().FindAllStringIndex(source, -1) {
		regions = append(regions, StyleRegion{Start: match[0], End: match[1], Styled: component.Styled})
	}
	return regions
}

func (component SlotComponent) element() *regexp.Regexp {
	tag := regexp.QuoteMeta(component.Tag)
	return regexp.MustCompile(`(?s)<` + tag + `[\s>].*?</` + tag + `>`)
}
