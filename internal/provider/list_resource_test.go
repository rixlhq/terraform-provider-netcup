package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/list"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func registeredListResources(t *testing.T) map[string]list.ListResource {
	t.Helper()
	p, ok := provider.New("test")().(frameworkprovider.ProviderWithListResources)
	if !ok {
		t.Fatal("provider does not implement ProviderWithListResources")
	}
	out := make(map[string]list.ListResource)
	for _, factory := range p.ListResources(t.Context()) {
		l := factory()
		var meta frameworkresource.MetadataResponse
		l.Metadata(t.Context(), frameworkresource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		out[meta.TypeName] = l
	}
	return out
}

// A list resource must have the type name of a resource that can be imported.
func TestListConformance_belongsToImportableResource(t *testing.T) {
	t.Parallel()
	lists := registeredListResources(t)
	for _, r := range registeredResources(t) {
		if _, importable := r.resource.(frameworkresource.ResourceWithImportState); importable {
			delete(lists, r.name)
		}
	}
	for name := range lists {
		t.Errorf("list resource %s does not belong to an importable resource", name)
	}
}

// runQuery runs `terraform query` on a list block with the given body.
func runQuery(t *testing.T, config, typeName, body string, step resource.TestStep) {
	t.Helper()
	step.Query = true
	step.Config = config + fmt.Sprintf("\nlist %q \"test\" {\n  provider = netcup\n%s\n}\n", typeName, body)
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{step},
	})
}

func byIdentity(identity map[string]knownvalue.Check) queryfilter.QueryFilter {
	return queryfilter.ByResourceIdentity(identity)
}

// Every SCP list resource finds its objects, and with include_resource returns
// what an import would read.
func TestAccScpList_objects(t *testing.T) {
	const (
		key      = `{"id": 7, "name": "laptop", "key": "ssh-ed25519 AAAA", "createdAt": "2026-01-01T00:00:00Z"}`
		vlan     = `{"vlanId": 9, "name": "backend"}`
		policy   = `{"id": 5, "name": "web", "description": "", "rules": []}`
		ipv4     = `{"id": 3, "ip": "192.0.2.10", "server": {"id": 12345}}`
		ipv6     = `{"id": 4, "networkPrefix": "2001:db8::", "networkPrefixLength": 64, "server": {"id": 12345}}`
		snapshot = `{"name": "before-upgrade", "uuid": "snap-1", "description": "", "disks": ["vda"], "online": true, "state": "AVAILABLE"}`
		firewall = `{"copiedPolicies": [], "userPolicies": [{"id": 5, "name": "web"}], "ingressImplicitRule": "ACCEPT_ALL", "egressImplicitRule": "ACCEPT_ALL", "consistent": true, "active": true}`
		server   = `{"id": 12345, "name": "v1", "hostname": "host.example.com", "nickname": null, "serverLiveInfo": {"state": "RUNNING"}}`
	)
	config := newSCPReadMock(t, map[string]string{
		"/servers": "[" + server + "]", "/servers/12345": server,
		"/users/1/ssh-keys": "[" + key + "]", "/users/1/ssh-keys/7": key,
		"/users/1/vlans": "[" + vlan + "]", "/users/1/vlans/9": vlan,
		"/users/1/firewall-policies": "[" + policy + "]", "/users/1/firewall-policies/5": policy,
		"/users/1/failoverips/v4": "[" + ipv4 + "]", "/users/1/failoverips/v6": "[" + ipv6 + "]",
		"/servers/12345/snapshots": "[" + snapshot + "]", "/servers/12345/snapshots/before-upgrade": snapshot,
		"/servers/12345/interfaces": `[{"mac": "aa:bb:cc:dd:ee:ff"}]`, "/servers/12345/interfaces/aa:bb:cc:dd:ee:ff/firewall": firewall,
	})
	userID, serverID := knownvalue.Int64Exact(1), knownvalue.Int64Exact(12345)
	for _, tc := range []struct {
		typeName, parent, displayName string
		identity                      map[string]knownvalue.Check
		attribute                     string
		value                         knownvalue.Check
	}{
		{"scp_server", "", "host.example.com", map[string]knownvalue.Check{"server_id": serverID}, "name", knownvalue.StringExact("v1")},
		{"scp_server_snapshot", "server_id = 12345", "before-upgrade", map[string]knownvalue.Check{"server_id": serverID, "name": knownvalue.StringExact("before-upgrade")}, "uuid", knownvalue.StringExact("snap-1")},
		{"scp_server_interface_firewall", "server_id = 12345", "aa:bb:cc:dd:ee:ff", map[string]knownvalue.Check{"server_id": serverID, "mac": knownvalue.StringExact("aa:bb:cc:dd:ee:ff")}, "active", knownvalue.Bool(true)},
		{"scp_user_firewall_policy", "user_id = 1", "web", map[string]knownvalue.Check{attrUserID: userID, "id": knownvalue.Int64Exact(5)}, "name", knownvalue.StringExact("web")},
		{"scp_user_ssh_key", "user_id = 1", "laptop", map[string]knownvalue.Check{attrUserID: userID, "id": knownvalue.Int64Exact(7)}, "key", knownvalue.StringExact("ssh-ed25519 AAAA")},
		{"scp_user_vlan", "user_id = 1", "backend", map[string]knownvalue.Check{attrUserID: userID, attrVlanID: knownvalue.Int64Exact(9)}, "name", knownvalue.StringExact("backend")},
		{"scp_failover_ip_v4", "user_id = 1", "192.0.2.10", map[string]knownvalue.Check{attrUserID: userID, "failover_ip_id": knownvalue.Int64Exact(3)}, "ip", knownvalue.StringExact("192.0.2.10")},
		{"scp_failover_ip_v6", "user_id = 1", "2001:db8::", map[string]knownvalue.Check{attrUserID: userID, "failover_ip_id": knownvalue.Int64Exact(4)}, "network_prefix", knownvalue.StringExact("2001:db8::")},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			typeName := testProviderType + "_" + tc.typeName
			body := "  include_resource = true\n"
			if tc.parent != "" {
				body += "  config {\n    " + tc.parent + "\n  }\n"
			}
			address := typeName + ".test"
			runQuery(t, config, typeName, body, resource.TestStep{QueryResultChecks: []querycheck.QueryResultCheck{
				querycheck.ExpectLength(address, 1),
				querycheck.ExpectIdentity(address, tc.identity),
				querycheck.ExpectResourceDisplayName(address, byIdentity(tc.identity), knownvalue.StringExact(tc.displayName)),
				querycheck.ExpectResourceKnownValues(address, byIdentity(tc.identity), []querycheck.KnownValueCheck{{Path: tfjsonpath.New(tc.attribute), KnownValue: tc.value}}),
			}})
		})
	}
}

// pagedServers serves count servers in pages and records the requested queries.
type pagedServers struct {
	mu      sync.Mutex
	queries []string
}

func newPagedServers(t *testing.T, count int) (*pagedServers, string) {
	t.Helper()
	mock := &pagedServers{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mock.mu.Lock()
		defer mock.mu.Unlock()
		mock.queries = append(mock.queries, r.URL.RawQuery)
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		page := make([]map[string]any, 0, limit)
		for id := offset + 1; id <= min(offset+limit, count); id++ {
			page = append(page, map[string]any{"id": id, "name": fmt.Sprintf("v%d", id)})
		}
		if err := json.NewEncoder(w).Encode(page); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return mock, fmt.Sprintf("provider \"netcup\" {\n  scp_access_token = \"mock-token\"\n  scp_base_url = %q\n}\n", server.URL)
}

func TestAccScpList_paging(t *testing.T) {
	const address = "netcup_scp_server.test"
	for _, tc := range []struct {
		name, body string
		results    int
		lastQuery  string
	}{
		{"all pages", "  limit = 1000", 450, "limit=200&offset=400"},
		{"stops at the limit", "  limit = 250", 250, "limit=200&offset=200"},
		{"filters", "  config {\n    q = \"web server\"\n  }", 100, "limit=200&offset=0&q=web+server"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, config := newPagedServers(t, 450)
			runQuery(t, config, "netcup_scp_server", tc.body, resource.TestStep{QueryResultChecks: []querycheck.QueryResultCheck{querycheck.ExpectLength(address, tc.results)}})
			mock.mu.Lock()
			defer mock.mu.Unlock()
			if last := mock.queries[len(mock.queries)-1]; last != tc.lastQuery {
				t.Errorf("last query = %q, want %q", last, tc.lastQuery)
			}
		})
	}
}

func TestAccScpList_apiErrors(t *testing.T) {
	config := newSCPReadMock(t, map[string]string{"/users/1/vlans": `{"unexpected": "object"}`, "/users/2/vlans": `[{"name": "no id"}]`})
	for _, tc := range []struct{ userID, pattern string }{
		{"1", "expected a list"},
		{"2", "list entry without"},
		{"3", "404"},
	} {
		runQuery(t, config, "netcup_scp_user_vlan", "  config {\n    user_id = "+tc.userID+"\n  }", resource.TestStep{ExpectError: regexp.MustCompile(tc.pattern)})
	}
}

func TestAccCloudDNSRecordList(t *testing.T) {
	mock := newCloudDNSMock(t)
	record := func(id, name, typ, rdata string) map[string]any {
		return map[string]any{cloudDNSIdentifier: id, "name": name, "type": typ, "rdata": rdata, "ttl": 300, "immutable": false}
	}
	noTTL := record("no-ttl", "default", "A", "192.0.2.3")
	noTTL["ttl"] = nil
	mock.records = append(mock.records, record("a", "www", "A", "192.0.2.1"), record("b", "0/25", "NS", "ns.example.com."), record("soa", "@", "SOA", "ns.example.com."), noTTL)
	server := httptest.NewServer(mock)
	defer server.Close()
	config := fmt.Sprintf("provider \"netcup\" {\n  clouddns_api_key = \"cloud-key\"\n  clouddns_base_url = %q\n}\n", server.URL)
	identity := map[string]knownvalue.Check{
		"domain_id": knownvalue.Int64Exact(42), "name": knownvalue.StringExact("www"), "type": knownvalue.StringExact("A"), "rdata": knownvalue.StringExact("192.0.2.1"),
	}
	const (
		typeName = "netcup_clouddns_record"
		address  = typeName + ".test"
		domain   = "  config {\n    domain_id = 42\n  }\n"
	)
	runQuery(t, config, typeName, domain+"  include_resource = true", resource.TestStep{QueryResultChecks: []querycheck.QueryResultCheck{
		querycheck.ExpectLength(address, 2),
		querycheck.ExpectResourceDisplayName(address, byIdentity(identity), knownvalue.StringExact("www A 192.0.2.1")),
		querycheck.ExpectResourceKnownValues(address, byIdentity(identity), []querycheck.KnownValueCheck{{Path: tfjsonpath.New("ttl"), KnownValue: knownvalue.Int64Exact(300)}}),
	}})
	runQuery(t, config, typeName, domain+"  limit = 1", resource.TestStep{QueryResultChecks: []querycheck.QueryResultCheck{querycheck.ExpectLength(address, 1)}})
	mock.set(func(m *cloudDNSMock) { m.domainGone = true })()
	runQuery(t, config, typeName, domain, resource.TestStep{ExpectError: regexp.MustCompile("CloudDNS Read Error")})
}

// Configuring only one of the two APIs must give an error for the other one.
func TestAccList_missingCredentials(t *testing.T) {
	for _, tc := range []struct{ config, typeName, body, pattern string }{
		{`provider "netcup" { clouddns_api_key = "cloud-key" }`, "netcup_scp_server", "", "SCP"},
		{`provider "netcup" { scp_access_token = "token" }`, "netcup_clouddns_record", "  config {\n    domain_id = 42\n  }", "CloudDNS"},
	} {
		runQuery(t, tc.config, tc.typeName, tc.body, resource.TestStep{ExpectError: regexp.MustCompile("Missing " + tc.pattern)})
	}
}
