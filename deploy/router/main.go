package main

import "os"

func main() {
	os.Exit(Program{Arguments: os.Args[1:]}.Run())
}
