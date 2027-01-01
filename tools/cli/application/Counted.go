package application

import "flag"

type Counted struct {
	flag.Value
	Times int
}

func (counted *Counted) Set(value string) error {
	counted.Times++
	return counted.Value.Set(value)
}

func (counted *Counted) IsBoolFlag() bool {
	switched, known := counted.Value.(interface{ IsBoolFlag() bool })
	return known && switched.IsBoolFlag()
}
