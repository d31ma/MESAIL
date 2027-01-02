package listen

import "time"

type Patience struct {
	First   time.Duration
	Longest time.Duration
	Limit   time.Duration
}
