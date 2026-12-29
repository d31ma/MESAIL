//go:build responsive

package responsive

import (
	"fmt"
	"time"
)

const (
	pictureTimeZone = "UTC"
	fixedDateScript = `(() => { const fixed = %d; globalThis.Date = new Proxy(Date, {construct: (real, parts, target) => Reflect.construct(real, parts.length ? parts : [fixed], target), get: (real, name) => name === 'now' ? () => fixed : Reflect.get(real, name)}) })()`
)

type PictureClock struct {
	Instant time.Time
}

func NewPictureClock() PictureClock {
	return PictureClock{Instant: time.Date(2026, time.November, 10, 9, 30, 0, 0, time.UTC)}
}

func (clock PictureClock) Before(minutes int) string {
	return clock.Instant.Add(-time.Duration(minutes) * time.Minute).Format(time.RFC3339)
}

func (clock PictureClock) DateScript() string {
	return fmt.Sprintf(fixedDateScript, clock.Instant.UnixMilli())
}
