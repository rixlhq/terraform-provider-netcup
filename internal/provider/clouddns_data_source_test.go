package provider_test

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCloudDNSDomainAndRecordTypes(t *testing.T) {
	mock := newCloudDNSMock(t)
	server := httptest.NewServer(mock)
	defer server.Close()
	provider := fmt.Sprintf(`provider "netcup" {
 clouddns_api_key = "cloud-key"
 clouddns_base_url = %q
}
`, server.URL)
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: provider + `data "netcup_clouddns_domain" "test" { fqdn = "Example.com." }
data "netcup_clouddns_record_types" "test" {}`, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("data.netcup_clouddns_domain.test", "id", "42"),
			resource.TestCheckResourceAttr("data.netcup_clouddns_domain.test", "fqdn", "Example.com."),
			resource.TestCheckResourceAttr("data.netcup_clouddns_domain.test", "is_dns_managed", "true"),
			resource.TestCheckResourceAttr("data.netcup_clouddns_record_types.test", "record_types.#", "2"),
			resource.TestCheckResourceAttr("data.netcup_clouddns_record_types.test", "record_types.1", "AAAA"),
		)},
		{Config: provider + `data "netcup_clouddns_domain" "test" { fqdn = "example.org" }`, ExpectError: regexp.MustCompile("does not exist")},
	}})
}
