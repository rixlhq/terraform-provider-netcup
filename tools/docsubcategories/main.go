// Command docsubcategories applies Terraform Registry subcategory frontmatter to generated docs.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	categoryCloudDNS   = "CloudDNS"
	categoryServers    = "SCP Servers"
	categoryNetworking = "SCP Networking & rDNS"
	categoryFirewall   = "SCP Firewall"
	categoryStorage    = "SCP Storage & Images"
	categoryUser       = "SCP User & Access"
	categoryTasks      = "SCP Tasks & Status"

	docsDir            = "docs"
	frontmatterSep     = "---\n"
	dirResources       = "resources"
	dirDataSources     = "data-sources"
	dirActions         = "actions"
	dirListResources   = "list-resources"
	minFrontmatterPart = 3
)

var (
	subcategoryRe = regexp.MustCompile(`(?m)^subcategory:\s*".*"$`)

	subcategories = map[string]map[string]string{
		dirActions: {
			"scp_server_action": categoryServers,
		},
		dirListResources: {
			"clouddns_record":               categoryCloudDNS,
			"scp_server":                    categoryServers,
			"scp_failover_ip_v4":            categoryNetworking,
			"scp_failover_ip_v6":            categoryNetworking,
			"scp_user_vlan":                 categoryNetworking,
			"scp_user_firewall_policy":      categoryFirewall,
			"scp_server_interface_firewall": categoryFirewall,
			"scp_server_snapshot":           categoryStorage,
			"scp_user_ssh_key":              categoryUser,
		},
		dirResources: {
			"clouddns_acme_challenge":       categoryCloudDNS,
			"clouddns_record":               categoryCloudDNS,
			"scp_server":                    categoryServers,
			"scp_server_action":             categoryServers,
			"scp_rdns":                      categoryNetworking,
			"scp_server_interface":          categoryNetworking,
			"scp_failover_ip_v4":            categoryNetworking,
			"scp_failover_ip_v6":            categoryNetworking,
			"scp_user_vlan":                 categoryNetworking,
			"scp_user_firewall_policy":      categoryFirewall,
			"scp_server_interface_firewall": categoryFirewall,
			"scp_server_snapshot":           categoryStorage,
			"scp_user_image_upload":         categoryStorage,
			"scp_user_iso_upload":           categoryStorage,
			"scp_user":                      categoryUser,
			"scp_user_ssh_key":              categoryUser,
			"scp_task_action":               categoryTasks,
		},
		dirDataSources: {
			"clouddns_domain":                   categoryCloudDNS,
			"clouddns_record_types":             categoryCloudDNS,
			"clouddns_domains":                  categoryCloudDNS,
			"clouddns_records":                  categoryCloudDNS,
			"scp_server":                        categoryServers,
			"scp_servers":                       categoryServers,
			"scp_server_metrics":                categoryServers,
			"scp_server_logs":                   categoryServers,
			"scp_server_guest_agent":            categoryServers,
			"scp_server_guest_agent_status":     categoryServers,
			"scp_server_gpu_driver":             categoryServers,
			"scp_server_rescuesystem":           categoryServers,
			"scp_rdns_ipv4":                     categoryNetworking,
			"scp_rdns_ipv6":                     categoryNetworking,
			"scp_server_interface":              categoryNetworking,
			"scp_server_interfaces":             categoryNetworking,
			"scp_user_failoverips_v4":           categoryNetworking,
			"scp_user_failoverips_v6":           categoryNetworking,
			"scp_user_vlan":                     categoryNetworking,
			"scp_user_vlans":                    categoryNetworking,
			"scp_vlan":                          categoryNetworking,
			"scp_user_firewall_policy":          categoryFirewall,
			"scp_user_firewall_policies":        categoryFirewall,
			"scp_server_snapshot":               categoryStorage,
			"scp_server_snapshots":              categoryStorage,
			"scp_server_disk":                   categoryStorage,
			"scp_server_disks":                  categoryStorage,
			"scp_server_disk_supported_drivers": categoryStorage,
			"scp_server_imageflavours":          categoryStorage,
			"scp_server_iso":                    categoryStorage,
			"scp_server_isoimages":              categoryStorage,
			"scp_user_image":                    categoryStorage,
			"scp_user_image_part":               categoryStorage,
			"scp_user_images":                   categoryStorage,
			"scp_user_iso":                      categoryStorage,
			"scp_user_iso_part":                 categoryStorage,
			"scp_user_isos":                     categoryStorage,
			"scp_user":                          categoryUser,
			"scp_user_ssh_keys":                 categoryUser,
			"scp_user_logs":                     categoryUser,
			"scp_task":                          categoryTasks,
			"scp_tasks":                         categoryTasks,
		},
	}
)

type result struct {
	missing   []string
	outOfDate []string
	issues    []string
	updated   int
}

func main() {
	checkOnly := flag.Bool("check", false, "exit non-zero if any doc file is unmapped, outdated, or missing examples/imports/links")
	root := flag.String("docs-dir", docsDir, "path to generated docs directory")
	flag.Parse()

	res, err := applySubcategories(*root, *checkOnly)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if *checkOnly {
		if err := runDocChecks(*root, &res); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}
	reportAndExit(res)
}

func reportAndExit(res result) {
	failed := false
	if len(res.missing) > 0 {
		fmt.Fprintf(os.Stderr, "Unmapped doc files (add to subcategories): %s\n", strings.Join(res.missing, ", "))
		failed = true
	}
	if len(res.outOfDate) > 0 {
		fmt.Fprintf(os.Stderr, "Docs with outdated subcategory: %s\n", strings.Join(res.outOfDate, ", "))
		failed = true
	}
	for _, issue := range res.issues {
		fmt.Fprintf(os.Stderr, "Doc check failed: %s\n", issue)
		failed = true
	}
	if failed {
		os.Exit(1)
	}
	if _, err := fmt.Fprintf(os.Stdout, "Updated subcategory frontmatter in %d doc file(s).\n", res.updated); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func applySubcategories(root string, checkOnly bool) (result, error) {
	var res result
	for _, category := range []string{dirResources, dirDataSources, dirActions, dirListResources} {
		if err := processCategory(root, category, checkOnly, &res); err != nil {
			return res, err
		}
	}
	return res, nil
}

func processCategory(root, category string, checkOnly bool, res *result) error {
	catDir := filepath.Join(root, category)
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
		if err := processFile(catDir, category, entry.Name(), checkOnly, res); err != nil {
			return err
		}
	}
	return nil
}

func processFile(catDir, category, name string, checkOnly bool, res *result) error {
	stem := strings.TrimSuffix(name, ".md")
	subcategory, ok := subcategories[category][stem]
	if !ok {
		res.missing = append(res.missing, category+"/"+name)
		return nil
	}

	path := filepath.Join(catDir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	updated, changed := rewriteSubcategory(string(raw), subcategory)
	if !changed {
		return nil
	}
	if checkOnly {
		res.outOfDate = append(res.outOfDate, category+"/"+name)
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	res.updated++
	return nil
}

func rewriteSubcategory(content, subcategory string) (string, bool) {
	if !strings.HasPrefix(content, frontmatterSep) {
		return content, false
	}
	parts := strings.SplitN(content, frontmatterSep, minFrontmatterPart)
	if len(parts) < minFrontmatterPart {
		return content, false
	}

	frontmatter, body := parts[1], parts[2]
	desired := fmt.Sprintf("subcategory: %q", subcategory)

	var newFM string
	if subcategoryRe.MatchString(frontmatter) {
		newFM = subcategoryRe.ReplaceAllString(frontmatter, desired)
	} else {
		newFM = strings.TrimRight(frontmatter, "\n") + "\n" + desired + "\n"
	}
	if newFM == frontmatter {
		return content, false
	}
	return frontmatterSep + newFM + frontmatterSep + body, true
}
