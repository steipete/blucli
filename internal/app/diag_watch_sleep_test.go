package app

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type cancelOnWrite struct {
	io.Writer
	cancel context.CancelFunc
}

func (w cancelOnWrite) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	w.cancel()
	return n, err
}

func TestRunDiag(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		switch r.URL.Path {
		case "/Status":
			_, _ = w.Write([]byte(`<status state="play" volume="10" mute="0" artist="A" title1="T" etag="s1" name="Room" model="M"/>`))
		case "/SyncStatus":
			_, _ = w.Write([]byte(`<SyncStatus group="G" volume="10" mute="0" etag="x"><master port="11000">host</master></SyncStatus>`))
		case "/Presets":
			_, _ = w.Write([]byte(`<presets><preset id="1" name="A"/></presets>`))
		case "/Playlist":
			_, _ = w.Write([]byte(`<playlist id="1" length="0"/>`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	cfgPath := writeTestConfig(t, srv.URL)

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Run(context.Background(), []string{"--config", cfgPath, "--discover=false", "diag"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code = %d; stderr=%q", code, errOut.String())
	}
	if got := out.String(); !strings.Contains(got, "\"device\"") || !strings.Contains(got, "\"status\"") || !strings.Contains(got, "\"sync\"") {
		t.Fatalf("stdout = %q; want json report", got)
	}
}

func TestRunSleep(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Sleep" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("15"))
	}))
	t.Cleanup(srv.Close)

	cfgPath := writeTestConfig(t, srv.URL)

	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Run(context.Background(), []string{"--config", cfgPath, "--discover=false", "sleep"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code = %d; stderr=%q", code, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != "15" {
		t.Fatalf("stdout = %q; want 15", got)
	}
}

func TestRunWatchCancelsAfterFirstUpdate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		mode, path, response, want string
	}{
		{"status", "/Status", `<status state="play" volume="10" etag="e1"/>`, "vol=10"},
		{"sync", "/SyncStatus", `<SyncStatus group="G" etag="x"><master port="11000">host</master></SyncStatus>`, "group: G"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path || r.URL.Query().Get("timeout") != "30" {
					t.Errorf("unexpected poll: %s", r.URL)
				}
				w.Header().Set("Content-Type", "application/xml")
				_, _ = io.WriteString(w, tc.response)
			}))
			defer srv.Close()

			var out, errOut bytes.Buffer
			args := []string{"--config", writeTestConfig(t, srv.URL), "--discover=false", "watch", tc.mode}
			code := Run(ctx, args, cancelOnWrite{Writer: &out, cancel: cancel}, &errOut)
			if code != 0 || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("exit %d, stdout=%q stderr=%q", code, out.String(), errOut.String())
			}
		})
	}
}
