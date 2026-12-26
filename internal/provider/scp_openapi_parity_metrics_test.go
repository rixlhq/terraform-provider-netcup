package provider_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func TestSCPOpenAPIMetricsParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	var resp datasource.SchemaResponse
	provider.NewScpServerMetricsDataSource().Schema(ctx, datasource.SchemaRequest{}, &resp)

	var maxHours int64
	for metric, mPath := range scpMetricsPaths {
		op, ok := loadOperation(t, spec, http.MethodGet, mPath, "netcup_scp_server_metrics("+metric+")")
		if !ok {
			continue
		}
		foundHours := false
		for _, param := range op.Parameters {
			if param.Name == "hours" && param.In == "query" {
				foundHours = true
				s := resolveSchema(spec, param.Schema)
				if s.Maximum != nil {
					maxHours = *s.Maximum
				}
			}
		}
		if !foundHours {
			t.Errorf("GET %s missing expected hours query parameter", mPath)
		}
	}
	if maxHours == 0 {
		t.Fatal("could not determine hours maximum from baseline/scp.json")
	}

	metricAttr, ok := resp.Schema.Attributes["metric"].(dschema.StringAttribute)
	if !ok {
		t.Fatalf("netcup_scp_server_metrics.metric expected StringAttribute")
	}
	for metric := range scpMetricsPaths {
		assertStringValidatorCases(t, "metric", metricAttr.Validators, []string{metric}, nil)
	}
	assertStringValidatorCases(t, "metric", metricAttr.Validators, nil, []string{bogusEnumValue})

	hoursAttr, ok := resp.Schema.Attributes["hours"].(dschema.Int64Attribute)
	if !ok {
		t.Fatalf("netcup_scp_server_metrics.hours expected Int64Attribute")
	}
	assertInt64Bounds(t, ctx, "netcup_scp_server_metrics.hours", hoursAttr.Validators, 1, maxHours)
}

func assertInt64Bounds(t *testing.T, ctx context.Context, name string, validators []validator.Int64, minVal, maxVal int64) {
	t.Helper()
	cases := []struct {
		val     int64
		wantErr bool
	}{
		{minVal - 1, true},
		{minVal, false},
		{maxVal, false},
		{maxVal + 1, true},
	}
	for _, tc := range cases {
		var vresp validator.Int64Response
		req := validator.Int64Request{Path: path.Root(name), ConfigValue: types.Int64Value(tc.val)}
		for _, v := range validators {
			v.ValidateInt64(ctx, req, &vresp)
		}
		if vresp.Diagnostics.HasError() != tc.wantErr {
			t.Errorf("%s=%d hasError=%v, want %v (%v)", name, tc.val, vresp.Diagnostics.HasError(), tc.wantErr, vresp.Diagnostics)
		}
	}
}
