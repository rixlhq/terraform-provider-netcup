package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"netcup": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func TestAccScpRdns_basic(t *testing.T) {
	server := newSCPMockServer(t)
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
				Config: providerConfig + `
resource "netcup_scp_rdns" "test" {
  ip_version = "ipv4"
  ip         = "1.2.3.4"
  rdns       = "test.example.com"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_rdns.test", "ip", "1.2.3.4"),
					resource.TestCheckResourceAttr("netcup_scp_rdns.test", "rdns", "test.example.com"),
				),
			},
			{
				Config: providerConfig + `
resource "netcup_scp_rdns" "test" {
  ip_version = "ipv4"
  ip         = "1.2.3.4"
  rdns       = "updated.example.com"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_rdns.test", "rdns", "updated.example.com"),
				),
			},
		},
	})
}

func TestAccScpRdns_validation(t *testing.T) {
	server := newSCPMockServer(t)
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
				Config: providerConfig + `
resource "netcup_scp_rdns" "bad_v4" {
  ip_version = "ipv4"
  ip         = "2001:db8::10"
  rdns       = "host.example.com"
}
`,
				ExpectError: regexp.MustCompile(`must be a valid IPv4 address`),
			},
			{
				Config: providerConfig + `
resource "netcup_scp_rdns" "bad_v6" {
  ip_version = "ipv6"
  ip         = "192.0.2.10"
  rdns       = "host.example.com"
}
`,
				ExpectError: regexp.MustCompile(`must be a valid IPv6 address`),
			},
			{
				Config: providerConfig + `
resource "netcup_scp_rdns" "bad_rdns" {
  ip_version = "ipv4"
  ip         = "192.0.2.10"
  rdns       = "-bad.example.com"
}
`,
				ExpectError: regexp.MustCompile(`must not start or end with a hyphen`),
			},
		},
	})
}

type rdnsState struct {
	IP   string `json:"ip"`
	RDNS string `json:"rdns"`
}

func newSCPMockServer(t *testing.T) *httptest.Server {
	t.Helper()

	state := &rdnsState{IP: "1.2.3.4", RDNS: "test.example.com"}

	mux := http.NewServeMux()

	mux.HandleFunc("/scp-core/api/v1/rdns/ipv4", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var payload rdnsState
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			defer func() { _ = r.Body.Close() }()

			state.RDNS = payload.RDNS
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if err := json.NewEncoder(w).Encode(state); err != nil {
				t.Error(err)
			}
		default:
			http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/scp-core/api/v1/rdns/ipv4/1.2.3.4", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(state); err != nil {
				t.Error(err)
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		}
	})

	return httptest.NewServer(mux)
}
