//go:build responsive

package responsive

import (
	"fmt"
	"testing"
)

const (
	cutTabs = `(() => {
		const tabs = [...document.querySelectorAll('.notify-tabs .w-tab')].filter((item) => item.getClientRects().length);
		const strip = document.querySelector('.notify-tabs .w-tabs').getBoundingClientRect();
		const cut = tabs.filter((item) => { const box = item.getBoundingClientRect(); return box.left < strip.left - 1 || box.right > strip.right + 1 || item.scrollWidth > item.clientWidth + 1; });
		return {count: tabs.length, cut: cut.map((item) => item.textContent.trim())};
	})()`
)

const markAllBelowFirstRow = `(() => {
	const middle = (item) => { const box = item.getBoundingClientRect(); return box.top + box.height / 2; };
	const seen = (selector) => [...document.querySelectorAll(selector)].find((item) => item.getClientRects().length);
	return Math.abs(middle(seen('.notify-read-narrow')) - middle(seen('.notify-tabs .w-tab')));
})()`

type tabReport struct {
	Count int      `json:"count"`
	Cut   []string `json:"cut"`
}

func TestEveryActivityTabIsWhole(t *testing.T) {
	for _, size := range []viewport{{320, 800}, {390, 844}, {768, 1024}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openOwnSite(t, activityProfile(), size)
			press(t, visit, shownActivity+"[0]")
			report := measure[tabReport](t, visit, cutTabs)
			if report.Count == 0 || len(report.Cut) > 0 {
				t.Errorf("of %d Activity tabs these are cut or out of view: %v", report.Count, report.Cut)
			}
			if off := measure[float64](t, visit, markAllBelowFirstRow); off > 4 {
				t.Errorf("Mark all as read is %.0fpx off the first row of tabs", off)
			}
		})
	}
}

func activityProfile() AppProfile {
	profile := WebProfile()
	items := []any{}
	for _, kind := range []string{"mention", "reply", "directMessage", "email"} {
		items = append(items, map[string]any{"notificationId": kind, "kind": kind, "conversationId": "c1", "messageId": "m1", "createdAt": "2026-11-10T14:07:00Z"})
	}
	profile.DataAnswers["GET /api/v1/notify/notifications"] = fakeConversationPage{Items: items}
	return profile
}
