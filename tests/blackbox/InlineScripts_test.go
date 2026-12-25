//go:build blackbox

package blackbox

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func servedPage(t *testing.T, address string) (string, string) {
	t.Helper()
	response, err := (&http.Client{Timeout: 30 * time.Second}).Get(address)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %v", address, response.StatusCode, err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n"), response.Header.Get("Content-Security-Policy")
}

func inlineScripts(page string) []string {
	scripts := []string{}
	for _, element := range regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`).FindAllStringSubmatch(page, -1) {
		if !regexp.MustCompile(`(?i)\ssrc\s*=|application/(ld\+)?json`).MatchString(element[1]) {
			scripts = append(scripts, element[2])
		}
	}
	return scripts
}

func TestEveryInlineScriptOfAServedPageIsInThePolicy(t *testing.T) {
	base := NewStack(t).baseUrl
	if os.Getenv("MESAIL_SKIP_STATIC") == "1" {
		t.Skip("MESAIL_SKIP_STATIC=1: no page is served")
	}
	for _, path := range []string{"/", "/admin/"} {
		page, policy := servedPage(t, base+path)
		for _, script := range inlineScripts(page) {
			sum := sha256.Sum256([]byte(script))
			if source := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"; !strings.Contains(policy, source) {
				t.Errorf("%s: the served inline script %.60q has no %s in %q", path, script, source, policy)
			}
		}
	}
}
