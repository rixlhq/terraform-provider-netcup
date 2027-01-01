package provider_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

// resourcesWithoutRead lists resources that have no remote object to look up.
var resourcesWithoutRead = map[string]string{
	"netcup_scp_server_action": "records that an action ran",
	"netcup_scp_task_action":   "records that an action ran",
}

// sampleValue fills top-level primitives so that requests get past path
// building, and leaves everything nested null.
func sampleValue(typ tftypes.Type) tftypes.Value {
	object, ok := typ.(tftypes.Object)
	if !ok {
		switch {
		case typ.Is(tftypes.String):
			return tftypes.NewValue(typ, "1")
		case typ.Is(tftypes.Number):
			return tftypes.NewValue(typ, 1)
		case typ.Is(tftypes.Bool):
			return tftypes.NewValue(typ, true)
		}
		return tftypes.NewValue(typ, nil)
	}
	values := make(map[string]tftypes.Value, len(object.AttributeTypes))
	for name, attrType := range object.AttributeTypes {
		if _, nested := attrType.(tftypes.Object); nested {
			values[name] = tftypes.NewValue(attrType, nil)
			continue
		}
		values[name] = sampleValue(attrType)
	}
	return tftypes.NewValue(typ, values)
}

// configureResource configures r and returns a sample state for it. It reports
// false when r rejects the provider data, which stops Terraform right there.
func configureResource(ctx context.Context, t *testing.T, r registeredResource, data *providerdata.Data) (tfsdk.State, bool) {
	t.Helper()
	var resp resource.ConfigureResponse
	if configurable, ok := r.resource.(resource.ResourceWithConfigure); ok {
		configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: data}, &resp)
	}
	state := tfsdk.State{Schema: r.schema, Raw: sampleValue(r.schema.Type().TerraformType(ctx))}
	return state, !resp.Diagnostics.HasError()
}

// Configuring only one of the two APIs is supported, so objects of the other
// one must report an error instead of using a nil client.
func TestLifecycleConformance_missingClient(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	for _, r := range registeredResources(t) {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			state, ok := configureResource(ctx, t, r, &providerdata.Data{})
			if !ok {
				return
			}
			plan := tfsdk.Plan(state)
			config := tfsdk.Config(state)

			createResp := resource.CreateResponse{State: state}
			r.resource.Create(ctx, resource.CreateRequest{Plan: plan, Config: config}, &createResp)
			requireError(t, "create", createResp.Diagnostics)

			readResp := resource.ReadResponse{State: state}
			r.resource.Read(ctx, resource.ReadRequest{State: state}, &readResp)
			if _, exempt := resourcesWithoutRead[r.name]; !exempt {
				requireError(t, "read", readResp.Diagnostics)
			}

			// Resources that cannot change or delete anything remotely may
			// succeed here; they only must not panic.
			r.resource.Update(ctx, resource.UpdateRequest{Plan: plan, Config: config, State: state}, &resource.UpdateResponse{State: state})
			r.resource.Delete(ctx, resource.DeleteRequest{State: state}, &resource.DeleteResponse{State: state})
		})
	}
	for _, factory := range provider.New("test")().DataSources(ctx) {
		checkDataSourceWithoutClient(t, factory())
	}
}

func checkDataSourceWithoutClient(t *testing.T, d datasource.DataSource) {
	t.Helper()
	ctx := t.Context()
	var meta datasource.MetadataResponse
	d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
	t.Run(meta.TypeName, func(t *testing.T) {
		t.Parallel()
		if configurable, ok := d.(datasource.DataSourceWithConfigure); ok {
			var resp datasource.ConfigureResponse
			configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: &providerdata.Data{}}, &resp)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		var schema datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &schema)
		raw := sampleValue(schema.Schema.Type().TerraformType(ctx))
		resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema, Raw: raw}}
		d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: raw}}, &resp)
		requireError(t, "read", resp.Diagnostics)
	})
}

// An object deleted outside Terraform must be planned for creation again, and
// must not block destroying it.
func TestLifecycleConformance_remoteObjectGone(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"success":false,"errors":[{"code":"404","message":"not found"}]}`)
	}))
	t.Cleanup(server.Close)
	cloud, err := clouddnsclient.New("key", server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	data := &providerdata.Data{SCP: scpclient.New("token", "", server.URL, server.Client()), CloudDNS: cloud}

	for _, r := range registeredResources(t) {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			state, ok := configureResource(ctx, t, r, data)
			if !ok {
				t.Fatal("configure failed")
			}

			deleteResp := resource.DeleteResponse{State: state}
			r.resource.Delete(ctx, resource.DeleteRequest{State: state}, &deleteResp)
			if deleteResp.Diagnostics.HasError() {
				t.Errorf("delete must succeed when the object is already gone: %v", deleteResp.Diagnostics)
			}

			if _, exempt := resourcesWithoutRead[r.name]; exempt {
				return
			}
			readResp := resource.ReadResponse{State: state}
			r.resource.Read(ctx, resource.ReadRequest{State: state}, &readResp)
			if readResp.Diagnostics.HasError() || !readResp.State.Raw.IsNull() {
				t.Errorf("read must remove the resource from state: removed %v, %v", readResp.State.Raw.IsNull(), readResp.Diagnostics)
			}
		})
	}
}

func requireError(t *testing.T, operation string, diags diag.Diagnostics) {
	t.Helper()
	if !diags.HasError() {
		t.Errorf("%s without a configured client must return an error", operation)
	}
}
