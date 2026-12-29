//go:build responsive

package responsive

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	pressSettleTime    = 1500 * time.Millisecond
	touchBelowWidth    = 768
	timelineToNewest   = "(() => { let node = document.getElementById('timeline'); while (node) { node.scrollTop = 0; node = node.parentElement } return true })()"
	timelineToOldest   = "(() => { let node = document.getElementById('timeline'); while (node) { node.scrollTop = -node.scrollHeight; node = node.parentElement } return true })()"
	firstMessageShows  = "(() => { const first = document.querySelector('#timeline article'); if (first?.dataset.focus !== 'message-m1') return false; const message = first.getBoundingClientRect(), view = first.closest('.conversation-view').getBoundingClientRect(); return message.top >= view.top && message.bottom <= view.bottom })()"
	replyCountButton   = "[...document.querySelectorAll('#timeline button')].find((item) => /\\d+ repl/.test(item.textContent + (item.closest('w-btn')?.getAttribute('text') ?? '')))"
	conversationButton = "[...document.querySelectorAll('button')].find((item) => item.closest('.nav-row') && item.textContent.includes(%q))"
)

type PictureAlbum struct {
	Folder string
	Clock  PictureClock
	Site   *Site
}

func (album PictureAlbum) Take(t *testing.T, size viewport) {
	t.Helper()
	if album.Site.Profile.Name == webAppName {
		album.takeWeb(t, size)
		return
	}
	album.takeAdmin(t, size)
}

func (album PictureAlbum) takeWeb(t *testing.T, size viewport) {
	t.Helper()
	visit := album.visit(t, size, nil)
	album.shoot(t, visit, "main")
	album.takeConversation(t, visit)
	album.takeEmail(t, size)
}

func (album PictureAlbum) takeConversation(t *testing.T, visit *Visit) {
	t.Helper()
	album.press(t, visit, fmt.Sprintf(conversationButton, "design-review"))
	album.shoot(t, visit, "conversation")
	measure[bool](t, visit, timelineToOldest)
	album.requireFirstMessage(t, visit)
	album.shoot(t, visit, "conversation-top")
	measure[bool](t, visit, timelineToNewest)
	album.press(t, visit, replyCountButton)
	album.shoot(t, visit, "thread")
}

func (album PictureAlbum) requireFirstMessage(t *testing.T, visit *Visit) {
	t.Helper()
	_ = chromedp.Do(visit.context, chromedp.Sleep(settleTime))
	if !measure[bool](t, visit, firstMessageShows) {
		t.Fatal("conversation-top: the first message is not on the screen")
	}
}

func (album PictureAlbum) takeEmail(t *testing.T, size viewport) {
	t.Helper()
	visit := album.visit(t, size, nil)
	album.press(t, visit, fmt.Sprintf(conversationButton, "Quarterly invoice"))
	album.shoot(t, visit, "email")
}

func (album PictureAlbum) takeAdmin(t *testing.T, size viewport) {
	t.Helper()
	album.shoot(t, album.visit(t, size, nil), "admin-main")
	for _, view := range album.Site.Profile.Views {
		album.shoot(t, album.visit(t, size, &view), "admin-"+strings.ToLower(view.MenuLabel))
	}
}

func (album PictureAlbum) visit(t *testing.T, size viewport, view *AppView) *Visit {
	t.Helper()
	still := []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}}
	options := VisitOptions{Width: size.width, Height: size.height, Coarse: size.width < touchBelowWidth, State: SignedInState, Scheme: shared.scheme, View: view, Clock: &album.Clock, MediaFeatures: still}
	visit, err := OpenVisit(shared.browser, album.Site, options)
	if err != nil {
		t.Fatalf("%s: %v", label(options), err)
	}
	t.Cleanup(visit.Close)
	return visit
}

func (album PictureAlbum) press(t *testing.T, visit *Visit, element string) {
	t.Helper()
	found := measure[bool](t, visit, "(() => { const target = "+element+"; if (!target) return false; target.click(); return true })()")
	if !found {
		t.Fatalf("nothing to press for %s", element)
	}
	_ = chromedp.Do(visit.context, chromedp.Sleep(pressSettleTime))
}

func (album PictureAlbum) shoot(t *testing.T, visit *Visit, screen string) {
	t.Helper()
	_ = chromedp.Do(visit.context, chromedp.Sleep(settleTime))
	image, err := chromedp.Call(visit.context, page.CaptureScreenshot, page.CaptureScreenshotParams{})
	if err != nil {
		t.Fatalf("screenshot %s: %v", screen, err)
	}
	name := fmt.Sprintf("web-%s-%s-%d.png", screen, shared.scheme.Value, visit.Options.Width)
	if err := os.WriteFile(filepath.Join(album.Folder, name), image.Data, 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
}
