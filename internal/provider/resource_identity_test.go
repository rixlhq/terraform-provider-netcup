package provider_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Import blocks with identity need one.
func TestResourceConformance_importableResourcesHaveIdentity(t *testing.T) {
	t.Parallel()
	for _, r := range registeredResources(t) {
		_, importable := r.resource.(frameworkresource.ResourceWithImportState)
		withIdentity, ok := r.resource.(frameworkresource.ResourceWithIdentity)
		if !importable {
			continue
		}
		if !ok {
			t.Errorf("%s can be imported but has no identity", r.name)
			continue
		}
		var resp frameworkresource.IdentitySchemaResponse
		withIdentity.IdentitySchema(t.Context(), frameworkresource.IdentitySchemaRequest{}, &resp)
		if len(resp.IdentitySchema.Attributes) == 0 {
			t.Errorf("%s: identity has no attributes", r.name)
		}
		for name, attr := range resp.IdentitySchema.Attributes {
			if attr.GetDescription() == "" {
				t.Errorf("%s: identity attribute %q has no description", r.name, name)
			}
			if !attr.GetType().Equal(r.schema.Attributes[name].GetType()) {
				t.Errorf("%s: identity attribute %q does not have the type of the resource attribute", r.name, name)
			}
		}
	}
}

// expectIdentity requires the identity in state, and that an import block with
// this identity gives the same resource.
func expectIdentity(t *testing.T, address, config string, identity map[string]knownvalue.Check, more ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: append([]resource.TestStep{
			{Config: config, ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectIdentity(address, identity)}},
			{ResourceName: address, ImportState: true, ImportStateKind: resource.ImportBlockWithResourceIdentity},
		}, more...),
	})
}

func TestAccIdentity_scp(t *testing.T) {
	config := newSCPReadMock(t, map[string]string{
		"/servers/12345":         `{"id": 12345, "name": "v1", "hostname": "host.example.com", "serverLiveInfo": {"state": "RUNNING"}}`,
		"/users/1/vlans/9":       `{"vlanId": 9, "name": "backend"}`,
		"/rdns/ipv6":             `{}`,
		"/rdns/ipv6/2001:db8::1": `{"ip": "2001:db8::1", "rdns": "host.example.com"}`,
	})
	for _, tc := range []struct {
		typeName, body string
		identity       map[string]knownvalue.Check
	}{
		{"netcup_scp_server", "server_id = 12345\nhostname = \"host.example.com\"", map[string]knownvalue.Check{"server_id": knownvalue.Int64Exact(12345)}},
		{"netcup_scp_user_vlan", "user_id = 1\nvlan_id = 9\nname = \"backend\"", map[string]knownvalue.Check{attrUserID: knownvalue.Int64Exact(1), attrVlanID: knownvalue.Int64Exact(9)}},
		{"netcup_scp_rdns", "ip = \"2001:db8::1\"\nip_version = \"ipv6\"\nrdns = \"host.example.com\"", map[string]knownvalue.Check{"ip_version": knownvalue.StringExact("ipv6"), "ip": knownvalue.StringExact("2001:db8::1")}},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			expectIdentity(t, tc.typeName+".test", config+fmt.Sprintf("resource %q \"test\" {\n%s\n}\n", tc.typeName, tc.body), tc.identity)
		})
	}
}

// The content of a record is its identity, which therefore changes in place. A
// name with a slash, as in RFC 2317 delegations, only works by identity.
func TestAccIdentity_cloudDNSRecord(t *testing.T) {
	server := httptest.NewServer(newCloudDNSMock(t))
	defer server.Close()
	const address = "netcup_clouddns_record.test"
	config := fmt.Sprintf(`
provider "netcup" {
  clouddns_api_key  = "cloud-key"
  clouddns_base_url = %q
}
resource "netcup_clouddns_record" "test" {
  domain_id = 42
  name      = "0/25"
  type      = "NS"
  rdata     = "ns1.example.com."
  ttl       = 300
}
`, server.URL)
	identity := func(rdata string) map[string]knownvalue.Check {
		return map[string]knownvalue.Check{
			"domain_id": knownvalue.Int64Exact(42), "name": knownvalue.StringExact("0/25"), "type": knownvalue.StringExact("NS"), "rdata": knownvalue.StringExact(rdata),
		}
	}
	expectIdentity(t, address, config, identity("ns1.example.com."),
		resource.TestStep{Config: strings.Replace(config, "ns1.", "ns2.", 1), ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectIdentity(address, identity("ns2.example.com."))}},
		resource.TestStep{ResourceName: address, ImportState: true, ImportStateKind: resource.ImportBlockWithResourceIdentity},
	)
}
