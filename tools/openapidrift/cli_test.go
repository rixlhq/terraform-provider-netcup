package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunUpdateBaselineAndWriteOutputs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleBaseline))
	}))
	defer server.Close()

	dir := t.TempDir()
	baselinePath := filepath.Join(dir, "baseline", "scp.json")
	reportPath := filepath.Join(dir, "report.md")
	outputPath := filepath.Join(dir, "github_output.txt")
	t.Setenv(githubOutputEnvVar, outputPath)

	updateCfg := config{specURL: server.URL, baselinePath: baselinePath, updateBaseline: true, timeout: 5 * time.Second}
	if err := run(context.Background(), updateCfg, &strings.Builder{}); err != nil {
		t.Fatalf("update baseline failed: %v", err)
	}
	assertFileLacks(t, baselinePath, "2026.1201.000000")

	checkCfg := config{specURL: server.URL, baselinePath: baselinePath, reportPath: reportPath, writeOutputs: true, timeout: 5 * time.Second}
	if err := run(context.Background(), checkCfg, &strings.Builder{}); err != nil {
		t.Fatalf("drift check failed: %v", err)
	}

	assertFileContains(t, outputPath, "drift=false", "live_version=2026.1201.000000", "fingerprint=")
	assertFileContains(t, reportPath, "No OpenAPI drift detected")
}

func assertFileContains(t *testing.T, path string, wants ...string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	content := string(raw)
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("expected %s to contain %q, got:\n%s", path, want, content)
		}
	}
}

func assertFileLacks(t *testing.T, path, unwanted string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if strings.Contains(string(raw), unwanted) {
		t.Fatalf("expected %s not to contain %q", path, unwanted)
	}
}
