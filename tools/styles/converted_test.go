package main

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestOnlyComponentsThatUseTailwindAreBuilt(t *testing.T) {
	root := t.TempDir()
	marked := filepath.Join(root, "marked")
	writeFile(t, filepath.Join(marked, templateName), `<div class="ga-2"></div>`)
	writeFile(t, filepath.Join(marked, styleName), regionStart+"\n"+regionEnd+"\n")
	named := filepath.Join(root, "named")
	writeFile(t, filepath.Join(named, templateName), `<div class="flex"></div>`)
	converted := filepath.Join(root, "converted")
	writeFile(t, filepath.Join(converted, templateName), `<div class="d-flex flex-wrap"></div>`)

	kept, err := stillTailwind(filepath.Join("..", "..", noTailwindScript), []string{marked, named, converted})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{marked, named}; !reflect.DeepEqual(kept, want) {
		t.Errorf("kept %v, want %v", kept, want)
	}
}

func TestMissingNoTailwindScriptIsAnError(t *testing.T) {
	root := t.TempDir()
	if _, err := stillTailwind(filepath.Join(root, "missing.sh"), []string{root}); err == nil {
		t.Error("want an error for a missing script")
	}
}
