package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccScpServer_notFoundRemovedFromState(t *testing.T) {
	server, mock := newScpServerMockServer(t)
	defer server.Close()

	providerConfig := fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}
`, server.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: scpServerConfig(providerConfig, "server1", "server-one", "HDD", "02:00:00+02:00", "ON", false),
				Check:  resource.TestCheckResourceAttr("netcup_scp_server.test", "server_id", "12345"),
			},
			{
				PreConfig: func() {
					mock.mu.Lock()
					mock.notFound = true
					mock.mu.Unlock()
				},
				Config:             scpServerConfig(providerConfig, "server1", "server-one", "HDD", "02:00:00+02:00", "ON", false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
