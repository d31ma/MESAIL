package main

import (
	"os"

	"mesail.dev/tools/cli/application"
)

func main() {
	os.Exit(application.Application{
		Commands: application.Catalog{}.Commands(),
		Output:   os.Stdout,
		Errors:   os.Stderr,
	}.Run(os.Args[1:]))
}
