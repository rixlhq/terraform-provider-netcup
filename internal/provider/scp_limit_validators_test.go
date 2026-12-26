package provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpserverlogs"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpservers"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scptasks"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserfailoveripsv4"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserfailoveripsv6"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserfirewallpolicies"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserlogs"
)

func TestScpListDataSources_LimitValidator(t *testing.T) {
	t.Parallel()

	sources := []struct {
		name string
		ds   datasource.DataSource
	}{
		{"scp_servers", scpservers.NewScpServersDataSource()},
		{"scp_server_logs", scpserverlogs.NewScpServerLogsDataSource()},
		{"scp_tasks", scptasks.NewScpTasksDataSource()},
		{"scp_user_failoverips_v4", scpuserfailoveripsv4.NewScpUserFailoveripsV4DataSource()},
		{"scp_user_failoverips_v6", scpuserfailoveripsv6.NewScpUserFailoveripsV6DataSource()},
		{"scp_user_firewall_policies", scpuserfirewallpolicies.NewScpUserFirewallPoliciesDataSource()},
		{"scp_user_logs", scpuserlogs.NewScpUserLogsDataSource()},
	}

	for _, tc := range sources {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkLimitBounds(t, tc.ds)
		})
	}
}

func checkLimitBounds(t *testing.T, ds datasource.DataSource) {
	t.Helper()
	var resp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &resp)
	attr, ok := resp.Schema.Attributes["limit"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("limit expected Int64Attribute, got %T", resp.Schema.Attributes["limit"])
	}
	for _, tc := range []struct {
		val     int64
		wantErr bool
	}{
		{0, true},
		{1, false},
		{200, false},
		{201, true},
	} {
		req := validator.Int64Request{Path: path.Root("limit"), ConfigValue: types.Int64Value(tc.val)}
		var vresp validator.Int64Response
		for _, v := range attr.Validators {
			v.ValidateInt64(context.Background(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() != tc.wantErr {
			t.Fatalf("limit=%d hasError=%v, want %v (%v)", tc.val, vresp.Diagnostics.HasError(), tc.wantErr, vresp.Diagnostics)
		}
	}
}
