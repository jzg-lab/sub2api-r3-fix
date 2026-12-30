//go:build e2e

package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"golang.org/x/crypto/bcrypt"
)

type application struct {
	url    string
	db     *sql.DB
	client *http.Client
	admin  string
}

func startApplication(t *testing.T) *application {
	t.Helper()
	socket := os.Getenv("SUB2API_TEST_POSTGRES_SOCKET")
	require.True(t, filepath.IsAbs(socket) && !strings.ContainsAny(socket, " \t\n'\\"),
		"set SUB2API_TEST_POSTGRES_SOCKET to a disposable local PostgreSQL socket directory")
	dsn := url.URL{Scheme: "postgres", Path: "/sub2api_test"}
	dsn.RawQuery = url.Values{"host": {socket}, "sslmode": {"disable"}, "port": {"5432"}}.Encode()
	control, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, control.Close()) })
	var dbName, user string
	require.NoError(t, control.QueryRowContext(t.Context(), "SELECT current_database(), current_user").Scan(&dbName, &user))
	require.Equal(t, "sub2api_test", dbName)
	require.Regexp(t, "^[a-zA-Z0-9_-]+$", user)
	name := fmt.Sprintf("sub2api_e2e_%d", time.Now().UnixNano())
	_, err = control.ExecContext(t.Context(), "CREATE DATABASE "+name+" TEMPLATE template0")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := control.Exec("DROP DATABASE " + name)
		require.NoError(t, err)
	})
	dsn.Path = "/" + name
	db, err := sql.Open("postgres", dsn.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	// Disable periodic upstream probes and release lookups before starting the server.
	require.NoError(t, repository.ApplyMigrations(t.Context(), db))
	password := uuid.NewString()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT INTO users (email, password_hash, role) VALUES ('admin@example.com', $1, 'admin')", string(hash))
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO settings (key,value) VALUES
		('registration_enabled','true'),('email_verify_enabled','false'),
		('upstream_billing_probe_settings','{"enabled":false}'),
		('openai_codex_client_version_synced','0.123.0'),('claude_code_client_version_synced','2.1.0')
		ON CONFLICT (key) DO UPDATE SET value=excluded.value`)
	require.NoError(t, err)
	dir := t.TempDir()
	bin := filepath.Join(dir, "server")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../../cmd/server")
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)
	redis := miniredis.RunT(t)
	redisPort, err := strconv.Atoi(redis.Port())
	require.NoError(t, err)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr, ok := ln.Addr().(*net.TCPAddr)
	require.True(t, ok)
	port := addr.Port
	require.NoError(t, ln.Close())
	prices, err := filepath.Abs("../../resources/model-pricing/model_prices_and_context_window.json")
	require.NoError(t, err)
	priceData, err := os.ReadFile(prices)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "model_pricing.json"), priceData, 0600))
	cfg := map[string]any{
		"server":   map[string]any{"host": "127.0.0.1", "port": port, "mode": "release"},
		"database": map[string]any{"host": socket, "port": 5432, "user": user, "password": "", "dbname": name, "sslmode": "disable"},
		"redis":    map[string]any{"host": redis.Host(), "port": redisPort},
		"pricing":  map[string]any{"remote_url": "", "hash_url": "", "fallback_file": prices, "data_dir": dir},
		"security": map[string]any{"url_allowlist": map[string]any{"enabled": false, "allow_private_hosts": true, "allow_insecure_http": true}},
		"update":   map[string]any{"proxy_url": "http://127.0.0.1:1"},
		"totp":     map[string]any{"encryption_key": strings.ReplaceAll(uuid.NewString()+uuid.NewString(), "-", "")},
		"ops":      map[string]bool{"enabled": false},
		"log":      map[string]any{"level": "warn", "output": map[string]bool{"to_file": false, "to_stdout": true}},
	}
	config, err := json.Marshal(cfg)
	require.NoError(t, err)
	configPath := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(configPath, config, 0600))
	// Never inherit developer configuration, proxy settings, admin or provider credentials.
	cmd := exec.Command(bin)
	cmd.Dir = dir
	cmd.Env = []string{"DATA_DIR=" + dir, "CONFIG_FILE=" + configPath, "HOME=" + dir, "TZ=UTC"}
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	require.NoError(t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(20 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			t.Error("server did not shut down")
		}
		if t.Failed() {
			t.Log(logs.String())
		}
	})
	app := &application{url: fmt.Sprintf("http://127.0.0.1:%d", port), db: db, client: &http.Client{
		Timeout: 15 * time.Second, Transport: &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	t.Cleanup(app.client.CloseIdleConnections)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, app.url+"/readyz", nil)
		require.NoError(t, err)
		resp, err := app.client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				break
			}
		}
		select {
		case err := <-done:
			t.Fatalf("startup failed: %v", err)
		case <-ctx.Done():
			t.Fatal("server never ready")
		case <-time.After(100 * time.Millisecond):
		}
	}
	admin := app.api(t, "POST", "/auth/login", "", map[string]string{"email": "admin@example.com", "password": password})
	require.Equal(t, "admin", admin.Get("user.role").String())
	app.admin = admin.Get("access_token").String()
	require.NotEmpty(t, app.admin)
	status := app.api(t, "GET", "/admin/compliance", app.admin, nil)
	require.True(t, status.Get("required").Bool())
	invalid := app.request(t, "POST", "/api/v1/admin/compliance/accept", app.admin, map[string]string{"language": "en", "phrase": "incorrect"}, http.StatusBadRequest)
	require.Equal(t, "ADMIN_COMPLIANCE_INVALID_PHRASE", gjson.GetBytes(invalid, "reason").String())
	locked := app.request(t, "POST", "/api/v1/admin/groups", app.admin, map[string]string{"name": "locked"}, http.StatusLocked)
	require.Equal(t, "ADMIN_COMPLIANCE_ACK_REQUIRED", gjson.GetBytes(locked, "code").String())
	accepted := app.api(t, "POST", "/admin/compliance/accept", app.admin, map[string]string{"language": "en", "phrase": status.Get("ack_phrase_en").String()})
	require.Equal(t, "false", accepted.Get("required").Raw)
	return app
}

func (app *application) request(t *testing.T, method, path, token string, payload any, status int, idempotencyKey ...string) []byte {
	t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		require.NoError(t, err)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, app.url+path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if len(idempotencyKey) > 0 {
		req.Header.Set("Idempotency-Key", idempotencyKey[0])
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err = io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, checkStatus(resp.StatusCode, status), "%s %s: %s %s", method, req.URL.Path, gjson.GetBytes(body, "reason"), gjson.GetBytes(body, "message"))
	return body
}

func (app *application) api(t *testing.T, method, path, token string, payload any) gjson.Result {
	t.Helper()
	return app.apiStatus(t, method, path, token, payload, http.StatusOK)
}

func (app *application) apiStatus(t *testing.T, method, path, token string, payload any, status int) gjson.Result {
	t.Helper()
	body := app.request(t, method, "/api/v1"+path, token, payload, status)
	data, err := apiData(body)
	require.NoError(t, err, "%s: %s", path, gjson.GetBytes(body, "message"))
	return data
}

func apiData(body []byte) (gjson.Result, error) {
	data := gjson.GetBytes(body, "data")
	if !gjson.ValidBytes(body) || gjson.GetBytes(body, "code").Raw != "0" || (!data.IsObject() && !data.IsArray()) {
		return gjson.Result{}, fmt.Errorf("expected success envelope with data")
	}
	return data, nil
}
