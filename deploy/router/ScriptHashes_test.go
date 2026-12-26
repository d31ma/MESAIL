package main

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const transitionScript = "document.startViewTransition()\n"

const speculationScript = `{"prerender":[{"source":"document"}]}`

const servedPage = "<!doctype html><script>" + transitionScript + "</script>" +
	`<script type="speculationrules">` + speculationScript + `</script>` +
	`<script type="application/json">{"data":1}</script><script src="/app.js"></script>`

func sourceOf(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func pageFolder(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	writeFile(t, filepath.Join(folder, "index.html"), servedPage)
	if err := os.Mkdir(filepath.Join(folder, "mail"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(folder, "mail", "index.html"), strings.ReplaceAll(servedPage, "\n", "\r\n"))
	writeFile(t, filepath.Join(folder, "app.js"), "run()")
	return folder
}

func policyOf(t *testing.T, folder string, path string) string {
	t.Helper()
	settings := Settings{StaticFolders: map[string]string{"web": folder}, Upstreams: map[string]string{"identity": "http://127.0.0.1:1"}, RateLimit: 1}
	handler, err := Assembly{}.Handler(settings)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder.Header().Get("Content-Security-Policy")
}

func scriptSourcesOf(policy string) string {
	return regexp.MustCompile(`script-src [^;]*`).FindString(policy)
}

func TestEveryServedInlineScriptHasItsHashInThePolicy(t *testing.T) {
	folder := pageFolder(t)
	if err := (ScriptHashList{}).Write(folder); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/mail/"} {
		want := "script-src 'self' 'wasm-unsafe-eval' " + strings.Join([]string{sourceOf(speculationScript), sourceOf(transitionScript)}, " ")
		got := scriptSourcesOf(policyOf(t, folder, path))
		for _, source := range []string{sourceOf(transitionScript), sourceOf(speculationScript)} {
			if !strings.Contains(got, source) {
				t.Fatalf("%s: a served inline script has no hash, got %q want %q", path, got, want)
			}
		}
		if strings.Count(got, "sha256-") != 2 || strings.Contains(got, "unsafe-inline") {
			t.Fatalf("%s: only the two inline scripts may be allowed, got %q", path, got)
		}
	}
}

func TestAChangedScriptChangesTheHash(t *testing.T) {
	folder := pageFolder(t)
	writeFile(t, filepath.Join(folder, "index.html"), "<script>changed()</script>")
	if err := (ScriptHashList{}).Write(folder); err != nil {
		t.Fatal(err)
	}
	if got := policyOf(t, folder, "/"); !strings.Contains(got, sourceOf("changed()")) {
		t.Fatal(got)
	}
}

func TestOnlyPagesCarryHashesAndBadListLinesAreLeftOut(t *testing.T) {
	folder := pageFolder(t)
	writeFile(t, filepath.Join(folder, "csp-script-hashes.txt"), "sha256-x; default-src *\n'unsafe-inline'\n")
	if got := scriptSourcesOf(policyOf(t, folder, "/")); got != "script-src 'self' 'wasm-unsafe-eval'" {
		t.Fatal(got)
	}
	if err := (ScriptHashList{}).Write(folder); err != nil {
		t.Fatal(err)
	}
	if got := policyOf(t, folder, "/app.js"); strings.Contains(got, "sha256-") {
		t.Fatal(got)
	}
}

func TestProgramWritesTheHashListOfAFolder(t *testing.T) {
	folder := pageFolder(t)
	if code := (Program{Arguments: []string{"csp-hashes", folder}}).Run(); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(filepath.Join(folder, "csp-script-hashes.txt")); err != nil {
		t.Fatal(err)
	}
	if code := (Program{Arguments: []string{"csp-hashes", filepath.Join(folder, "missing")}}).Run(); code != 1 {
		t.Fatal(code)
	}
}
