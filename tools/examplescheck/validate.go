package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type runner struct {
	terraform string
	version   version
	work      string
	env       []string
}

func newRunner(ctx context.Context, cfg config, work string) (*runner, error) {
	cliConfig := filepath.Join(work, cliConfigName)
	if err := writeCLIConfig(cliConfig, cfg.providerDir); err != nil {
		return nil, err
	}
	r := &runner{
		terraform: cfg.terraform,
		work:      work,
		env:       append(os.Environ(), "TF_CLI_CONFIG_FILE="+cliConfig, "CHECKPOINT_DISABLE=1"),
	}
	output, err := r.command(ctx, "", "version", "-json").Output()
	if err != nil {
		return nil, fmt.Errorf("run %s version: %w", cfg.terraform, err)
	}
	var info struct {
		Version string `json:"terraform_version"`
	}
	if err := json.Unmarshal(output, &info); err != nil {
		return nil, fmt.Errorf("decode terraform version: %w", err)
	}
	r.version, err = parseVersion(info.Version)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *runner) command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, r.terraform, args...)
	cmd.Dir = dir
	cmd.Env = r.env
	return cmd
}

// checkAll validates every directory and reports all failures before returning an error.
func (r *runner) checkAll(ctx context.Context, dirs []string, out io.Writer) error {
	var failed, skipped int
	for i, dir := range dirs {
		status, err := r.check(ctx, dir, filepath.Join(r.work, "example-"+strconv.Itoa(i)))
		var line string
		switch {
		case err != nil:
			failed++
			line = fmt.Sprintf("FAIL %s\n%s", dir, indent(err.Error()))
		case status != "":
			skipped++
			line = fmt.Sprintf("SKIP %s: %s", dir, status)
		default:
			line = "ok   " + dir
		}
		if _, err := fmt.Fprintln(out, line); err != nil {
			return fmt.Errorf("write result: %w", err)
		}
	}
	if _, err := fmt.Fprintf(out, "%d example(s): %d ok, %d failed, %d skipped\n",
		len(dirs), len(dirs)-failed-skipped, failed, skipped); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	if failed > 0 {
		return fmt.Errorf("%d %w", failed, errExamplesFailed)
	}
	return nil
}

// check validates one example directory; a non-empty string is the reason it was skipped.
func (r *runner) check(ctx context.Context, src, dst string) (string, error) {
	sources, err := readSources(src)
	if err != nil {
		return "", err
	}
	if required, ok := minimumVersion(sources); ok && r.version.less(required) {
		return fmt.Sprintf("requires Terraform >= %s, found %s", required, r.version), nil
	}
	if err := prepare(dst, sources); err != nil {
		return "", err
	}
	args := []string{"validate", "-no-color"}
	if hasQuery(sources) {
		args = append(args, "-query")
	}
	output, err := r.command(ctx, dst, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("terraform validate: %w\n%s", err, diagnostics(string(output)))
	}
	return "", nil
}

// diagnostics drops the dev_overrides warning that precedes every validation error.
func diagnostics(output string) string {
	if i := strings.Index(output, "Error:"); i >= 0 {
		output = output[i:]
	}
	return strings.TrimSpace(output)
}
