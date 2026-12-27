//go:build responsive

package responsive

import (
	"testing"

	"github.com/chromedp/chromedp"
)

const chooseOneFile = `(() => { HTMLInputElement.prototype.click = function () { if (this.type !== 'file') { return HTMLElement.prototype.click.call(this) } const files = new DataTransfer(); files.items.add(new File(['notes'], 'meeting-notes-of-the-design-team.pdf', {type: 'application/pdf'})); this.files = files.files; this.dispatchEvent(new Event('change', {bubbles: true})) }; return true })()`

const threadSendRow = `(() => { const send = document.querySelector('.reply-send').getBoundingClientRect(); const attach = [...document.querySelectorAll('.thread-section form button')].find((item) => item.textContent.includes('Attach file')).getBoundingClientRect(); return Math.abs((send.top + send.height / 2) - (attach.top + attach.height / 2)) })()`

const failedChipRow = `(() => { const chip = [...document.querySelectorAll('.composer-attach[data-state="failed"]')].find((item) => item.getBoundingClientRect().height > 0); if (!chip) { return -1 } const middle = (selector) => { const box = chip.querySelector(selector).getBoundingClientRect(); return box.top + box.height / 2 }; const name = middle('.composer-attach-name'); return Math.max(Math.abs(middle('.composer-attach-action') - name), Math.abs(middle('.composer-attach-remove') - name)) })()`

const hiddenDeliveryTakesTaps = `(() => { const summary = document.querySelector('.delivery:not([data-latest]) .delivery-summary'); summary.scrollIntoView({block: 'center'}); const box = summary.getBoundingClientRect(); return summary.contains(document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2)) })()`

func phoneMessage(id string, replies int, attachments []any, delivered bool) map[string]any {
	deliveries := []any{}
	if delivered {
		deliveries = []any{map[string]any{"recipient": "ben@example.com", "channel": "chat", "status": "read"}}
	}
	return map[string]any{
		"messageId": id, "conversationId": "c-design", "body": "Two drafts are ready.", "bodyFormat": "plain",
		"author":      map[string]any{"kind": "member", "memberId": "member-example.com", "address": "ana@example.com", "displayName": "Ana Lima"},
		"attachments": attachments, "replyCount": replies, "createdAt": "2026-11-10T09:12:00Z", "deliveries": deliveries,
	}
}

func phoneProfile() AppProfile {
	profile := WebProfile()
	messages := []any{phoneMessage("m2", 0, []any{}, true), phoneMessage("m1", 2, []any{}, true)}
	profile.DataAnswers["GET /api/v1/channels"] = []any{map[string]any{"channelId": "ch1", "name": "design-review", "visibility": "public", "conversationId": "c-design"}}
	profile.DataAnswers["GET /api/v1/messaging/conversations"] = fakeConversationPage{Items: []any{map[string]any{"conversationId": "c-design", "kind": "channel", "title": "design-review", "lastMessageAt": "2026-11-10T09:12:00Z"}}}
	profile.DataAnswers["GET /api/v1/messaging/conversations/c-design/messages"] = fakeConversationPage{Items: messages}
	profile.DataAnswers["GET /api/v1/messaging/messages/m1"] = phoneMessage("m1", 2, []any{}, true)
	profile.DataAnswers["PUT /api/v1/messaging/conversations/c-design/read"] = nil
	profile.DataAnswers["POST /api/v1/attachments"] = map[string]any{"attachmentId": "a1", "uploadUrl": "/api/upload-that-fails", "expiresAt": "2026-11-11T00:00:00Z"}
	return profile
}

func openPhoneConversation(t *testing.T) *Visit {
	t.Helper()
	visit := openOwnSite(t, phoneProfile(), viewport{390, 844})
	press(t, visit, `[...document.querySelectorAll('.nav-row button')].find((item) => item.textContent.includes('design-review'))`)
	return visit
}

func TestAHiddenDeliveryDetailsControlTakesNoTap(t *testing.T) {
	visit := openPhoneConversation(t)
	if measure[bool](t, visit, hiddenDeliveryTakesTaps) {
		t.Error("the hidden \"Delivery details\" control still takes a tap")
	}
}

func TestTheThreadSendButtonStaysBesideAttachFileOnAPhone(t *testing.T) {
	visit := openPhoneConversation(t)
	press(t, visit, `[...document.querySelectorAll('.thread-link button')][0]`)
	if apart := measure[float64](t, visit, threadSendRow); apart > 4 {
		t.Errorf("Send is %.0fpx below Attach file", apart)
	}
}

func TestAFailedUploadChipKeepsRetryAndRemoveOnItsFirstLine(t *testing.T) {
	visit := openPhoneConversation(t)
	press(t, visit, `[...document.querySelectorAll('.thread-link button')][0]`)
	measure[bool](t, visit, chooseOneFile)
	if err := chromedp.Do(visit.context, chromedp.Click(chromedp.Search(`//section[contains(@class, "thread-section")]//form//button[contains(., "Attach file")]`))); err != nil {
		t.Fatal(err)
	}
	pause(visit)
	if apart := measure[float64](t, visit, failedChipRow); apart < 0 || apart > 4 {
		t.Errorf("Retry and remove are %.0fpx from the file name line (-1: no failed chip)", apart)
	}
}
