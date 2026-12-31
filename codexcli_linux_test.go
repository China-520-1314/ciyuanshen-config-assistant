//go:build codexcli

package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalSetupAndRestore(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	path := filepath.Join(home, ".codex", "config.toml")
	original := []byte("model = \"old\"\nmodel_provider = \"custom\"\n[model_providers.custom]\nbase_url = \"https://example.org\"\n")
	if err := atomicWrite(path, original); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	app.client.Transport = updateRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != defaultGatewayURL+"/models" || r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Fatal("unexpected model request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"one"},{"id":"two"}]}`))}, nil
	})
	var out bytes.Buffer
	run := func(input string) error {
		return selectAndConfigure(app, "test-secret", strings.NewReader(input), &out)
	}
	if run("1\nn\n") == nil || run("3\ny\n") == nil {
		t.Fatal("unexpected write")
	}
	if err := run("2\ny\n"); err != nil {
		t.Fatal(err)
	}
	if err := verifyCodexConfiguration(home, "test-secret"); err != nil {
		t.Fatal(err)
	}
	config, err := readTOMLMap(path)
	if err != nil || config["model"] != "two" || config["model_provider"] != managedProviderName {
		t.Fatal("model/provider mismatch")
	}
	data, _ := os.ReadFile(path)
	if !bytes.Contains(data, []byte("https://example.org")) || !bytes.Contains(data, []byte(defaultGatewayURL)) || strings.Contains(out.String(), "test-secret") {
		t.Fatal("provider or output mismatch")
	}
	auth := filepath.Join(home, ".codex", "auth.json")
	if info, err := os.Stat(auth); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("bad auth permissions")
	}
	backups, err := listBackups()
	if err != nil || len(backups) != 1 {
		t.Fatal("expected one backup")
	}
	if err := restoreCodexOnly(backups[0].ID); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if !bytes.Equal(data, original) {
		t.Fatal("restore mismatch")
	}
	if _, err := os.Stat(auth); !os.IsNotExist(err) {
		t.Fatal("new auth file not removed")
	}
}

func TestTerminalRejectCustomHome(t *testing.T) {
	home := isolateHome(t)
	t.Setenv("CODEX_HOME", filepath.Join(home, "custom"))
	result := NewApp().Configure(ConfigurationRequest{APIKey: "fixture", Targets: []string{"codex"}})
	if result.Success || result.Backup != nil || !strings.Contains(result.Error, "CODEX_HOME") {
		t.Fatal("expected refusal before write")
	}
}
