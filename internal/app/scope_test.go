package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestEmptySelection(t *testing.T) {
	t.Setenv("BLU_DEVICE", "")
	t.Setenv("SPOTIFY_CLIENT_ID", "")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer server.Close()
	configPath := writeTestConfig(t, server.URL)
	for _, pattern := range []string{
		"--device", "--config", "--device= pause", "--device -dry-run pause", "queue clear --dry-run", "queue clear -- --dry-run", "group add 127.0.0.2 -- --dry-run", "volume up -- --device %", "playlists --expr --service Test",
		"play --url", "group add 127.0.0.2 --name", "queue list -start=", "queue list --end", "tunein play --id", "spotify play --spotify-device",
		"--device % status", "--device % pause", "--config % status", "--config % stop",
		"play --url %", "play %", "playlists --service %", "playlists --category %", "playlists --expr %",
		"browse --key %", "browse --key Test --q %", "group add 127.0.0.2 --name %", "group add %", "group remove %",
		"inputs play %", "presets load %", "tunein play --id % Test", "spotify play --type % Test",
		"spotify play --market % Test", "spotify play --spotify-device % Test", "spotify login --no-open --client-id %",
		"spotify login --no-open --redirect %", "queue clear --device %", "playlists --expr % --service Test",
	} {
		for _, value := range []string{"", " \t "} {
			args := []string{"--config", configPath, "--discover=false"}
			for _, arg := range strings.Fields(pattern) {
				if arg == "%" {
					arg = value
				}
				args = append(args, arg)
			}
			var out, errOut bytes.Buffer
			if code := Run(t.Context(), args, &out, &errOut); code != 2 || errOut.Len() == 0 || out.Len() != 0 {
				t.Errorf("%q: code %d, stderr %q", args, code, errOut.String())
			}
		}
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("unexpected player requests: %d", n)
	}
}

func TestNestedHelpBeforeConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"queue clear", "queue save", "group add", "watch status", "mute toggle", "spotify logout", "spotify login", "spotify play", "presets load", "volume up", "inputs play", "tunein search", "completions bash", "repeat track", "shuffle on"} {
		args := append([]string{"--config", path}, strings.Fields(cmd)...)
		var out, errOut bytes.Buffer
		if code := Run(t.Context(), append(args, "--help"), &out, &errOut); code != 0 || errOut.Len() != 0 || !strings.Contains(out.String(), "Usage:") {
			t.Errorf("%s: code %d, stderr %q", cmd, code, errOut.String())
		}
	}
}

func TestLiteralFlagValue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "--help" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte("<browse/>"))
	}))
	defer server.Close()
	var out, errOut bytes.Buffer
	args := []string{"--config", writeTestConfig(t, server.URL), "--device", strings.TrimPrefix(server.URL, "http://"), "browse", "--key=Library", "--q=--help"}
	if code := Run(t.Context(), args, &out, &errOut); code != 0 || strings.Contains(out.String(), "Usage:") {
		t.Fatalf("code %d, stderr %q", code, errOut.String())
	}
}
