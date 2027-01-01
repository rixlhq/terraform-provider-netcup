// Command examplescheck runs `terraform validate` on every example directory against the locally built provider.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type config struct {
	examplesDir string
	terraform   string
	// providerDir holds a prebuilt provider binary; empty means build one.
	providerDir string
}

const (
	providerSource = "rixlhq/netcup"
	providerBinary = "terraform-provider-netcup"
	cliConfigName  = "terraform.rc"
	dirPerm        = 0o755
	filePerm       = 0o600
)

var errExamplesFailed = errors.New("examples failed validation")

func main() {
	var cfg config
	flag.StringVar(&cfg.examplesDir, "examples", "examples", "directory containing the example configurations")
	flag.StringVar(&cfg.terraform, "terraform", "terraform", "terraform (or tofu) executable")
	flag.Parse()
	if err := run(context.Background(), cfg, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config, out io.Writer) error {
	dirs, err := exampleDirs(cfg.examplesDir)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "examplescheck-")
	if err != nil {
		return fmt.Errorf("create work directory: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(work); removeErr != nil {
			fmt.Fprintf(os.Stderr, "warn: remove %s: %v\n", work, removeErr)
		}
	}()

	if cfg.providerDir == "" {
		cfg.providerDir = filepath.Join(work, "provider")
		if err := buildProvider(ctx, cfg.providerDir); err != nil {
			return err
		}
	}
	runner, err := newRunner(ctx, cfg, work)
	if err != nil {
		return err
	}
	return runner.checkAll(ctx, dirs, out)
}

func buildProvider(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(dir, providerBinary), ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build provider: %w\n%s", err, output)
	}
	return nil
}

// writeCLIConfig points terraform at the built provider; dev_overrides make `init` unnecessary.
func writeCLIConfig(path, providerDir string) error {
	abs, err := filepath.Abs(providerDir)
	if err != nil {
		return fmt.Errorf("resolve provider directory: %w", err)
	}
	content := fmt.Sprintf("provider_installation {\n  dev_overrides {\n    %q = %q\n  }\n  direct {}\n}\n",
		providerSource, filepath.ToSlash(abs))
	if err := os.WriteFile(path, []byte(content), filePerm); err != nil {
		return fmt.Errorf("write CLI config: %w", err)
	}
	return nil
}

func indent(text string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n    ")
}
