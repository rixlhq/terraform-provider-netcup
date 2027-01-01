package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	dirEphemeralResources = "ephemeral-resources"
	dirFunctions          = "functions"
	examplesDir           = "examples"
	providerPrefix        = "netcup_"
	readmeFile            = "README.md"
	headingExampleUsage   = "## Example Usage"
	headingImport         = "## Import"
)

var markdownLinkRe = regexp.MustCompile(`\[[^\]]+\]\(([^)#]+)(?:#[^)]+)?\)`)

func runDocChecks(docsRoot string, res *result) error {
	for _, category := range []string{dirResources, dirDataSources, dirEphemeralResources, dirFunctions, dirActions, dirListResources} {
		if err := checkCategoryDocs(docsRoot, category, res); err != nil {
			return err
		}
	}
	return checkRelativeLinks(docsRoot, res)
}

func checkCategoryDocs(docsRoot, category string, res *result) error {
	catDir := filepath.Join(docsRoot, category)
	entries, err := os.ReadDir(catDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", catDir, err)
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		if err := checkDocFile(catDir, category, entry.Name(), res); err != nil {
			return err
		}
	}
	return nil
}

func checkDocFile(catDir, category, name string, res *result) error {
	path := filepath.Join(catDir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	content := string(raw)
	rel := category + "/" + name

	if !strings.Contains(content, headingExampleUsage) {
		res.issues = append(res.issues, fmt.Sprintf("missing %q in docs/%s", headingExampleUsage, rel))
	}
	if category == dirResources && !strings.Contains(content, headingImport) {
		res.issues = append(res.issues, fmt.Sprintf("missing %q in docs/%s", headingImport, rel))
	}

	if category == dirResources {
		checkIdentityExample(strings.TrimSuffix(name, ".md"), res)
	}
	checkExampleFile(category, strings.TrimSuffix(name, ".md"), res)
	return nil
}

// checkIdentityExample requires an import by identity next to every import
// command, because the docs only show the identity of a resource with one.
func checkIdentityExample(stem string, res *result) {
	dir := filepath.Join(examplesDir, dirResources, providerPrefix+stem)
	if _, err := os.Stat(filepath.Join(dir, "import.sh")); err != nil {
		return
	}
	example := filepath.Join(dir, "import-by-identity.tf")
	if _, err := os.Stat(example); err != nil {
		res.issues = append(res.issues, "missing example file "+filepath.ToSlash(example))
	}
}

func checkExampleFile(category, stem string, res *result) {
	var relExample string
	switch category {
	case dirResources:
		relExample = filepath.Join(examplesDir, category, providerPrefix+stem, "resource.tf")
	case dirDataSources:
		relExample = filepath.Join(examplesDir, category, providerPrefix+stem, "data-source.tf")
	case dirActions:
		relExample = filepath.Join(examplesDir, category, providerPrefix+stem, "action.tf")
	case dirListResources:
		relExample = filepath.Join(examplesDir, category, providerPrefix+stem, "list-resource.tfquery.hcl")
	default:
		return
	}
	if _, err := os.Stat(relExample); err != nil {
		res.issues = append(res.issues, "missing example file "+filepath.ToSlash(relExample))
	}
}

func checkRelativeLinks(docsRoot string, res *result) error {
	files := []string{readmeFile}
	if err := filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return nil
	}); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("walk %s: %w", docsRoot, err)
	}

	sort.Strings(files)
	for _, file := range files {
		if err := checkFileLinks(file, res); err != nil {
			return err
		}
	}
	return nil
}

func checkFileLinks(file string, res *result) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		if file == readmeFile && os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", file, err)
	}

	for _, match := range markdownLinkRe.FindAllStringSubmatch(string(raw), -1) {
		target := strings.TrimSpace(match[1])
		if target == "" || strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		resolved := filepath.Clean(filepath.Join(filepath.Dir(file), target))
		if _, err := os.Stat(resolved); err != nil {
			res.issues = append(res.issues, fmt.Sprintf("broken link in %s -> %s", filepath.ToSlash(file), target))
		}
	}
	return nil
}
