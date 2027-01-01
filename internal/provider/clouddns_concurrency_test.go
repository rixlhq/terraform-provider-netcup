package provider_test

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Two identical records are applied in parallel against a slow zone read. Only a
// lock held across check and commit lets the second one see the first.
func TestAccCloudDNSSameDomainChangesAreSerialized(t *testing.T) {
	mock := newCloudDNSMock(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := httptest.NewRecorder()
		mock.ServeHTTP(response, r)
		// Delay after the snapshot is taken to widen the check-to-commit window.
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/record") {
			time.Sleep(300 * time.Millisecond)
		}
		maps.Copy(w.Header(), response.Header())
		w.WriteHeader(response.Code)
		if _, err := w.Write(response.Body.Bytes()); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	config := fmt.Sprintf(`provider "netcup" {
 clouddns_api_key = "cloud-key"
 clouddns_base_url = %q
}
resource "netcup_clouddns_record" "test" {
 count = 2
 domain_id = 42
 name = "www"
 type = "A"
 rdata = "192.0.2.1"
 ttl = 300
}
`, server.URL)
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{{
		Config: config, ExpectError: regexp.MustCompile("already exists"),
	}}})
	if mock.writes != 2 {
		t.Fatalf("changesets=%d, want one create and its cleanup", mock.writes)
	}
	mock.assertUnmanaged(t)
}
