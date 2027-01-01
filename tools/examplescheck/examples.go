package main

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	tfExt = ".tf"
	// queryExt marks files with list blocks for `terraform query`.
	queryExt = ".tfquery.hcl"
	// scaffoldName is the file added to a copied example to make a snippet a complete module.
	scaffoldName = "zz_examplescheck.tf"
)

var (
	variableRefRe     = regexp.MustCompile(`\bvar\.([A-Za-z_][A-Za-z0-9_-]*)`)
	variableDeclRe    = regexp.MustCompile(`(?m)^\s*variable\s+"([^"]+)"`)
	requiredProvsRe   = regexp.MustCompile(`(?m)^\s*required_providers\b`)
	requiredVersionRe = regexp.MustCompile(`(?m)^\s*required_version\s*=\s*"[^"]*?(?:>=|~>)\s*([0-9.]+)`)
)

func isSource(name string) bool {
	return filepath.Ext(name) == tfExt || strings.HasSuffix(name, queryExt)
}

// exampleDirs returns every directory below root that holds Terraform files.
func exampleDirs(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && isSource(path) && !slices.Contains(dirs, filepath.Dir(path)) {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no Terraform files found below %s", root)
	}
	slices.Sort(dirs)
	return dirs, nil
}

// readSources returns the contents of the Terraform files in dir keyed by file name.
func readSources(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	sources := make(map[string]string, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isSource(entry.Name()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read example: %w", err)
		}
		sources[entry.Name()] = string(raw)
	}
	return sources, nil
}

// scaffold declares what a documentation snippet leaves out: the provider source and its variables.
func scaffold(sources map[string]string) string {
	var all strings.Builder
	for _, content := range sources {
		all.WriteString(content + "\n")
	}
	joined := all.String()

	var b strings.Builder
	if !requiredProvsRe.MatchString(joined) {
		fmt.Fprintf(&b, "terraform {\n  required_providers {\n    netcup = {\n      source = %q\n    }\n  }\n}\n", providerSource)
	}
	declared := captures(variableDeclRe, joined)
	for _, name := range captures(variableRefRe, joined) {
		if !slices.Contains(declared, name) {
			fmt.Fprintf(&b, "variable %q {}\n", name)
		}
	}
	return b.String()
}

func captures(re *regexp.Regexp, text string) []string {
	matches := re.FindAllStringSubmatch(text, -1)
	found := make([]string, 0, len(matches))
	for _, match := range matches {
		found = append(found, match[1])
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func prepare(dir string, sources map[string]string) error {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	files := map[string]string{scaffoldName: scaffold(sources)}
	maps.Copy(files, sources)
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), filePerm); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}
