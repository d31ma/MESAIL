//go:build responsive

package responsive

import (
	"testing"

	"github.com/chromedp/chromedp"
)

const (
	readableColumnWidth = 200
	settingsSelector    = `button[aria-label="Settings"]`
	newMessageButton    = `[...document.querySelectorAll('.new-message button')].find((item) => item.offsetParent)`
	placeholderOverflow = `(() => {
		const input = [...document.querySelectorAll('.composer-row-input')].find((item) => item.offsetParent);
		const style = getComputedStyle(input, '::placeholder');
		const pen = document.createElement('canvas').getContext('2d');
		pen.font = style.fontWeight + ' ' + style.fontSize + ' ' + style.fontFamily;
		return String(Math.ceil(pen.measureText(input.placeholder).width - input.clientWidth));
	})()`
)

func openSignedIn(t *testing.T, size viewport) *Visit {
	t.Helper()
	requireSuite(t)
	return openVisit(t, VisitOptions{Width: size.width, Height: size.height, State: SignedInState})
}

func press(t *testing.T, visit *Visit, element string) {
	t.Helper()
	evaluate[bool](t, visit, "(() => { "+element+".click(); return JSON.stringify(true) })()")
	pause(visit)
}

func measure[T any](t *testing.T, visit *Visit, expression string) T {
	t.Helper()
	return evaluate[T](t, visit, "JSON.stringify("+expression+")")
}

func TestDefaultDomainTextIsReadable(t *testing.T) {
	visit := openSignedIn(t, viewport{768, 1024})
	if err := chromedp.Do(visit.context, chromedp.Click(chromedp.CSS(settingsSelector))); err != nil {
		t.Fatal(err)
	}
	pause(visit)
	width := measure[float64](t, visit, `document.getElementById('default-domain-help').getBoundingClientRect().width`)
	if width < readableColumnWidth {
		t.Errorf("the default domain help is %.0fpx wide, want at least %d", width, readableColumnWidth)
	}
}

func TestRecipientPlaceholderFits(t *testing.T) {
	visit := openSignedIn(t, viewport{390, 844})
	press(t, visit, newMessageButton)
	if over := evaluate[int](t, visit, placeholderOverflow); over > 0 {
		t.Errorf("the recipient placeholder is cut off by %dpx", over)
	}
}
