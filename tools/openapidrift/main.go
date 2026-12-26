// Command openapidrift checks the live Netcup SCP OpenAPI specification against a committed normalized baseline.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	specURL        string
	baselinePath   string
	reportPath     string
	updateBaseline bool
	writeOutputs   bool
	failOnDrift    bool
	timeout        time.Duration
}

const (
	defaultSpecURL      = "https://www.servercontrolpanel.de/scp-core/api/v1/openapi"
	defaultBaselinePath = "tools/openapidrift/baseline/scp.json"
	defaultTimeout      = 30 * time.Second
	specURLEnvVar       = "OPENAPI_SPEC_URL"
	githubOutputEnvVar  = "GITHUB_OUTPUT"
	reportMarker        = "<!-- openapi-drift-report -->"
	maxSpecBytes        = 16 << 20
	filePerm            = 0o644
	dirPerm             = 0o755
)

var errEmptyGitHubOutput = errors.New("--write-outputs requires GITHUB_OUTPUT environment variable to be set")

func main() {
	cfg := parseFlags()
	if err := run(context.Background(), cfg, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() config {
	defaultURL := defaultSpecURL
	if envURL := strings.TrimSpace(os.Getenv(specURLEnvVar)); envURL != "" {
		defaultURL = envURL
	}

	var cfg config
	flag.StringVar(&cfg.specURL, "spec-url", defaultURL, "URL of the live OpenAPI JSON specification")
	flag.StringVar(&cfg.baselinePath, "baseline", defaultBaselinePath, "path to the committed normalized baseline JSON file")
	flag.StringVar(&cfg.reportPath, "report", "", "optional path to write the Markdown drift report")
	flag.BoolVar(&cfg.updateBaseline, "update-baseline", false, "fetch the live spec, normalize it, and write it to --baseline")
	flag.BoolVar(&cfg.writeOutputs, "write-outputs", false, "append drift outputs to GITHUB_OUTPUT")
	flag.BoolVar(&cfg.failOnDrift, "fail-on-drift", false, "exit with a non-zero status code when drift is detected")
	flag.DurationVar(&cfg.timeout, "timeout", defaultTimeout, "HTTP request timeout when fetching --spec-url")
	flag.Parse()
	return cfg
}

func run(ctx context.Context, cfg config, out io.Writer) error {
	liveRaw, err := fetchSpec(ctx, cfg.specURL, cfg.timeout)
	if err != nil {
		return err
	}

	if cfg.updateBaseline {
		return updateBaseline(cfg.baselinePath, liveRaw, out)
	}

	baselineRaw, err := os.ReadFile(cfg.baselinePath)
	if err != nil {
		return fmt.Errorf("read baseline %s: %w", cfg.baselinePath, err)
	}

	report, err := diffSpecs(baselineRaw, liveRaw)
	if err != nil {
		return err
	}

	if err := writeOutputsAndReport(cfg, report); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(out, summaryLine(report)); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	if cfg.failOnDrift && report.HasDrift {
		return fmt.Errorf("openapi drift detected (live version %s)", report.LiveVersion)
	}
	return nil
}

func updateBaseline(path string, liveRaw []byte, out io.Writer) error {
	normalized, version, err := normalizeSpec(liveRaw)
	if err != nil {
		return fmt.Errorf("normalize live spec: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("create baseline directory: %w", err)
	}
	if err := os.WriteFile(path, normalized, filePerm); err != nil {
		return fmt.Errorf("write baseline %s: %w", path, err)
	}
	if _, err := fmt.Fprintf(out, "Updated normalized baseline %s from live version %s\n", path, displayVersion(version)); err != nil {
		return fmt.Errorf("write status: %w", err)
	}
	return nil
}

func writeOutputsAndReport(cfg config, report DriftReport) error {
	if cfg.reportPath != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.reportPath), dirPerm); err != nil {
			return fmt.Errorf("create report directory: %w", err)
		}
		if err := os.WriteFile(cfg.reportPath, []byte(renderMarkdown(report)), filePerm); err != nil {
			return fmt.Errorf("write report %s: %w", cfg.reportPath, err)
		}
	}
	if cfg.writeOutputs {
		path := strings.TrimSpace(os.Getenv(githubOutputEnvVar))
		if path == "" {
			return errEmptyGitHubOutput
		}
		if err := appendGitHubOutputs(path, report); err != nil {
			return err
		}
	}
	return nil
}

func appendGitHubOutputs(path string, report DriftReport) error {
	var b strings.Builder
	fmt.Fprintf(&b, "drift=%t\n", report.HasDrift)
	fmt.Fprintf(&b, "live_version=%s\n", sanitizeOutputValue(report.LiveVersion))
	fmt.Fprintf(&b, "baseline_version=%s\n", sanitizeOutputValue(report.BaselineVersion))
	fmt.Fprintf(&b, "summary=%s\n", sanitizeOutputValue(summaryLine(report)))
	fmt.Fprintf(&b, "fingerprint=%s\n", reportFingerprint(report))

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

func sanitizeOutputValue(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "\r", " "), "\n", " ")
}

func reportFingerprint(report DriftReport) string {
	sum := sha256.Sum256([]byte(report.normalizedBase + "\n" + report.normalizedLive))
	return hex.EncodeToString(sum[:])[:12]
}

func fetchSpec(ctx context.Context, url string, timeout time.Duration) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch openapi spec: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "warn: close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s fetching openapi spec", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSpecBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read openapi spec: %w", err)
	}
	if len(body) > maxSpecBytes {
		return nil, fmt.Errorf("openapi spec exceeds %d byte limit", maxSpecBytes)
	}
	return body, nil
}
