package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeTerraform rejects any module containing the word "broken".
const fakeTerraform = `#!/bin/sh
if [ "$1" = version ]; then echo '{"terraform_version":"1.9.0"}'; exit 0; fi
if grep -q broken ./*.tf; then echo "Error: this is broken"; exit 1; fi
`

func writeTestFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
}

func TestRunReportsEveryFailureAndSkips(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}
	root := t.TempDir()
	terraform := filepath.Join(root, "terraform")
	writeTestFile(t, terraform, fakeTerraform, 0o700)
	examples := filepath.Join(root, "examples")
	for name, content := range map[string]string{
		"a_broken": "# broken",
		"b_ok":     "",
		"c_broken": "# broken",
		"d_newer":  "terraform {\n  required_version = \">= 1.10\"\n}\n",
	} {
		writeTestFile(t, filepath.Join(examples, name, "main.tf"), content, filePerm)
	}

	writeTestFile(t, filepath.Join(examples, "e_query", "list.tfquery.hcl"), "", filePerm)

	out := &strings.Builder{}
	err := run(context.Background(), config{examplesDir: examples, terraform: terraform, providerDir: root}, out)
	if !errors.Is(err, errExamplesFailed) {
		t.Fatalf("expected failure, got %v", err)
	}
	for _, want := range []string{
		"a_broken", "c_broken", "Error: this is broken", "ok   ",
		"requires Terraform >= 1.10.0, found 1.9.0", "requires Terraform >= 1.14.0", "5 example(s): 1 ok, 2 failed, 2 skipped",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestScaffold(t *testing.T) {
	t.Parallel()

	got := scaffold(map[string]string{"main.tf": "x = var.b\ny = var.a\nz = var.a\nvariable \"b\" {}\n"})
	for _, want := range []string{`source = "rixlhq/netcup"`, `variable "a" {}`} {
		if strings.Count(got, want) != 1 {
			t.Errorf("expected %q once in:\n%s", want, got)
		}
	}
	if strings.Contains(got, `variable "b"`) {
		t.Errorf("declared variable was redeclared:\n%s", got)
	}
	complete := scaffold(map[string]string{"main.tf": "terraform {\n  required_providers {\n  }\n}\n"})
	if complete != "" {
		t.Errorf("expected no scaffold, got:\n%s", complete)
	}
}

func TestVersions(t *testing.T) {
	t.Parallel()

	older, err := parseVersion("1.9.5")
	if err != nil {
		t.Fatal(err)
	}
	newer, err := parseVersion("1.10.0-beta1")
	if err != nil {
		t.Fatal(err)
	}
	if !older.less(newer) || newer.less(older) || older.less(older) {
		t.Fatalf("unexpected ordering of %s and %s", older, newer)
	}
	if _, err := parseVersion("1.x"); err == nil {
		t.Fatal("expected an error for a malformed version")
	}
}
