package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

// scpCrudResourceSpec describes a single SCP REST resource. Path templates use
// placeholders like {user_id} that are matched against the top-level Terraform
// attribute names (snake_case). responseRoot is a dot-separated path into the
// JSON response that contains the actual resource object (e.g. "firewallPolicy").
// idFromAttr copies a known non-computed attribute (e.g. "ip" or "name") into
// the computed "id" attribute for resources whose API response does not echo an id.
// createReadsBack and updateReadsBack force a GET after POST/PUT because some
// SCP endpoints return a task or an empty body rather than the resource object.
type scpCrudResourceSpec struct {
	typeName        string
	createPath      string
	readPath        string
	updatePath      string
	deletePath      string
	createMethod    string
	readMethod      string
	updateMethod    string
	deleteMethod    string
	responseRoot    string
	pathParams      []string
	bodyExclude     []string
	idFromAttr      string
	createReadsBack bool
	updateReadsBack bool
	// noDelete removes the resource from state without calling an API endpoint.
	// Use for update-only resources that cannot be deleted (e.g. VLANs).
	noDelete bool
	// readFromList indicates the read endpoint returns an array and the resource
	// state must be located inside that array. listSearchConfigAttr is the
	// Terraform attribute name to match; listSearchResponseAttr is the matching
	// field in each list item.
	readFromList           bool
	listSearchConfigAttr   string
	listSearchResponseAttr string
	// importIDAttrs lists the top-level Terraform attribute names, in order,
	// that make up the import ID. The ID is expected as a slash-separated string
	// (e.g. "12345/67890"). If empty, the resource does not support import.
	importIDAttrs []string
	// transformResponse optionally rewrites the decoded API object before it is
	// mapped onto the schema, e.g. to lift a nested id to a top-level key.
	transformResponse func(obj map[string]any)
	// absentWhenNull names a response key that is null or missing when the
	// remote object does not exist even though the API answers HTTP 200.
	absentWhenNull string
	// amendBody optionally adds request fields that depend on write-only
	// configuration values or on what changed between state and plan.
	amendBody func(change resourceChange, body map[string]any)
	// validate optionally validates config/plan values before execution.
	validate func(ctx context.Context, v tftypes.Value) error
	// inferInputs derives attributes that the API accepts on create but does
	// not return as such. They only fill null values, as after an import.
	inferInputs func(remote map[string]any) map[string]any
}

var (
	_ resource.Resource                   = &scpCrudResource{}
	_ resource.ResourceWithImportState    = &scpCrudResource{}
	_ resource.ResourceWithValidateConfig = &scpCrudResource{}
)

// scpCrudResource is a generic Terraform resource backed by one SCP REST
// entity. It operates directly on tftypes.Value so it can reuse a generated
// Terraform schema without requiring a typed model for every resource.
type scpCrudResource struct {
	client *scpclient.Client
	schema schema.Schema
	spec   scpCrudResourceSpec
}

func (r *scpCrudResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.spec.typeName
}

func (r *scpCrudResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.schema
}

func (r *scpCrudResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerdata.Data)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *providerdata.Data, got %T", req.ProviderData))
		return
	}
	r.client = pd.SCP
}

func (r *scpCrudResource) doRequest(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	switch method {
	case "GET":
		return r.client.Get(ctx, path, nil)
	case "POST":
		return r.client.Post(ctx, path, body)
	case "PUT":
		return r.client.Put(ctx, path, body)
	case "PATCH":
		return r.client.Patch(ctx, path, body)
	case methodDelete:
		return r.client.Delete(ctx, path)
	default:
		return nil, fmt.Errorf("unsupported HTTP method %q", method)
	}
}
