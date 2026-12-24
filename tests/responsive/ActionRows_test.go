//go:build responsive

package responsive

import (
	"fmt"
	"testing"
)

const (
	pressNamed = `[...document.querySelectorAll('button')].find((item) => item.getClientRects().length && item.textContent.trim() === '%s')`
	actionRow  = `(() => {
		const named = (name) => [...document.querySelectorAll('dialog[open] button, [role="dialog"] button')].find((item) => item.getClientRects().length && item.textContent.trim() === name);
		const first = named('%s').getBoundingClientRect();
		const second = named('%s').getBoundingClientRect();
		return first.right <= second.left && Math.abs((first.top + first.bottom) - (second.top + second.bottom)) < 2;
	})()`
)

func twoStepProfile() AppProfile {
	profile := WebProfile()
	profile.DataAnswers["GET /api/v1/identity/totp"] = map[string]any{"enabled": false}
	profile.DataAnswers["POST /api/v1/identity/totp/setup"] = map[string]any{"secret": "ABCDEFGHIJKLMNOP", "otpauthUri": "otpauth://totp/x", "setupKey": "k", "qrImage": "data:image/gif;base64,R0lGODlhAQABAAAAACw="}
	return profile
}

func pressButton(t *testing.T, visit *Visit, name string) {
	t.Helper()
	press(t, visit, fmt.Sprintf(pressNamed, name))
}

func sitSideBySide(t *testing.T, visit *Visit, left string, right string) {
	t.Helper()
	if !measure[bool](t, visit, fmt.Sprintf(actionRow, left, right)) {
		t.Errorf("%q and %q are not side by side in one row", left, right)
	}
}

func TestEveryTwoStepActionRowIsOneRowOnAPhone(t *testing.T) {
	visit := openOwnSite(t, twoStepProfile(), viewport{390, 844})
	press(t, visit, `document.querySelector('.bottom-nav [value="settings"] button, .bottom-nav button[value="settings"], .bottom-nav [value="settings"]')`)
	pressButton(t, visit, "Turn on")
	sitSideBySide(t, visit, "Cancel", "Continue")
	measure[bool](t, visit, `([...document.querySelectorAll('input[name="current"]')].forEach((item) => { item.value = 'example-only'; }), true)`)
	pressButton(t, visit, "Continue")
	sitSideBySide(t, visit, "Back", "Next")
	pressButton(t, visit, "Next")
	sitSideBySide(t, visit, "Back", "Turn on")
}

func TestThePasswordActionsFitOnANarrowPhone(t *testing.T) {
	for _, size := range []viewport{{360, 800}, {390, 844}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openOwnSite(t, twoStepProfile(), size)
			press(t, visit, `document.querySelector('.bottom-nav [value="settings"] button, .bottom-nav button[value="settings"], .bottom-nav [value="settings"]')`)
			pressButton(t, visit, "Change password")
			sitSideBySide(t, visit, "Cancel", "Change password")
			if over := measure[float64](t, visit, dialogOverflow); over > 0 {
				t.Errorf("the dialog scrolls sideways by %.0fpx", over)
			}
		})
	}
}

const dialogOverflow = `Math.max(0, ...[...document.querySelectorAll('dialog[open] *, [role="dialog"] *')].filter((item) => item.clientWidth > 100).map((item) => item.scrollWidth - item.clientWidth))`

func TestThePasswordDialogFitsTheNarrowestPhone(t *testing.T) {
	visit := openOwnSite(t, twoStepProfile(), viewport{320, 800})
	press(t, visit, `document.querySelector('.bottom-nav [value="settings"] button, .bottom-nav button[value="settings"], .bottom-nav [value="settings"]')`)
	pressButton(t, visit, "Change password")
	if over := measure[float64](t, visit, dialogOverflow); over > 0 {
		t.Errorf("the dialog scrolls sideways by %.0fpx", over)
	}
}
