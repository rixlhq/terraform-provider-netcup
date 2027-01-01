package provider_test

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func userRecorder(t *testing.T) (*scpRecorder, string) {
	t.Helper()
	return newSCPRecorder(t, "en", func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		if r.Method == http.MethodPut {
			rec.remote = "en"
			if strings.Contains(body, `"language":"de"`) {
				rec.remote = "de"
			}
		}
		_, _ = io.WriteString(w, `{"id":1,"username":"u","company":"Old","timeZone":"UTC","showNickname":true,"passwordlessMode":false,"apiIpLoginRestrictions":null,"language":"`+rec.remote+`"}`)
	})
}

func userConfig(language, extra string) string {
	return `
resource "netcup_scp_user" "test" {
  user_id   = 1
  time_zone = "UTC"
  language  = "` + language + `"
  ` + extra + `
}
`
}

func TestAccScpUser_passwordSentOnlyOnChange(t *testing.T) {
	stored := `
  password                 = "new"
  old_password             = "old"
  soap_webservice_password = "soap"
`
	writeOnly := `
  password_wo                         = "new"
  old_password_wo                     = "old"
  password_wo_version                 = 1
  soap_webservice_password_wo         = "soap"
  soap_webservice_password_wo_version = 1
`
	for name, attrs := range map[string]string{"stored": stored, "write-only": writeOnly} {
		t.Run(name, func(t *testing.T) {
			rec, config := userRecorder(t)
			resource.Test(t, resource.TestCase{
				TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: config + userConfig("en", attrs)},
					{Config: config + userConfig("de", attrs)},
					// Removing the attributes must not fail or send anything.
					{Config: config + userConfig("en", "")},
				},
			})
			writes := rec.recorded()
			if len(writes) != 3 {
				t.Fatalf("expected 3 updates, got %v", writes)
			}
			for _, want := range []string{`"password":"new"`, `"oldPassword":"old"`, `"soapWebservicePassword":"soap"`} {
				if !strings.Contains(writes[0], want) {
					t.Errorf("first update is missing %s: %s", want, writes[0])
				}
			}
			for _, write := range writes[1:] {
				if strings.Contains(strings.ToLower(write), "password\":") {
					t.Errorf("unrelated update repeated a password change: %s", write)
				}
			}
		})
	}
}

func TestAccScpUser_companyIsReadOnly(t *testing.T) {
	_, config := userRecorder(t)
	runSCPSteps(t, resource.TestStep{
		Config:      config + userConfig("en", `company = "New"`),
		ExpectError: regexp.MustCompile(`(?s)company.*read-only|Invalid Configuration for Read-Only Attribute`),
	})
}
