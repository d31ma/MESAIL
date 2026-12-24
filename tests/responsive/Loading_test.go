//go:build responsive

package responsive

import (
	"fmt"
	"testing"
)

const (
	channelRow     = `[...document.querySelectorAll('.nav-row')].find((item) => item.getClientRects().length && item.textContent.includes('general'))`
	loadingMark    = `.timeline-loading`
	loadProblem    = `.timeline-problem`
	retryButton    = `document.querySelector('.timeline-problem button')`
	skeletonLine   = `Math.max(0, ...[...document.querySelectorAll('.timeline-loading .w-skeleton-text')].map((item) => item.getBoundingClientRect().width))`
	retryOffCentre = `(() => {
		const middle = (item) => { const box = item.getBoundingClientRect(); return box.left + box.width / 2; };
		return Math.abs(middle(document.querySelector('.timeline-problem button')) - middle(document.querySelector('.timeline-problem w-alert .w-alert')));
	})()`
	composerIsSeen = `[...document.querySelectorAll('.composer')].some((item) => item.checkVisibility({visibilityProperty: true}))`
)

func channelProfile(messages *FakeTurns) AppProfile {
	profile := WebProfile()
	conversation := map[string]any{"conversationId": "c1", "kind": "channel", "title": "general", "lastMessageAt": "2026-11-10T14:07:00Z"}
	message := map[string]any{"messageId": "m1", "conversationId": "c1", "author": map[string]any{"kind": "member", "memberId": "member-2", "displayName": "Bo Chen"}, "body": "Hello team", "blocks": []any{map[string]any{"kind": "paragraph", "spans": []any{map[string]any{"text": "Hello team"}}}}, "createdAt": "2026-11-10T14:07:00Z"}
	messages.Answer = fakeConversationPage{Items: []any{message}}
	profile.DataAnswers["GET /api/v1/messaging/conversations"] = fakeConversationPage{Items: []any{conversation}}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c1/messages"] = messages
	profile.DataAnswers["PUT /api/v1/messaging/conversations/c1/read"] = nil
	return profile
}

func openOwnSite(t *testing.T, profile AppProfile, size viewport) *Visit {
	t.Helper()
	requireSuite(t)
	site, err := StartSite(distFolder(profile), profile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(site.Close)
	visit, err := OpenVisit(shared.browser, site, VisitOptions{Width: size.width, Height: size.height, State: SignedInState, Scheme: shared.scheme})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(visit.Close)
	return visit
}

func isShown(t *testing.T, visit *Visit, selector string) bool {
	t.Helper()
	return measure[bool](t, visit, fmt.Sprintf(`[...document.querySelectorAll('%s')].some((item) => item.getBoundingClientRect().height > 0 && item.checkVisibility({visibilityProperty: true}))`, selector))
}

func TestAChannelThatFailsShowsTheErrorAndRetryLoadsIt(t *testing.T) {
	for _, size := range []viewport{{390, 844}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openOwnSite(t, channelProfile(&FakeTurns{Failures: 1}), size)
			press(t, visit, channelRow)
			if !isShown(t, visit, loadProblem) {
				t.Fatal("the channel that failed to load shows no error")
			}
			if measure[bool](t, visit, composerIsSeen) {
				t.Error("a message box is shown for a channel that did not load")
			}
			if off := measure[float64](t, visit, retryOffCentre); off > 1 {
				t.Errorf("Retry is %.0fpx off the centre of the error text", off)
			}
			press(t, visit, retryButton)
			if isShown(t, visit, loadProblem) || !isShown(t, visit, ".message") {
				t.Error("Retry does not show the messages")
			}
			if !measure[bool](t, visit, composerIsSeen) {
				t.Error("there is no message box after Retry")
			}
		})
	}
}

func TestASlowChannelShowsALoadingMark(t *testing.T) {
	for _, size := range []viewport{{390, 844}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dpx", size.width), func(t *testing.T) {
			visit := openOwnSite(t, channelProfile(&FakeTurns{Stalls: true}), size)
			press(t, visit, channelRow)
			if !isShown(t, visit, loadingMark) {
				t.Error("the channel that is loading shows no loading mark")
			}
			if measure[bool](t, visit, composerIsSeen) {
				t.Error("a message box is shown for a channel that is still loading")
			}
			if width := measure[float64](t, visit, skeletonLine); width < readableColumnWidth/2 {
				t.Errorf("the loading lines are %.0fpx wide, want at least %d", width, readableColumnWidth/2)
			}
		})
	}
}
