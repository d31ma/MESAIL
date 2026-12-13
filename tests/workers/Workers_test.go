package workers

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const workerSwitch = `scheduling.WorkerSwitch{ApplicationJson: `

type lambdaProfile struct {
	Server struct {
		Host string `json:"host"`
	} `json:"server"`
	Workers struct {
		Enabled *bool `json:"enabled"`
	} `json:"workers"`
	Datasource struct {
		Url string `json:"url"`
	} `json:"datasource"`
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("repository root: %v", err)
	}
	return root
}

func repositoryFile(t *testing.T, relative string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(repositoryRoot(t), relative))
	if err != nil {
		t.Fatalf("read %s: %v", relative, err)
	}
	return string(text)
}

func wantSwitch(t *testing.T, relative string) {
	t.Helper()
	if !strings.Contains(repositoryFile(t, relative), workerSwitch) {
		t.Fatalf("%s does not run its work through %s...}", relative, workerSwitch)
	}
}

func runWriteProfile(t *testing.T, arguments ...string) string {
	t.Helper()
	app := t.TempDir()
	if err := os.MkdirAll(filepath.Join(app, "server"), 0o755); err != nil {
		t.Fatalf("make server folder: %v", err)
	}
	script := repositoryFile(t, filepath.Join("deploy", "lambda", "write-profile.sh"))
	command := exec.Command("sh", append([]string{"-s", app}, arguments...)...)
	command.Stdin = strings.NewReader(script)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("write-profile.sh: %v\n%s", err, output)
	}
	return app
}

func writtenProfile(t *testing.T) lambdaProfile {
	t.Helper()
	app := runWriteProfile(t, "directory", "true")
	text, err := os.ReadFile(filepath.Join(app, "server", "application.lambda.json"))
	if err != nil {
		t.Fatalf("read application.lambda.json: %v", err)
	}
	profile := lambdaProfile{}
	if err := json.Unmarshal(text, &profile); err != nil {
		t.Fatalf("application.lambda.json is not JSON: %v\n%s", err, text)
	}
	return profile
}

func TestLambdaProfileNamesTheDataFolderOfAStorageService(t *testing.T) {
	profile := writtenProfile(t)
	if profile.Datasource.Url != "/mnt/data/directory" {
		t.Fatalf("datasource.url is %q, want /mnt/data/directory", profile.Datasource.Url)
	}
}

func TestLambdaProfileHasNoDatasourceForAServiceWithoutStorage(t *testing.T) {
	app := runWriteProfile(t, "identity", "false")
	text, err := os.ReadFile(filepath.Join(app, "server", "application.lambda.json"))
	if err != nil {
		t.Fatalf("read application.lambda.json: %v", err)
	}
	if strings.Contains(string(text), "datasource") {
		t.Fatalf("a service without storage has a datasource: %s", text)
	}
}

func TestLambdaProfileWritesNoEnvironmentFile(t *testing.T) {
	app := runWriteProfile(t, "directory", "true")
	if _, err := os.Stat(filepath.Join(app, ".env")); err == nil {
		t.Fatal("write-profile.sh wrote a .env file; settings are properties and secrets come from the function environment")
	}
}

func TestDeployProfileHoldsTheSettingsItIsGiven(t *testing.T) {
	app := runWriteProfile(t, "attachments", "true", `{"attachments":{"adapter":"local"}}`)
	text, err := os.ReadFile(filepath.Join(app, "server", "application.deploy.json"))
	if err != nil {
		t.Fatalf("read application.deploy.json: %v", err)
	}
	if strings.TrimSpace(string(text)) != `{"attachments":{"adapter":"local"}}` {
		t.Fatalf("application.deploy.json is %s", text)
	}
}

func TestDeployProfileIsAnEmptyObjectWithoutSettings(t *testing.T) {
	app := runWriteProfile(t, "directory", "true")
	text, err := os.ReadFile(filepath.Join(app, "server", "application.deploy.json"))
	if err != nil {
		t.Fatalf("read application.deploy.json: %v", err)
	}
	if strings.TrimSpace(string(text)) != "{}" {
		t.Fatalf("application.deploy.json is %s, want {}", text)
	}
}

func TestLambdaProfileTurnsWorkersOff(t *testing.T) {
	profile := writtenProfile(t)
	if profile.Workers.Enabled == nil || *profile.Workers.Enabled {
		t.Fatalf("workers.enabled is %v, want false", profile.Workers.Enabled)
	}
}

func TestLambdaProfileKeepsTheLoopbackHost(t *testing.T) {
	profile := writtenProfile(t)
	if profile.Server.Host != "127.0.0.1" {
		t.Fatalf("server.host is %q, want 127.0.0.1", profile.Server.Host)
	}
}

func TestMachineSettingsNameTheCacheFolder(t *testing.T) {
	home := t.TempDir()
	script := repositoryFile(t, filepath.Join("deploy", "lambda", "write-machine-settings.sh"))
	command := exec.Command("sh", "-s", "/tmp/tac-cache")
	command.Env = append(os.Environ(), "HOME="+home)
	command.Stdin = strings.NewReader(script)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("write-machine-settings.sh: %v\n%s", err, output)
	}
	text, err := os.ReadFile(filepath.Join(home, ".yckr", "config.json"))
	if err != nil {
		t.Fatalf("read config.json: %v", err)
	}
	settings := struct {
		Format int `json:"format"`
		Cache  struct {
			Dir string `json:"dir"`
		} `json:"cache"`
	}{}
	if err := json.Unmarshal(text, &settings); err != nil {
		t.Fatalf("config.json is not JSON: %v\n%s", err, text)
	}
	if settings.Format != 1 {
		t.Fatalf("format is %d, want 1", settings.Format)
	}
	if settings.Cache.Dir != "/tmp/tac-cache" {
		t.Fatalf("cache.dir is %q, want /tmp/tac-cache", settings.Cache.Dir)
	}
}

func TestEveryWorkerIsListed(t *testing.T) {
	found, err := filepath.Glob(filepath.Join(repositoryRoot(t), "apps", "*", "server", "workers", "*.go"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	want := []string{
		"channels/server/workers/outbox-relay.go",
		"devicebox/server/workers/devicebox-expiry.go",
		"devicebox/server/workers/outbox-relay.go",
		"directory/server/workers/directory-removals.go",
		"directory/server/workers/outbox-relay.go",
		"mail-in/server/workers/outbox-relay.go",
		"mail-out/server/workers/deliver.go",
		"messaging/server/workers/changes-cleanup.go",
		"messaging/server/workers/outbox-relay.go",
		"notify/server/workers/notify-jobs.go",
		"realtime/server/workers/sweep.go",
	}
	prefix := filepath.Join(repositoryRoot(t), "apps") + string(filepath.Separator)
	got := strings.Split(strings.ReplaceAll(strings.Join(found, "\n"), prefix, ""), "\n")
	if !slices.Equal(got, want) {
		t.Fatalf("workers are %v; a new worker needs a case in this file (Lambda apps run it through the switch), want %v", got, want)
	}
}

func TestChannelsOutboxRelayUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/channels/server/workers/outbox-relay.go")
}

func TestDeviceboxExpiryUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/devicebox/server/workers/devicebox-expiry.go")
}

func TestDeviceboxOutboxRelayUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/devicebox/server/workers/outbox-relay.go")
}

func TestDirectoryRemovalsUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/directory/server/workers/directory-removals.go")
}

func TestDirectoryOutboxRelayUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/directory/server/workers/outbox-relay.go")
}

func TestMailInOutboxRelayUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/mail-in/server/workers/outbox-relay.go")
}

func TestMailOutDeliverUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/mail-out/server/workers/deliver.go")
}

func TestMessagingChangesCleanupUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/messaging/server/workers/changes-cleanup.go")
}

func TestMessagingOutboxRelayUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/messaging/server/workers/outbox-relay.go")
}

func TestNotifyJobsUsesTheSwitch(t *testing.T) {
	wantSwitch(t, "apps/notify/server/workers/notify-jobs.go")
}
