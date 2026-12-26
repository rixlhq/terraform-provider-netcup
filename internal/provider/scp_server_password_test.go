package provider_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccScpServer_rootPasswordWriteOnly(t *testing.T) {
	server, mock := newScpServerMockServer(t)
	defer server.Close()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			rootPasswordStep(server.URL, "initial-password", 1),
			rootPasswordStep(server.URL, "rotated-password", 2),
		},
	})

	mock.mu.Lock()
	got := slices.Clone(mock.rootPasswords)
	mock.mu.Unlock()
	if want := []string{"initial-password", "rotated-password"}; !slices.Equal(got, want) {
		t.Fatalf("rootPassword patches = %v, want %v", got, want)
	}
}

func rootPasswordStep(baseURL, password string, version int) resource.TestStep {
	return resource.TestStep{
		Config: fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}

resource "netcup_scp_server" "test" {
  server_id                = 12345
  hostname                 = "server1"
  root_password_wo         = %q
  root_password_wo_version = %d
}
`, baseURL, password, version),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("netcup_scp_server.test", "root_password_wo_version", strconv.Itoa(version)),
			resource.TestCheckNoResourceAttr("netcup_scp_server.test", "root_password_wo"),
		),
	}
}
