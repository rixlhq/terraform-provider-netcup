package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// listResult describes one remote object through its identity. With
// IncludeResource the object is imported and read by the managed resource
// itself, so that a query returns exactly what an import would. It reports
// false when the object is gone by then.
func listResult(ctx context.Context, req list.ListRequest, managed resource.Resource, displayName string, identity map[string]string) (list.ListResult, bool) {
	result := req.NewListResult(ctx)
	result.DisplayName = displayName
	identityType, ok := req.ResourceIdentitySchema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		result.Diagnostics.AddError("Identity Error", "The identity schema is not an object.")
		return result, true
	}
	values := make(map[string]tftypes.Value, len(identity))
	for name, value := range identity {
		parsed, err := parseImportValue(identityType.AttributeTypes[name], value)
		if err != nil {
			result.Diagnostics.AddError("Identity Error", fmt.Sprintf("%s: %s", name, err))
			return result, true
		}
		values[name] = parsed
	}
	result.Identity.Raw = tftypes.NewValue(identityType, values)
	if !req.IncludeResource {
		return result, true
	}

	state, diags := importAndRead(ctx, managed, *result.Identity, tfsdk.State{
		Schema: req.ResourceSchema,
		Raw:    tftypes.NewValue(req.ResourceSchema.Type().TerraformType(ctx), nil),
	})
	result.Diagnostics.Append(diags...)
	result.Resource.Raw = state.Raw
	return result, diags.HasError() || !state.Raw.IsNull()
}

func importAndRead(ctx context.Context, managed resource.Resource, identity tfsdk.ResourceIdentity, state tfsdk.State) (tfsdk.State, diag.Diagnostics) {
	importer, ok := managed.(resource.ResourceWithImportState)
	if !ok {
		return state, diag.Diagnostics{diag.NewErrorDiagnostic("Import Not Supported", fmt.Sprintf("%T cannot be imported.", managed))}
	}
	imported := resource.ImportStateResponse{State: state}
	importer.ImportState(ctx, resource.ImportStateRequest{Identity: &identity}, &imported)
	if imported.Diagnostics.HasError() {
		return state, imported.Diagnostics
	}
	read := resource.ReadResponse{State: imported.State}
	managed.Read(ctx, resource.ReadRequest{State: imported.State}, &read)
	return read.State, append(imported.Diagnostics, read.Diagnostics...)
}

func configureManaged(ctx context.Context, managed resource.Resource, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configurable, ok := managed.(resource.ResourceWithConfigure); ok {
		configurable.Configure(ctx, req, resp)
	}
}

// listError ends a stream with an error.
func listError(push func(list.ListResult) bool, summary string, err error) {
	push(list.ListResult{Diagnostics: diag.Diagnostics{diag.NewErrorDiagnostic(summary, err.Error())}})
}
