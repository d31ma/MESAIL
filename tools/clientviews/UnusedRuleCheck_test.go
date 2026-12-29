package main

import (
	"path/filepath"
	"testing"
)

func unusedRuleProblems(t *testing.T, app string) []Problem {
	t.Helper()
	problems, err := ClientCheck{}.Apps([]string{app})
	if err != nil {
		t.Fatal(err)
	}
	return problems
}

func TestARuleForAClassThatNoViewUsesIsReported(t *testing.T) {
	app := styledApp(t, styledView)
	writeClientFile(t, app, "components/app/root/view.css", ".known {}\n.left-over:hover {}")
	sheet := filepath.Join(app, "client", "components", "app", "root", "view.css")
	want := Problem{File: sheet, Line: 2, Reason: "class left-over is styled but no view uses it"}
	problems := unusedRuleProblems(t, app)
	if len(problems) != 1 || problems[0] != want {
		t.Fatalf("got %v", problems)
	}
}

func TestAClassNamedInCodeIsUsed(t *testing.T) {
	app := styledApp(t, styledView)
	writeClientFile(t, app, "components/app/root/view.css", ".from-code {}")
	writeClientFile(t, app, "services/kind.go", `const kind = "from-code"`)
	if problems := unusedRuleProblems(t, app); len(problems) != 0 {
		t.Fatalf("got %v", problems)
	}
}

func TestAClassBuiltFromAPrefixIsUsed(t *testing.T) {
	app := styledApp(t, `<div class="known mark-{row.kind}"></div>`)
	writeClientFile(t, app, "components/app/root/view.css", ".mark-new {}")
	if problems := unusedRuleProblems(t, app); len(problems) != 0 {
		t.Fatalf("got %v", problems)
	}
}

func TestADuvayClassNeedsNoViewThatNamesIt(t *testing.T) {
	app := styledApp(t, styledView)
	writeClientFile(t, app, "components/app/root/view.css", ".w-checkbox {}")
	if problems := unusedRuleProblems(t, app); len(problems) != 0 {
		t.Fatalf("got %v", problems)
	}
}

func TestVendoredStyleSheetsAreNotChecked(t *testing.T) {
	app := styledApp(t, styledView)
	writeClientFile(t, app, filepath.Join("shared", "vendor", "duvay", "duvay.css"), ".far-away {}")
	if problems := unusedRuleProblems(t, app); len(problems) != 0 {
		t.Fatalf("got %v", problems)
	}
}
