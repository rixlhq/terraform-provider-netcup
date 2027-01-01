package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccScpServer_importWithoutSCPCredentials guards against the nil client
// panic seen when only CloudDNS credentials are configured.
func TestAccScpServer_importWithoutSCPCredentials(t *testing.T) {
	runSCPSteps(t, resource.TestStep{
		Config: `
provider "netcup" {
  clouddns_api_key = "cloud-key"
}
resource "netcup_scp_server" "test" {
  server_id = 1
}
`,
		ResourceName:  "netcup_scp_server.test",
		ImportState:   true,
		ImportStateId: "1",
		ExpectError:   regexp.MustCompile("SCP client is not configured"),
	})
}
