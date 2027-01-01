package files

import "testing"

func TestEveryNewPartNameIsKnownAsOne(t *testing.T) {
	for range 100 {
		if name := (PartName{}).New(); !(PartName{}).Matches(name) {
			t.Fatalf("%q is not known as a part name", name)
		}
	}
}
