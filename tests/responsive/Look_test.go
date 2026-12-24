//go:build responsive

package responsive

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

const (
	readableColumnWidth = 200
	twoLinesOfHelp      = 40
	settingsSelector    = `button[aria-label="Settings"]`
	newMessageButton    = `[...document.querySelectorAll('.new-message button')].find((item) => item.offsetParent)`
	shownActivity       = `[...document.querySelectorAll('button')].filter((item) => item.textContent.trim() === 'Activity' && item.offsetParent)`
	shownSearch         = `[...document.querySelectorAll('input[type="search"]')].find((item) => item.getClientRects().length)`
	searchOpener        = `[...document.querySelectorAll('button')].find((item) => item.getClientRects().length && item.textContent.trim().startsWith('Search'))`
	browserClearSpot    = `(() => {
		const input = [...document.querySelectorAll('input[type="search"]')].find((item) => item.getClientRects().length);
		const box = input.getBoundingClientRect();
		return {x: box.right - parseFloat(getComputedStyle(input).paddingRight) - 8, y: box.y + box.height / 2};
	})()`
	twoStepProblem      = `[...document.querySelectorAll('.settings-help')].find((item) => item.textContent.startsWith('Could not check'))`
	pageTitle           = `document.getElementById('conversation-title').textContent.trim()`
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

func TestTwoStepProblemTextIsReadable(t *testing.T) {
	visit := openSignedIn(t, viewport{768, 1024})
	if err := chromedp.Do(visit.context, chromedp.Click(chromedp.CSS(settingsSelector))); err != nil {
		t.Fatal(err)
	}
	pause(visit)
	height := measure[float64](t, visit, twoStepProblem+`.getBoundingClientRect().height`)
	if height > twoLinesOfHelp {
		t.Errorf("the 2-step problem text is %.0fpx high, want at most %d", height, twoLinesOfHelp)
	}
}

func TestRecipientPlaceholderFits(t *testing.T) {
	visit := openSignedIn(t, viewport{390, 844})
	press(t, visit, newMessageButton)
	if over := evaluate[int](t, visit, placeholderOverflow); over > 0 {
		t.Errorf("the recipient placeholder is cut off by %dpx", over)
	}
}

func TestActivityOpensFromTheSidebar(t *testing.T) {
	for _, size := range []viewport{{768, 1024}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openSignedIn(t, size)
			if count := measure[int](t, visit, shownActivity+".length"); count != 1 {
				t.Fatalf("%d controls named Activity are shown, want 1", count)
			}
			press(t, visit, shownActivity+"[0]")
			if title := measure[string](t, visit, pageTitle); title != "Activity" {
				t.Errorf("the page is %q after Activity, want Activity", title)
			}
			press(t, visit, newMessageButton)
			if title := measure[string](t, visit, pageTitle); title == "Activity" {
				t.Error("New message does not leave the Activity page")
			}
		})
	}
}

func TestOneActivityControlOnAPhone(t *testing.T) {
	visit := openSignedIn(t, viewport{390, 844})
	if count := measure[int](t, visit, shownActivity+".length"); count != 1 {
		t.Errorf("%d controls named Activity are shown, want 1", count)
	}
}

func TestSearchHasOneClearControl(t *testing.T) {
	for _, size := range []viewport{{390, 844}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openSignedIn(t, size)
			press(t, visit, searchOpener)
			measure[bool](t, visit, "("+shownSearch+".focus(), true)")
			pressKey(t, visit, "team")
			clickAt(t, visit, measure[point](t, visit, browserClearSpot))
			if value := measure[string](t, visit, shownSearch+".value"); value != "team" {
				t.Errorf("the search text is %q after a press beside it, want %q", value, "team")
			}
		})
	}
}

type point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func clickAt(t *testing.T, visit *Visit, spot point) {
	t.Helper()
	if err := chromedp.Do(visit.context, chromedp.MouseClickXY(spot.X, spot.Y)); err != nil {
		t.Fatal(err)
	}
	pause(visit)
}
