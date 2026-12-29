//go:build responsive

package responsive

import "testing"

const (
	activityRowOpen = `document.querySelector('.notify-row-open')`
	designRow       = `[...document.querySelectorAll('.nav-row button')].find((item) => item.textContent.includes('design-review'))`
)

func notificationReplyProfile() AppProfile {
	profile := searchReplyProfile()
	notification := map[string]any{"notificationId": "n1", "kind": "reply", "conversationId": "c-design", "messageId": "r1", "createdAt": "2026-11-10T09:30:00Z"}
	profile.DataAnswers["GET /api/v1/notify/notifications"] = fakeConversationPage{Items: []any{notification}}
	return profile
}

func chooseNotification(t *testing.T, visit *Visit) {
	t.Helper()
	press(t, visit, shownActivity+"[0]")
	press(t, visit, activityRowOpen)
	pause(visit)
	if !measure[bool](t, visit, replyHitShown) {
		t.Error("the notification did not open its thread with the reply in it")
	}
}

func TestANotificationOnAReplyOpensItsThreadWhenNoConversationIsOpen(t *testing.T) {
	visit := openOwnSite(t, notificationReplyProfile(), viewport{1280, 800})
	chooseNotification(t, visit)
}

func TestANotificationOnAReplyOpensItsThreadWhenAConversationIsOpen(t *testing.T) {
	visit := openOwnSite(t, notificationReplyProfile(), viewport{1280, 800})
	press(t, visit, designRow)
	chooseNotification(t, visit)
}
