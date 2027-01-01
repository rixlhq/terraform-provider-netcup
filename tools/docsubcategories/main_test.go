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

func TestExampleChecks(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTestFile(t, filepath.Join(docsDir, dirListResources, "scp_server.md"), "## Example Usage\n")
	writeTestFile(t, filepath.Join(docsDir, dirActions, "scp_server_action.md"), "# no example\n")

	var res result
	if err := runDocChecks(docsDir, &res); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`missing "## Example Usage" in docs/actions/scp_server_action.md`,
		"missing example file examples/actions/netcup_scp_server_action/action.tf",
		"missing example file examples/list-resources/netcup_scp_server/list-resource.tfquery.hcl",
	}
	if strings.Join(res.issues, "\n") != strings.Join(want, "\n") {
		t.Errorf("issues = %q, want %q", res.issues, want)
	}
}

func TestIdentityExampleCheck(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTestFile(t, filepath.Join(docsDir, dirResources, "scp_server.md"), "## Example Usage\n## Import\n")
	dir := filepath.Join(examplesDir, dirResources, "netcup_scp_server")
	writeTestFile(t, filepath.Join(dir, "resource.tf"), "")
	writeTestFile(t, filepath.Join(dir, "import.sh"), "")

	var res result
	if err := runDocChecks(docsDir, &res); err != nil {
		t.Fatal(err)
	}
	want := "missing example file examples/resources/netcup_scp_server/import-by-identity.tf"
	if len(res.issues) != 1 || res.issues[0] != want {
		t.Errorf("issues = %q, want %q", res.issues, want)
	}
}
