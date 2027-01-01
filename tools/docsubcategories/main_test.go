package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestActionSubcategory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	doc := filepath.Join(root, dirActions, "scp_server_action.md")
	writeTestFile(t, doc, "---\nsubcategory: \"\"\n---\nbody\n")
	writeTestFile(t, filepath.Join(root, dirActions, "unknown.md"), "---\n---\n")

	res, err := applySubcategories(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.missing) != 1 || res.missing[0] != "actions/unknown.md" {
		t.Errorf("missing = %v", res.missing)
	}
	updated, err := os.ReadFile(filepath.Clean(doc))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), `subcategory: "SCP Servers"`) {
		t.Errorf("subcategory not applied: %s", updated)
	}
}

func TestActionExampleChecks(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTestFile(t, filepath.Join(docsDir, dirActions, "scp_server_action.md"), "# no example\n")

	var res result
	if err := runDocChecks(docsDir, &res); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`missing "## Example Usage" in docs/actions/scp_server_action.md`,
		"missing example file examples/actions/netcup_scp_server_action/action.tf",
	}
	if strings.Join(res.issues, "\n") != strings.Join(want, "\n") {
		t.Errorf("issues = %q, want %q", res.issues, want)
	}
}
