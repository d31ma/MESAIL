package server_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"mesail.dev/tools/cli/server"
)

func routed(t *testing.T, setting string) func(*http.Request) (*url.URL, error) {
	t.Helper()
	address, err := server.Address{}.Read("https://mail.example.test")
	if err != nil {
		t.Fatal(err)
	}
	through, err := address.Through(setting)
	if err != nil {
		t.Fatal(err)
	}
	return server.Connector{}.Patient().Connect(through, "").HTTP.Transport.(*http.Transport).Proxy
}

func chosenFor(t *testing.T, target string) string {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := routed(t, "http://proxy.example.test:3128")(request)
	if err != nil {
		t.Fatal(err)
	}
	if proxy == nil {
		return ""
	}
	return proxy.String()
}

func TestNoProxySettingMeansNoProxy(t *testing.T) {
	if routed(t, "") != nil {
		t.Fatal("a proxy was set")
	}
}

func TestProxyIsUsedForAnotherMachine(t *testing.T) {
	if got := chosenFor(t, "https://mail.example.test/api/v1/x"); got != "http://proxy.example.test:3128" {
		t.Fatalf("got %q", got)
	}
}

func TestProxyIsNotUsedForThisMachine(t *testing.T) {
	for _, target := range []string{"http://127.0.0.1:9/x", "http://localhost:9/x", "http://[::1]:9/x", "https://127.0.0.1/x"} {
		if got := chosenFor(t, target); got != "" {
			t.Errorf("%s went through %q", target, got)
		}
	}
}

func TestProxyAcceptsPlainWebAddresses(t *testing.T) {
	for _, setting := range []string{"http://proxy.example.test:3128", "https://proxy.example.test", "http://127.0.0.1:3128/"} {
		if _, err := (server.Address{}).Through(setting); err != nil {
			t.Errorf("%s: %v", setting, err)
		}
	}
}

func TestProxyRefusesOtherTextWithoutRepeatingIt(t *testing.T) {
	refused := []string{
		"hidden.example.test:3128", "socks5://hidden.example.test", "http://", "http://:3128", "http://hidden@proxy.example.test",
		"http://proxy.example.test/hidden", "http://proxy.example.test?key=hidden", "http://proxy.example.test?",
		"http://proxy.example.test#hidden", "http://proxy hidden",
	}
	for _, setting := range refused {
		_, err := server.Address{}.Through(setting)
		assertExit(t, err, 2)
		if err != nil && strings.Contains(err.Error(), "hidden") {
			t.Errorf("the error repeats the setting: %v", err)
		}
	}
}

func TestSettingsFileReadsTheProxyAndAServerFlagKeepsIt(t *testing.T) {
	got, err := written(t, `{"proxy":"http://proxy.example.test:3128"}`).Read()
	want := server.Settings{Server: "https://mail.example.test", Proxy: "http://proxy.example.test:3128"}
	if err != nil || got.Overridden("https://mail.example.test") != want {
		t.Fatalf("got %+v, %v", got, err)
	}
}
