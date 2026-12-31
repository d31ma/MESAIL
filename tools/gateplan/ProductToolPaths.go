package main

type ProductToolPaths struct{}

func (ProductToolPaths) Prefixes() []string {
	return []string{"tools/cli/"}
}
