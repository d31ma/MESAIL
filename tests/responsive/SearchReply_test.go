//go:build responsive

package responsive

import (
	"testing"

	"github.com/chromedp/chromedp"
)

const replyHitText = "A reply about the drafts."

const replyHitShown = `(() => { const pane = document.querySelector('.thread-section'); return pane !== null && pane.getBoundingClientRect().height > 0 && pane.innerText.includes('A reply about the drafts.') })()`

func searchReplyProfile() AppProfile {
	profile := phoneProfile()
	reply := phoneMessage("r1", 0, []any{}, false)
	reply["threadRootId"] = "m1"
	reply["blocks"] = []any{map[string]any{"kind": "paragraph", "spans": []any{map[string]any{"text": replyHitText}}}}
	profile.DataAnswers["GET /api/v1/search"] = fakeConversationPage{Items: []any{map[string]any{"messageId": "r1", "conversationId": "c-design", "snippet": replyHitText, "createdAt": "2026-11-10T09:30:00Z"}}}
	profile.DataAnswers["GET /api/v1/messaging/messages/r1"] = reply
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-design/messages?threadRootId=m1"] = fakeConversationPage{Items: []any{reply}}
	return profile
}

func typeAndSearch(t *testing.T, visit *Visit, field string) {
	t.Helper()
	if err := chromedp.Do(visit.context, chromedp.SendKeys(chromedp.CSS(field), "drafts\r")); err != nil {
		t.Fatal(err)
	}
	pause(visit)
}

func wantReplyShown(t *testing.T, visit *Visit) {
	t.Helper()
	pause(visit)
	if !measure[bool](t, visit, replyHitShown) {
		t.Error("the search hit did not open its thread with the reply in it")
	}
}

func TestASearchHitOnAThreadReplyOpensItsThreadOnADesktop(t *testing.T) {
	visit := openOwnSite(t, searchReplyProfile(), viewport{1280, 800})
	press(t, visit, `document.querySelector('.search-trigger')`)
	typeAndSearch(t, visit, `#search-palette input[name="query"]`)
	press(t, visit, `document.querySelector('#search-palette .search-option')`)
	wantReplyShown(t, visit)
}

func TestASearchHitOnAThreadReplyOpensItsThreadOnAPhone(t *testing.T) {
	visit := openOwnSite(t, searchReplyProfile(), viewport{390, 844})
	press(t, visit, `document.querySelector('.bottom-nav [value="search"] button, .bottom-nav button[value="search"], .bottom-nav [value="search"]')`)
	typeAndSearch(t, visit, `.search-container input[name="query"]`)
	press(t, visit, `document.querySelector('.search-result')`)
	wantReplyShown(t, visit)
}
