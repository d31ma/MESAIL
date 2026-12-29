//go:build responsive

package responsive

import (
	"slices"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	replyLookupDelay = 3 * time.Second
	replyLookupCall  = "GET /api/v1/messaging/messages/r1 -> 200"
	generalRow       = `[...document.querySelectorAll('.nav-row button')].find((item) => item.textContent.includes('general'))`
	threadPaneShown  = `[...document.querySelectorAll('.thread-section')].some((item) => item.getBoundingClientRect().height > 0)`
)

func switchedReplyProfile() AppProfile {
	profile := searchReplyProfile()
	reply := profile.DataAnswers["GET /api/v1/messaging/messages/r1"]
	profile.DataAnswers["GET /api/v1/messaging/messages/r1"] = &FakeTurns{Delay: replyLookupDelay, Answer: reply}
	profile.DataAnswers["GET /api/v1/channels"] = []any{
		map[string]any{"channelId": "ch1", "name": "design-review", "visibility": "public", "conversationId": "c-design"},
		map[string]any{"channelId": "ch2", "name": "general", "visibility": "public", "conversationId": "c-general"},
	}
	profile.DataAnswers["GET /api/v1/messaging/conversations"] = fakeConversationPage{Items: []any{
		map[string]any{"conversationId": "c-design", "kind": "channel", "title": "design-review", "lastMessageAt": "2026-11-10T09:12:00Z"},
		map[string]any{"conversationId": "c-general", "kind": "channel", "title": "general", "lastMessageAt": "2026-11-10T09:00:00Z"},
	}}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-general/messages"] = fakeConversationPage{Items: []any{}}
	profile.DataAnswers["PUT /api/v1/messaging/conversations/c-general/read"] = nil
	return profile
}

func TestAReplyLookupThatEndsAfterASwitchOpensNoThread(t *testing.T) {
	profile := switchedReplyProfile()
	site, err := StartSite(distFolder(profile), profile)
	requireSuite(t)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(site.Close)
	visit, err := OpenVisit(shared.browser, site, VisitOptions{Width: 1280, Height: 800, State: SignedInState, Scheme: shared.scheme})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(visit.Close)
	press(t, visit, `document.querySelector('.search-trigger')`)
	typeAndSearch(t, visit, `#search-palette input[name="query"]`)
	press(t, visit, `document.querySelector('#search-palette .search-option')`)
	press(t, visit, generalRow)
	if slices.Contains(site.ApiCalls(), replyLookupCall) {
		t.Fatal("the lookup ended before the switch, so this run proves nothing")
	}
	_ = chromedp.Do(visit.context, chromedp.Sleep(replyLookupDelay))
	if !slices.Contains(site.ApiCalls(), replyLookupCall) {
		t.Fatalf("the reply was never looked up; calls: %v", site.ApiCalls())
	}
	if measure[bool](t, visit, threadPaneShown) {
		t.Errorf("a thread opened after the switch; calls: %v", site.ApiCalls())
	}
}
