package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	acmeValue = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ_-01234"
	acmePath  = "/v1/domain/42/acme/challenge"
)

// acme mimics the challenge endpoints and reports whether it handled the
// request; m.mu is held by the caller.
func (m *cloudDNSMock) acme(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, acmePath) {
		return false
	}
	var input struct {
		Scope string `json:"scope"`
		Value string `json:"value"`
	}
	status := http.StatusOK
	if r.Method == http.MethodPost && r.URL.Path == acmePath {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			m.t.Error(err)
		}
		m.challenges = append(m.challenges, input.Scope+"/"+input.Value)
		status = http.StatusCreated
	} else {
		input.Scope, input.Value, _ = strings.Cut(strings.TrimPrefix(r.URL.Path, acmePath+"/"), "/")
	}
	index := slices.Index(m.challenges, input.Scope+"/"+input.Value)
	body := map[string]any{"success": true, cloudDNSResult: []map[string]string{{"scope": input.Scope, "value": input.Value, "fqdn": "_acme-challenge." + input.Scope + ".example.com", "status": "active"}}}
	switch {
	case index < 0:
		status, body = http.StatusNotFound, map[string]any{"success": false, "errors": []any{}}
	case r.Method == http.MethodDelete:
		m.challenges = slices.Delete(m.challenges, index, index+1)
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		m.t.Error(err)
	}
	return true
}

func cloudDNSACMEConfig(baseURL, scope, value string) string {
	return fmt.Sprintf(`provider "netcup" {
 clouddns_api_key = "cloud-key"
 clouddns_base_url = %q
}
resource "netcup_clouddns_acme_challenge" "test" {
 domain_id = 42
 scope = %q
 value = %q
}
`, baseURL, scope, value)
}

func TestAccCloudDNSACMEChallenge(t *testing.T) {
	for _, scope := range []string{"www", "a.b"} {
		t.Run(scope, func(t *testing.T) { testACMEChallengeLifecycle(t, scope) })
	}
}

func testACMEChallengeLifecycle(t *testing.T, scope string) {
	t.Helper()
	mock := newCloudDNSMock(t)
	server := httptest.NewServer(mock)
	defer server.Close()
	config := cloudDNSACMEConfig(server.URL, scope, acmeValue)
	const name = "netcup_clouddns_acme_challenge.test"
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: config, Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr(name, "id", "42/"+scope+"/"+acmeValue),
			resource.TestCheckResourceAttr(name, "fqdn", "_acme-challenge."+scope+".example.com"),
			resource.TestCheckResourceAttr(name, "status", "active"),
		)},
		{ResourceName: name, ImportState: true, ImportStateVerify: true},
		{ResourceName: name, ImportState: true, ImportStateId: "42/" + scope + "/short", ExpectError: regexp.MustCompile("Invalid Import ID")},
		// Deleted remotely: the next plan recreates it.
		{Config: config, PreConfig: mock.set(func(m *cloudDNSMock) { m.challenges = nil }), PlanOnly: true, ExpectNonEmptyPlan: true},
		{Config: config},
	}})
	if len(mock.challenges) != 0 {
		t.Fatalf("challenges left behind: %v", mock.challenges)
	}
}

func TestAccCloudDNSACMEChallengeValidation(t *testing.T) {
	for _, test := range []struct{ name, scope, value, pattern string }{
		{"short value", "@", "short", "43-character"},
		{"padded value", "@", acmeValue[:42] + "=", "43-character"},
		{"empty label", "a..b", acmeValue, "relative to the zone"},
		{"challenge prefix", "_acme-challenge.www", acmeValue, `without\s+_acme-challenge`},
		{"empty scope", "", acmeValue, "relative to the zone"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{{
				Config: cloudDNSACMEConfig("http://127.0.0.1:1", test.scope, test.value), PlanOnly: true, ExpectError: regexp.MustCompile(test.pattern),
			}}})
		})
	}
}
