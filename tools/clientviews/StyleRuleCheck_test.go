package main

import (
	"path/filepath"
	"testing"
)

const styledView = `<div class="known d-flex" :class="row.kind"></div>`

const unstyledView = `<div class="known
  made-up-class"></div>`

const styleRules = `/* .made-up-class {} */ .known, .d-flex:hover { content: ".made-up-class"; }`

const namedInCode = `const names = "known d-flex made-up-class lent own far near"`

func styledApp(t *testing.T, view string) string {
	t.Helper()
	app := cleanApp(t, t.TempDir())
	writeClientFile(t, app, "shared/styles/app.css", styleRules)
	writeClientFile(t, app, "services/names.go", namedInCode)
	writeClientFile(t, app, "components/app/root/view.html", view)
	return app
}

func TestClassesWithAStyleRuleHaveNoProblems(t *testing.T) {
	problems, err := ClientCheck{}.Apps([]string{styledApp(t, styledView)})
	if err != nil || len(problems) != 0 {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func TestAClassWithoutAStyleRuleIsReported(t *testing.T) {
	app := styledApp(t, unstyledView)
	problems, err := ClientCheck{}.Apps([]string{app})
	view := filepath.Join(app, "client", "components", "app", "root", "view.html")
	want := Problem{File: view, Line: 1, Reason: "class made-up-class has no style rule"}
	if err != nil || len(problems) != 1 || problems[0] != want {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func TestARuleInAnotherComponentDoesNotStyleAClass(t *testing.T) {
	app := styledApp(t, `<div class="far"></div>`)
	writeClientFile(t, app, "components/app/other/view.css", ".far {}")
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil || len(problems) != 1 || problems[0].Reason != "class far has no style rule" {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func TestARuleInTheViewsOwnStyleSheetStylesAClass(t *testing.T) {
	app := styledApp(t, `<div class="near"></div>`)
	writeClientFile(t, app, "components/app/root/view.css", ".near {}")
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil || len(problems) != 0 {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func wrappedApp(t *testing.T, view string) string {
	t.Helper()
	app := styledApp(t, view)
	writeClientFile(t, app, "components/message/text/view.html", "<slot />")
	writeClientFile(t, app, "components/message/text/view.css", ".lent {}")
	writeClientFile(t, app, "components/app/root/view.css", ".own {}")
	return app
}

func TestAWrappersStyleSheetStylesAClassInsideIt(t *testing.T) {
	app := wrappedApp(t, "<message-text>\n<p class=\"lent known\"></p>\n</message-text>\n<p class=\"own\"></p>")
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil || len(problems) != 0 {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func TestAViewsOwnRuleDoesNotReachInsideAWrapper(t *testing.T) {
	app := wrappedApp(t, "<message-text>\n<p class=\"own\"></p>\n</message-text>")
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil || len(problems) != 1 || problems[0].Reason != "class own has no style rule" {
		t.Fatalf("got %v, %v", problems, err)
	}
}

func TestAWrappersRuleDoesNotReachOutsideIt(t *testing.T) {
	app := wrappedApp(t, "<message-text></message-text>\n<p class=\"lent\"></p>")
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil || len(problems) != 1 || problems[0].Reason != "class lent has no style rule" {
		t.Fatalf("got %v, %v", problems, err)
	}
}
