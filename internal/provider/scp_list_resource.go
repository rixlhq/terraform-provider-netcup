package provider

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

// scpListSpec describes how to find the existing objects of one SCP resource.
type scpListSpec struct {
	managed     func() resource.Resource
	description string
	path        string
	// parent is the identity attribute that selects whose objects to list. It
	// replaces the placeholder of the same name in path. Empty for top-level
	// objects.
	parent string
	// itemAttr is the identity attribute that is read from itemKey of each item.
	itemAttr string
	itemKey  string
	// nameKeys lists response keys for the display name; the first one with a
	// value is used, and itemKey otherwise.
	nameKeys []string
	// paged is set for endpoints with limit and offset parameters.
	paged bool
	// filters maps optional configuration attributes, which are passed on as
	// query parameters of the same name, to their descriptions.
	filters map[string]string
}

// scpListPageSize is the largest limit that the SCP API accepts.
const scpListPageSize = 200

var (
	_ list.ListResourceWithConfigure = &scpListResource{}
)

type scpListResource struct {
	spec    scpListSpec
	managed resource.Resource
	client  *scpclient.Client
}

func newSCPListResource(spec scpListSpec) func() list.ListResource {
	return func() list.ListResource { return &scpListResource{spec: spec, managed: spec.managed()} }
}

func (l *scpListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	l.managed.Metadata(ctx, req, resp)
}

func (l *scpListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configureManaged(ctx, l.managed, req, resp)
	if data, ok := req.ProviderData.(*providerdata.Data); ok {
		l.client = data.SCP
	}
}

func (l *scpListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	attributes := make(map[string]schema.Attribute, 1+len(l.spec.filters))
	if l.spec.parent != "" {
		attributes[l.spec.parent] = schema.Int64Attribute{Required: true, MarkdownDescription: scpListParentDescriptions[l.spec.parent]}
	}
	for name, description := range l.spec.filters {
		attributes[name] = schema.StringAttribute{Optional: true, MarkdownDescription: description}
	}
	resp.Schema = schema.Schema{MarkdownDescription: l.spec.description, Attributes: attributes}
}

func (l *scpListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	if l.client == nil {
		stream.Results = list.ListResultsStreamDiagnostics(diag.Diagnostics{diag.NewErrorDiagnostic("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this list resource.")})
		return
	}
	identity := make(map[string]string, 2)
	requestPath := l.spec.path
	if l.spec.parent != "" {
		var parent types.Int64
		if diags := req.Config.GetAttribute(ctx, path.Root(l.spec.parent), &parent); diags.HasError() {
			stream.Results = list.ListResultsStreamDiagnostics(diags)
			return
		}
		identity[l.spec.parent] = strconv.FormatInt(parent.ValueInt64(), 10)
		requestPath = strings.Replace(requestPath, "{"+l.spec.parent+"}", identity[l.spec.parent], 1)
	}
	query := make(url.Values, len(l.spec.filters))
	for name := range l.spec.filters {
		var value types.String
		if diags := req.Config.GetAttribute(ctx, path.Root(name), &value); diags.HasError() {
			stream.Results = list.ListResultsStreamDiagnostics(diags)
			return
		}
		if value.ValueString() != "" {
			query.Set(name, value.ValueString())
		}
	}

	stream.Results = func(push func(list.ListResult) bool) {
		var count int64
		for item, err := range l.items(ctx, requestPath, query) {
			if err != nil {
				listError(push, "SCP API Error", err)
				return
			}
			identity[l.spec.itemAttr] = jsonValueAsString(item[l.spec.itemKey])
			result, exists := listResult(ctx, req, l.managed, l.displayName(item), identity)
			if !exists {
				continue
			}
			if count++; !push(result) || count == req.Limit {
				return
			}
		}
	}
}

func (l *scpListResource) displayName(item map[string]any) string {
	for _, key := range l.spec.nameKeys {
		if name, ok := item[key].(string); ok && name != "" {
			return name
		}
	}
	return jsonValueAsString(item[l.spec.itemKey])
}

// items yields the objects of all pages.
func (l *scpListResource) items(ctx context.Context, requestPath string, query url.Values) iter.Seq2[map[string]any, error] {
	return func(yield func(map[string]any, error) bool) {
		for offset := 0; ; offset += scpListPageSize {
			if l.spec.paged {
				query.Set("limit", strconv.Itoa(scpListPageSize))
				query.Set("offset", strconv.Itoa(offset))
			}
			page, err := l.page(ctx, requestPath, query)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, item := range page {
				object, ok := item.(map[string]any)
				if !ok || object[l.spec.itemKey] == nil {
					yield(nil, fmt.Errorf("list entry without %q", l.spec.itemKey))
					return
				}
				if !yield(object, nil) {
					return
				}
			}
			if !l.spec.paged || len(page) < scpListPageSize {
				return
			}
		}
	}
}

func (l *scpListResource) page(ctx context.Context, requestPath string, query url.Values) ([]any, error) {
	body, err := l.client.Get(ctx, requestPath, query)
	if err != nil {
		return nil, err
	}
	decoded, err := scpcommon.DecodeJSONResponse(body)
	if err != nil {
		return nil, err
	}
	page, ok := decoded.([]any)
	if !ok {
		return nil, fmt.Errorf("expected a list from %s, got %T", requestPath, decoded)
	}
	return page, nil
}
