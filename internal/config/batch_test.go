package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBatchConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "batch.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadBatchConfigExpandsEnv(t *testing.T) {
	t.Setenv("TAPR_TEST_TOKEN", "abc: 123")
	t.Setenv("TAPR_TEST_BODY", "line1\nline2")
	os.Unsetenv("TAPR_TEST_BASE")

	path := writeBatchConfig(t, `endpoints:
  - name: api
    url: ${TAPR_TEST_BASE:-http://localhost:8080}/health
    headers:
      Authorization: Bearer ${TAPR_TEST_TOKEN}
      X-Pass: pa$word $5 $HOME
      X-Literal: $${TAPR_TEST_TOKEN}
    body: '{"data": "${TAPR_TEST_BODY}"}'
`)

	cfg, err := LoadBatchConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ep := cfg.Endpoints[0]
	if ep.URL != "http://localhost:8080/health" {
		t.Errorf("url = %q", ep.URL)
	}
	if got := ep.Headers["Authorization"]; got != "Bearer abc: 123" {
		t.Errorf("Authorization = %q", got)
	}
	if got := ep.Headers["X-Pass"]; got != "pa$word $5 $HOME" {
		t.Errorf("X-Pass = %q", got)
	}
	if got := ep.Headers["X-Literal"]; got != "${TAPR_TEST_TOKEN}" {
		t.Errorf("X-Literal = %q", got)
	}
	if ep.Body != "{\"data\": \"line1\nline2\"}" {
		t.Errorf("body = %q", ep.Body)
	}
}

func TestLoadBatchConfigEnvOverridesDefault(t *testing.T) {
	t.Setenv("TAPR_TEST_BASE", "https://staging.example.com")
	path := writeBatchConfig(t, `endpoints:
  - name: api
    url: ${TAPR_TEST_BASE:-http://localhost:8080}/health
`)
	cfg, err := LoadBatchConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Endpoints[0].URL != "https://staging.example.com/health" {
		t.Errorf("url = %q", cfg.Endpoints[0].URL)
	}
}

func TestLoadBatchConfigMissingEnv(t *testing.T) {
	os.Unsetenv("TAPR_TEST_MISSING")
	path := writeBatchConfig(t, `endpoints:
  - name: api
    url: http://localhost/health
    headers:
      Authorization: Bearer ${TAPR_TEST_MISSING}
`)
	_, err := LoadBatchConfig(path)
	if err == nil {
		t.Fatal("expected error for unset variable")
	}
	if !strings.Contains(err.Error(), "TAPR_TEST_MISSING") {
		t.Errorf("error does not name variable: %v", err)
	}
}
