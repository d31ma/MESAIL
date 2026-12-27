package nocloud

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func attachmentsFromApplication() []string {
	return []string{"messaging", "link.seconds", "limit.bytes"}
}

func attachmentsFromDeployment() []string {
	return []string{"adapter", "folder", "link.base", "messaging"}
}

func attachmentsFromElsewhere() []string {
	return []string{"link.secret", "bucket"}
}

func settingValue(settings map[string]any, path string) any {
	name, rest, nested := strings.Cut(path, ".")
	if !nested {
		return settings[name]
	}
	child, _ := settings[name].(map[string]any)
	return settingValue(child, rest)
}

func readJson(t *testing.T, relative string) map[string]any {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repositoryRoot(t), relative))
	if err != nil {
		t.Fatal(err)
	}
	value := map[string]any{}
	if err := json.Unmarshal(content, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func wantValues(t *testing.T, file string, settings map[string]any, paths []string) {
	t.Helper()
	for _, path := range paths {
		if value := settingValue(settings, path); value == nil || value == "" {
			t.Errorf("%s has no value for attachments.%s", file, path)
		}
	}
}

func readNames(t *testing.T, file string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repositoryRoot(t), "apps/attachments/server/packages/attachments", file))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, match := range regexp.MustCompile(`json:"([a-z]+)"`).FindAllStringSubmatch(string(content), -1) {
		names = append(names, match[1])
	}
	return names
}

func nestedNames(t *testing.T, parent string, file string) []string {
	t.Helper()
	names := []string{}
	for _, name := range readNames(t, file) {
		names = append(names, parent+"."+name)
	}
	return names
}

func TestEverySettingTheAttachmentsCodeReadsHasASource(t *testing.T) {
	read := slices.DeleteFunc(readNames(t, "Settings.go"), func(name string) bool { return name == "link" || name == "limit" })
	read = append(read, nestedNames(t, "link", "LinkSettings.go")...)
	read = append(read, nestedNames(t, "limit", "LimitSettings.go")...)
	known := slices.Concat(attachmentsFromApplication(), attachmentsFromDeployment(), attachmentsFromElsewhere())
	for _, name := range read {
		if !slices.Contains(known, name) {
			t.Errorf("attachments.%s is read by the code but no settings file is checked for it", name)
		}
	}
}

func TestTheAttachmentsApplicationSettingsHaveValues(t *testing.T) {
	file := "apps/attachments/server/application.json"
	wantValues(t, file, section(t, applicationSettings(t, "attachments"), "attachments"), attachmentsFromApplication())
}

func TestEveryDeploymentGivesTheAttachmentsSettings(t *testing.T) {
	for file, path := range map[string]string{
		"deploy/floci/stack.json":  "lambdaSettings.attachments.attachments",
		"deploy/k3s/settings.json": "attachments.attachments",
	} {
		settings, _ := settingValue(readJson(t, file), path).(map[string]any)
		wantValues(t, file, settings, attachmentsFromDeployment())
	}
}

func TestTheLocalMessagingAddressIsTheMessagingServer(t *testing.T) {
	want := fmt.Sprintf("http://127.0.0.1:%v", settingValue(applicationSettings(t, "messaging"), "server.port"))
	if got := settingValue(applicationSettings(t, "attachments"), "attachments.messaging"); got != want {
		t.Errorf("attachments.messaging is %v, want %s", got, want)
	}
}
