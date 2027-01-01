// Package versionsync_test keeps tool versions that are declared in several files identical.
package versionsync_test

import (
	"os"
	"regexp"
	"testing"
)

const (
	miseFile = "../../mise.toml"
	ciFile   = "../../.github/workflows/ci.yml"
	goMod    = "../../go.mod"
	readme   = "../../README.md"
)

// version returns the single capture of pattern in the file.
func version(t *testing.T, path, pattern string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(string(raw), -1)
	if len(matches) != 1 {
		t.Fatalf("expected one match of %q in %s, found %d", pattern, path, len(matches))
	}
	return matches[0][1]
}

func TestToolVersionsMatch(t *testing.T) {
	t.Parallel()

	miseGo := `(?m)^go = "([^"]+)"`
	cases := []struct {
		name, path, pattern, wantPath, wantPattern string
	}{
		{
			"golangci-lint in CI", ciFile, `golangci-lint-action@[^\n]*\n\s*with:\n\s*version: v(\S+)`,
			miseFile, `(?m)^golangci-lint = "([^"]+)"`,
		},
		{"Go in go.mod", goMod, `(?m)^go (\S+)$`, miseFile, miseGo},
		{"minimum Go in README", readme, `\[Go\]\([^)]*\) >= ([0-9.]+)`, miseFile, miseGo},
		{"OpenTofu in CI", ciFile, `tofu_version: '([^']+)'`, miseFile, `(?m)^opentofu = "([^"]+)"`},
		{"tfplugindocs in CI", ciFile, `cmd/tfplugindocs@(v\S+)`, miseFile, `terraform-plugin-docs/cmd/tfplugindocs" = "([^"]+)"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, want := version(t, c.path, c.pattern), version(t, c.wantPath, c.wantPattern)
			if got != want {
				t.Errorf("%s: %s has %s, but %s has %s", c.name, c.path, got, c.wantPath, want)
			}
		})
	}
}
