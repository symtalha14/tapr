package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBatchConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "batch.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadBatchConfigUnknownKeys(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantSubstr []string
		noSuggest  bool
	}{
		{
			name: "top-level typo",
			content: `concurrency: 3
timout: 5s
endpoints:
  - url: https://example.com
`,
			wantSubstr: []string{`unknown key "timout"`, "line 2", `Did you mean "timeout"?`},
		},
		{
			name: "endpoint typo",
			content: `endpoints:
  - name: a
    url: https://example.com
    methdo: GET
`,
			wantSubstr: []string{`unknown key "methdo"`, "line 4", `Did you mean "method"?`},
		},
		{
			name: "endpoint expect typo",
			content: `endpoints:
  - url: https://example.com
    expected_stauts: 201
`,
			wantSubstr: []string{`unknown key "expected_stauts"`, "line 3", `Did you mean "expected_status"?`},
		},
		{
			name: "no close match",
			content: `endpoints:
  - url: https://example.com
    zzzzzzzz: 1
`,
			wantSubstr: []string{`unknown key "zzzzzzzz"`, "line 3"},
			noSuggest:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadBatchConfig(writeBatchConfig(t, tt.content))
			if err == nil {
				t.Fatal("expected error for unknown key")
			}
			for _, s := range tt.wantSubstr {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q missing %q", err.Error(), s)
				}
			}
			if tt.noSuggest && strings.Contains(err.Error(), "Did you mean") {
				t.Errorf("unexpected suggestion in %q", err.Error())
			}
		})
	}
}

func TestLoadBatchConfigValid(t *testing.T) {
	content := `timeout: 10s
concurrency: 3
endpoints:
  - name: "Post"
    url: https://example.com/post
    method: POST
    body: "{}"
    expected_status: 201
    timeout: 2s
    headers:
      Content-Type: application/json
      X-Anything: free-form
`
	cfg, err := LoadBatchConfig(writeBatchConfig(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Endpoints) != 1 || cfg.Endpoints[0].Headers["X-Anything"] != "free-form" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoadBatchConfigSample(t *testing.T) {
	if _, err := LoadBatchConfig(filepath.Join("..", "..", "sample", "endpoints.yaml")); err != nil {
		t.Fatalf("sample config failed to load: %v", err)
	}
}
