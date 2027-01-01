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

const (
	scpMarker      = "<!-- openapi-drift-report -->"
	cloudDNSMarker = "<!-- openapi-drift-report:clouddns -->"
)

func TestWithDefaultsPerAPI(t *testing.T) {
	t.Parallel()

	cases := map[string]struct{ url, baseline string }{
		"":         {"https://www.servercontrolpanel.de/scp-core/api/v1/openapi", "tools/openapidrift/baseline/scp.json"},
		"scp":      {"https://www.servercontrolpanel.de/scp-core/api/v1/openapi", "tools/openapidrift/baseline/scp.json"},
		"clouddns": {"https://api.netcup.com/v1/openapi.json", "tools/openapidrift/baseline/clouddns.json"},
	}
	for api, want := range cases {
		cfg, err := config{api: api}.withDefaults()
		if err != nil {
			t.Fatalf("api %q: %v", api, err)
		}
		if cfg.specURL != want.url || cfg.baselinePath != want.baseline {
			t.Errorf("api %q: got %s / %s", api, cfg.specURL, cfg.baselinePath)
		}
	}
}

func TestWithDefaultsKeepsOverridesAndRejectsUnknownAPI(t *testing.T) {
	t.Parallel()

	cfg, err := config{api: apiCloudDNS, specURL: "u", baselinePath: "b"}.withDefaults()
	if err != nil || cfg.specURL != "u" || cfg.baselinePath != "b" {
		t.Fatalf("expected overrides to be kept, got %+v, %v", cfg, err)
	}
	if _, err := (config{api: "dns"}).withDefaults(); err == nil || !strings.Contains(err.Error(), "clouddns, scp") {
		t.Fatalf("expected unknown API error, got %v", err)
	}
}

func TestReportUsesAPITitleAndMarker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(sampleBaseline))
	}))
	defer server.Close()

	for api, want := range map[string][]string{
		apiSCP:      {scpMarker, "## Netcup SCP OpenAPI Drift Report"},
		apiCloudDNS: {cloudDNSMarker, "## Netcup CloudDNS OpenAPI Drift Report", "--api clouddns --update-baseline"},
	} {
		dir := t.TempDir()
		cfg := config{api: api, specURL: server.URL, baselinePath: filepath.Join(dir, "baseline.json"), timeout: 5 * time.Second}
		cfg.updateBaseline = true
		if err := run(context.Background(), cfg, &strings.Builder{}); err != nil {
			t.Fatalf("update baseline: %v", err)
		}
		cfg.updateBaseline, cfg.reportPath = false, filepath.Join(dir, "report.md")
		writeFile(t, cfg.baselinePath, `{"paths":{}}`)
		if err := run(context.Background(), cfg, &strings.Builder{}); err != nil {
			t.Fatalf("drift check: %v", err)
		}
		assertFileContains(t, cfg.reportPath, want...)
	}
}

// The workflow finds an existing issue by substring, so neither marker may contain the other.
func TestMarkersDoNotCollide(t *testing.T) {
	t.Parallel()

	if strings.Contains(cloudDNSMarker, scpMarker) || strings.Contains(scpMarker, cloudDNSMarker) {
		t.Fatal("drift issue markers overlap")
	}
	if apiProfiles()[apiSCP].marker != scpMarker || apiProfiles()[apiCloudDNS].marker != cloudDNSMarker {
		t.Fatal("drift issue markers changed; open issues would no longer be found")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
