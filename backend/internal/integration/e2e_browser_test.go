//go:build e2e && browser

package integration

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBrowser(t *testing.T) {
	dist := os.Getenv("SUB2API_BROWSER_DIST")
	require.FileExists(t, filepath.Join(dist, "index.html"), "build the frontend before running browser tests")
	app := startApplication(t)
	group := app.group(t, "UI Test Group", "anthropic")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { answer(t, w, r) }))
	defer upstream.Close()
	app.account(t, group, "anthropic", "ui-primary", 1, upstream.URL)
	_, err := app.db.ExecContext(t.Context(), "INSERT INTO settings(key,value) VALUES('default_balance','10') ON CONFLICT (key) DO UPDATE SET value='10'")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	target, err := url.Parse(app.url)
	require.NoError(t, err)
	result := make(chan string, 1)
	mux := http.NewServeMux()
	proxy := httputil.NewSingleHostReverseProxy(target)
	mux.Handle("/api/", proxy)
	mux.Handle("/setup/", proxy)
	mux.Handle("/assets/", http.FileServer(http.Dir(dist)))
	mux.HandleFunc("GET /__test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../../../frontend/e2e/user-flow.html")
	})
	billed := make(chan struct{})
	mux.HandleFunc("POST /__result", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil {
			w.WriteHeader(400)
			return
		}
		select {
		case result <- string(body):
			if string(body) == "CREATED" {
				select {
				case <-billed:
				case <-ctx.Done():
				}
			}
		default:
			w.WriteHeader(409)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(dist, "index.html"))
	})
	site := httptest.NewServer(mux)
	defer site.Close()
	defer site.CloseClientConnections()
	defer cancel()
	address := site.URL + "/__test"
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		chrome := exec.CommandContext(ctx, "google-chrome", "--headless", "--no-first-run", "--disable-background-networking", "--user-data-dir="+t.TempDir(), address)
		require.NoError(t, chrome.Start())
		defer func() { cancel(); _ = chrome.Wait() }()
	} else {
		space := "Sub2API " + site.URL
		run := func(script string) {
			t.Helper()
			cmd := exec.CommandContext(ctx, "ego-browser", "nodejs")
			cmd.Stdin = strings.NewReader(script)
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
		}
		run(fmt.Sprintf(`const task=await createTaskSpace(%q); await task.page('p1').goto(%q);`, space, address))
		defer func() {
			if !t.Failed() && ctx.Err() == nil {
				run(fmt.Sprintf(`const task=await useTaskSpace(%q); await task.finish({keep:[]});`, space))
			}
		}()
	}
	expect := func(want string) {
		t.Helper()
		select {
		case state := <-result:
			require.Equal(t, want, state)
		case <-ctx.Done():
			t.Fatalf("browser did not report %s", want)
		}
	}
	expect("CREATED")
	var key string
	require.NoError(t, app.db.QueryRowContext(ctx, `SELECT k.key FROM api_keys k JOIN users u ON k.user_id=u.id
		WHERE u.email='browser@example.com' AND k.name='desktop-test' AND k.group_id=$1 AND k.billing_source='balance' AND k.deleted_at IS NULL`, group).Scan(&key))
	app.invoke(t, key)
	require.Eventually(t, func() bool {
		var count int
		err := app.db.QueryRowContext(ctx, "SELECT count(*) FROM usage_logs").Scan(&count)
		return err == nil && count == 1
	}, 10*time.Second, 100*time.Millisecond)
	close(billed)
	expect("PASS")
}
