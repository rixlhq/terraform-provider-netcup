package provider_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccScpUserFailoverips_PaginationQueryParams(t *testing.T) {
	var mu sync.Mutex
	got := map[string]url.Values{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got[r.URL.Path] = r.URL.Query()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	base := fmt.Sprintf("provider \"netcup\" {\n  scp_access_token = \"mock-token\"\n  scp_base_url     = %q\n}\n", server.URL+"/scp-core")
	validCfg := base + `
data "netcup_scp_user_failoverips_v4" "test" {
  user_id = 12345
  limit   = 50
  offset  = 10
}
data "netcup_scp_user_failoverips_v6" "test" {
  user_id = 12345
  limit   = 25
  offset  = 5
}`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: validCfg},
			{
				Config:      base + "data \"netcup_scp_user_failoverips_v4\" \"bad\" {\n  user_id = 12345\n  limit   = 201\n}\n",
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`value must be between 1 and 200`),
			},
			{
				Config:      base + "data \"netcup_scp_user_failoverips_v6\" \"bad\" {\n  user_id = 12345\n  offset  = -1\n}\n",
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`value must be between 0 and 2147483647`),
			},
			{Config: validCfg},
		},
	})
	mu.Lock()
	defer mu.Unlock()
	assertQueryValue(t, got["/scp-core/api/v1/users/12345/failoverips/v4"], "limit", "50")
	assertQueryValue(t, got["/scp-core/api/v1/users/12345/failoverips/v4"], "offset", "10")
	assertQueryValue(t, got["/scp-core/api/v1/users/12345/failoverips/v6"], "limit", "25")
	assertQueryValue(t, got["/scp-core/api/v1/users/12345/failoverips/v6"], "offset", "5")
}

func assertQueryValue(t *testing.T, q url.Values, key, want string) {
	t.Helper()
	if got := q.Get(key); got != want {
		t.Fatalf("query param %s = %q, want %q (all: %v)", key, got, want, q)
	}
}
