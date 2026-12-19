#!/usr/bin/env python3
"""Apply Terraform Registry subcategory frontmatter to generated provider docs."""

from __future__ import annotations

import re
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
DOCS_DIR = REPO_ROOT / "docs"

SUBCATEGORIES: dict[tuple[str, str], str] = {
    # Resources
    ("resources", "clouddns_record"): "CloudDNS",
    ("resources", "scp_server"): "SCP Servers",
    ("resources", "scp_server_action"): "SCP Servers",
    ("resources", "scp_rdns"): "SCP Networking & rDNS",
    ("resources", "scp_server_interface"): "SCP Networking & rDNS",
    ("resources", "scp_failover_ip_v4"): "SCP Networking & rDNS",
    ("resources", "scp_failover_ip_v6"): "SCP Networking & rDNS",
    ("resources", "scp_user_vlan"): "SCP Networking & rDNS",
    ("resources", "scp_user_firewall_policy"): "SCP Firewall",
    ("resources", "scp_server_interface_firewall"): "SCP Firewall",
    ("resources", "scp_server_snapshot"): "SCP Storage & Images",
    ("resources", "scp_user"): "SCP User & Access",
    ("resources", "scp_user_ssh_key"): "SCP User & Access",
    ("resources", "scp_task_action"): "SCP Tasks & Status",
    # Data sources
    ("data-sources", "clouddns_domains"): "CloudDNS",
    ("data-sources", "clouddns_records"): "CloudDNS",
    ("data-sources", "scp_server"): "SCP Servers",
    ("data-sources", "scp_servers"): "SCP Servers",
    ("data-sources", "scp_server_metrics"): "SCP Servers",
    ("data-sources", "scp_server_logs"): "SCP Servers",
    ("data-sources", "scp_server_guest_agent"): "SCP Servers",
    ("data-sources", "scp_server_guest_agent_status"): "SCP Servers",
    ("data-sources", "scp_server_gpu_driver"): "SCP Servers",
    ("data-sources", "scp_server_rescuesystem"): "SCP Servers",
    ("data-sources", "scp_rdns_ipv4"): "SCP Networking & rDNS",
    ("data-sources", "scp_rdns_ipv6"): "SCP Networking & rDNS",
    ("data-sources", "scp_server_interface"): "SCP Networking & rDNS",
    ("data-sources", "scp_server_interfaces"): "SCP Networking & rDNS",
    ("data-sources", "scp_user_failoverips_v4"): "SCP Networking & rDNS",
    ("data-sources", "scp_user_failoverips_v6"): "SCP Networking & rDNS",
    ("data-sources", "scp_user_vlan"): "SCP Networking & rDNS",
    ("data-sources", "scp_user_vlans"): "SCP Networking & rDNS",
    ("data-sources", "scp_vlan"): "SCP Networking & rDNS",
    ("data-sources", "scp_user_firewall_policy"): "SCP Firewall",
    ("data-sources", "scp_user_firewall_policies"): "SCP Firewall",
    ("data-sources", "scp_server_snapshot"): "SCP Storage & Images",
    ("data-sources", "scp_server_snapshots"): "SCP Storage & Images",
    ("data-sources", "scp_server_disk"): "SCP Storage & Images",
    ("data-sources", "scp_server_disks"): "SCP Storage & Images",
    ("data-sources", "scp_server_disk_supported_drivers"): "SCP Storage & Images",
    ("data-sources", "scp_server_imageflavours"): "SCP Storage & Images",
    ("data-sources", "scp_server_iso"): "SCP Storage & Images",
    ("data-sources", "scp_server_isoimages"): "SCP Storage & Images",
    ("data-sources", "scp_user_image"): "SCP Storage & Images",
    ("data-sources", "scp_user_image_part"): "SCP Storage & Images",
    ("data-sources", "scp_user_images"): "SCP Storage & Images",
    ("data-sources", "scp_user_iso"): "SCP Storage & Images",
    ("data-sources", "scp_user_iso_part"): "SCP Storage & Images",
    ("data-sources", "scp_user_isos"): "SCP Storage & Images",
    ("data-sources", "scp_user"): "SCP User & Access",
    ("data-sources", "scp_user_ssh_keys"): "SCP User & Access",
    ("data-sources", "scp_user_logs"): "SCP User & Access",
    ("data-sources", "scp_task"): "SCP Tasks & Status",
    ("data-sources", "scp_tasks"): "SCP Tasks & Status",
    ("data-sources", "scp_maintenance"): "SCP Tasks & Status",
}

SUBCATEGORY_RE = re.compile(r'^subcategory:\s*".*"$', re.MULTILINE)


def apply_subcategories(check_only: bool = False) -> int:
    missing: list[str] = []
    out_of_date: list[str] = []
    updated = 0

    for category in ("resources", "data-sources"):
        cat_dir = DOCS_DIR / category
        if not cat_dir.is_dir():
            continue
        for md_file in sorted(cat_dir.glob("*.md")):
            key = (category, md_file.stem)
            subcategory = SUBCATEGORIES.get(key)
            if not subcategory:
                missing.append(f"{category}/{md_file.name}")
                continue

            content = md_file.read_text()
            if not content.startswith("---\n"):
                continue
            parts = content.split("---\n", 2)
            if len(parts) < 3:
                continue
            frontmatter, body = parts[1], parts[2]
            desired = f'subcategory: "{subcategory}"'

            if SUBCATEGORY_RE.search(frontmatter):
                new_fm = SUBCATEGORY_RE.sub(desired, frontmatter, count=1)
            else:
                new_fm = frontmatter.rstrip("\n") + "\n" + desired + "\n"

            if new_fm != frontmatter:
                if check_only:
                    out_of_date.append(f"{category}/{md_file.name}")
                else:
                    md_file.write_text(f"---\n{new_fm}---\n{body}")
                    updated += 1

    if missing:
        print("Unmapped doc files (add to SUBCATEGORIES):", ", ".join(missing), file=sys.stderr)
        return 1
    if out_of_date:
        print("Docs with outdated subcategory:", ", ".join(out_of_date), file=sys.stderr)
        return 1

    print(f"Updated subcategory frontmatter in {updated} doc file(s).")
    return 0


if __name__ == "__main__":
    raise SystemExit(apply_subcategories(check_only="--check" in sys.argv[1:]))
