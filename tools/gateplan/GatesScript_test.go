package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func gatesFunction(t *testing.T, name string) string {
	t.Helper()
	script, failure := os.ReadFile("../../scripts/gates.sh")
	if failure != nil {
		t.Fatal(failure)
	}
	_, after, found := strings.Cut(string(script), "\n"+name+"() {\n")
	body, _, closed := strings.Cut(after, "\n}\n")
	if !found || !closed {
		t.Fatalf("scripts/gates.sh has no function %s", name)
	}
	return name + "() {\n" + body + "\n}\n"
}

func gatesAnswer(t *testing.T, script string, module string) (int, string) {
	t.Helper()
	command := exec.Command("bash", "-c", script, "bash", module)
	output, failure := command.Output()
	if command.ProcessState == nil {
		t.Fatal(failure)
	}
	return command.ProcessState.ExitCode(), string(output)
}

func productionModule(t *testing.T, module string) int {
	t.Helper()
	code, _ := gatesAnswer(t, gatesFunction(t, "is_production_module")+`is_production_module "$1"`, module)
	return code
}

func expectCode(t *testing.T, got int, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("got exit code %d, want %d", got, want)
	}
}

func TestGatesRunCrapForTheProductTool(t *testing.T) {
	expectCode(t, productionModule(t, "tools/cli"), 0)
}

func TestGatesRunNoCrapForAHelperTool(t *testing.T) {
	expectCode(t, productionModule(t, "tools/crap"), 1)
}

func TestGatesNeverReuseAnOldResultOfThisModule(t *testing.T) {
	script := gatesFunction(t, "module_reads_repository_files") + gatesFunction(t, "module_cache_option") + `module_cache_option "$1"`
	_, option := gatesAnswer(t, script, "tools/gateplan")
	if option != "-count=1\n" {
		t.Fatalf("got %q, want -count=1", option)
	}
}
