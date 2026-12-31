package server_test

import (
	"strings"
	"testing"

	"mesail.dev/tools/cli/server"
)

func TestAddressAcceptsHTTPSAndLocalHTTP(t *testing.T) {
	accepted := []string{
		"https://mail.example.test", "https://mail.example.test/base/",
		"http://localhost:8080", "http://LOCALHOST", "http://127.0.0.1:9", "http://127.8.0.1", "http://[::1]:8080",
	}
	for _, text := range accepted {
		if _, err := (server.Address{}).Read(text); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
}

func TestAddressRefusesWithoutRepeatingTheText(t *testing.T) {
	refused := []string{
		"", "http://mail.example.test", "http://192.168.1.10", "http://0.0.0.0", "http://localhost.example.test",
		"http://127.0.0.1.example.test", "http://name.localhost", "ftp://localhost", "mail.example.test", "https://",
		"https://:443", "https://person:hidden@mail.example.test", "https://mail.example.test?key=hidden",
		"https://mail.example.test?", "https://mail.example.test#hidden", "https://mail .example.test/hidden",
	}
	for _, text := range refused {
		_, err := (server.Address{}).Read(text)
		assertExit(t, err, 2)
		if err != nil && (strings.Contains(err.Error(), "hidden") || strings.Contains(err.Error(), "example")) {
			t.Errorf("the error repeats the text: %v", err)
		}
	}
}
