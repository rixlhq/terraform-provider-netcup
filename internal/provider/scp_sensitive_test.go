package provider_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	eschema "github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

// nonSensitiveAllowlist lists schema attribute paths that match sensitive naming
// patterns but do not hold secret values.
var nonSensitiveAllowlist = map[string]string{
	// Boolean mode flag, not a password.
	"resource.netcup_scp_user.passwordless_mode": "boolean mode flag",
	"data.netcup_scp_user.passwordless_mode":     "boolean mode flag",
	// Write-only trigger counter, not the password value.
	"resource.netcup_scp_server.root_password_wo_version":          "write-only version counter",
	"resource.netcup_scp_user.password_wo_version":                 "write-only version counter",
	"resource.netcup_scp_user.soap_webservice_password_wo_version": "write-only version counter",
	// Duration in hours, not the presigned URL itself.
	"resource.netcup_scp_server_snapshot.download_infos.presigned_url_validity_duration_in_hours": "validity duration in hours",
	"data.netcup_scp_server_snapshot.download_infos.presigned_url_validity_duration_in_hours":     "validity duration in hours",
	"data.netcup_scp_server_gpu_driver.presigned_url_validity_duration_in_hours":                  "validity duration in hours",
	"data.netcup_scp_user_image.presigned_url_validity_duration_in_hours":                         "validity duration in hours",
	"data.netcup_scp_user_iso.presigned_url_validity_duration_in_hours":                           "validity duration in hours",
	// Public OAuth2 token endpoint URL and bearer type string.
	"ephemeral.netcup_scp_access_token.token_url":  "OAuth2 endpoint URL",
	"ephemeral.netcup_scp_access_token.token_type": "OAuth2 token type (e.g. Bearer)",
}

// sensitiveRequiredPaths lists attributes that can hold secrets although their
// names match none of the patterns.
var sensitiveRequiredPaths = map[string]bool{
	"resource.netcup_scp_server_action.body":    true,
	"resource.netcup_scp_server_action.body_wo": true,
}

func TestAllSchemasSensitiveAttributes(t *testing.T) {
	t.Parallel()

	p := provider.New("test")()
	ctx := context.Background()

	for _, factory := range p.Resources(ctx) {
		res := factory()
		var meta resource.MetadataResponse
		res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp resource.SchemaResponse
		res.Schema(ctx, resource.SchemaRequest{}, &resp)
		checkResourceAttrsSensitive(t, "resource."+meta.TypeName, resp.Schema.Attributes)
	}

	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		checkDataSourceAttrsSensitive(t, "data."+meta.TypeName, resp.Schema.Attributes)
	}

	ephemProvider, ok := p.(frameworkprovider.ProviderWithEphemeralResources)
	if !ok {
		t.Fatal("provider does not implement ProviderWithEphemeralResources")
	}
	for _, factory := range ephemProvider.EphemeralResources(ctx) {
		er := factory()
		var meta ephemeral.MetadataResponse
		er.Metadata(ctx, ephemeral.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp ephemeral.SchemaResponse
		er.Schema(ctx, ephemeral.SchemaRequest{}, &resp)
		checkEphemeralAttrsSensitive(t, "ephemeral."+meta.TypeName, resp.Schema.Attributes)
	}
}

func checkResourceAttrsSensitive(t *testing.T, prefix string, attrs map[string]rschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		path := prefix + "." + name
		if shouldBeSensitive(path, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", path)
		}
		switch a := attr.(type) {
		case rschema.SingleNestedAttribute:
			checkResourceAttrsSensitive(t, path, a.Attributes)
		case rschema.ListNestedAttribute:
			checkResourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		case rschema.SetNestedAttribute:
			checkResourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		case rschema.MapNestedAttribute:
			checkResourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		}
	}
}

func checkDataSourceAttrsSensitive(t *testing.T, prefix string, attrs map[string]dschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		path := prefix + "." + name
		if shouldBeSensitive(path, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", path)
		}
		switch a := attr.(type) {
		case dschema.SingleNestedAttribute:
			checkDataSourceAttrsSensitive(t, path, a.Attributes)
		case dschema.ListNestedAttribute:
			checkDataSourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		case dschema.SetNestedAttribute:
			checkDataSourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		case dschema.MapNestedAttribute:
			checkDataSourceAttrsSensitive(t, path, a.NestedObject.Attributes)
		}
	}
}

func checkEphemeralAttrsSensitive(t *testing.T, prefix string, attrs map[string]eschema.Attribute) {
	t.Helper()
	for name, attr := range attrs {
		path := prefix + "." + name
		if shouldBeSensitive(path, name) && !attr.IsSensitive() {
			t.Errorf("%s must be marked Sensitive: true", path)
		}
		switch a := attr.(type) {
		case eschema.SingleNestedAttribute:
			checkEphemeralAttrsSensitive(t, path, a.Attributes)
		case eschema.ListNestedAttribute:
			checkEphemeralAttrsSensitive(t, path, a.NestedObject.Attributes)
		case eschema.SetNestedAttribute:
			checkEphemeralAttrsSensitive(t, path, a.NestedObject.Attributes)
		case eschema.MapNestedAttribute:
			checkEphemeralAttrsSensitive(t, path, a.NestedObject.Attributes)
		}
	}
}

func shouldBeSensitive(fullPath, attrName string) bool {
	if _, allowed := nonSensitiveAllowlist[fullPath]; allowed {
		return false
	}
	if sensitiveRequiredPaths[fullPath] {
		return true
	}
	lower := strings.ToLower(attrName)
	for _, pat := range []string{"password", "token", "secret", "api_key", "presigned_url", "headers"} {
		if strings.Contains(lower, pat) {
			return true
		}
	}
	if lower == "url" && (strings.Contains(fullPath, "_part.") || strings.Contains(fullPath, "upload")) {
		return true
	}
	return false
}
