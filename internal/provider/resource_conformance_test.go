package provider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

// The tests in this file lint every registered resource for mistakes that have
// caused bugs in this provider before. New resources are covered automatically.
// Add an entry to an exemption map only with the reason the rule does not apply.

// unstableIDs lists resources whose id may change during an update.
var unstableIDs = map[string]string{
	"netcup_clouddns_record":   "the API assigns a new identifier when a record changes",
	"netcup_scp_server_action": "the id names one run of the action, and a change runs it again",
	"netcup_scp_task_action":   "the id names one run of the action, and a change runs it again",
}

// passwordsWithoutWriteOnly lists password attributes without a write-only alternative.
var passwordsWithoutWriteOnly = map[string]string{}

// writeOnlyWithoutVersion lists write-only attributes that need no version attribute.
var writeOnlyWithoutVersion = map[string]string{
	"netcup_scp_user.old_password_wo":  "only sent together with password_wo",
	"netcup_scp_server_action.body_wo": "triggers decides when the action runs again",
}

type registeredResource struct {
	name     string
	resource resource.Resource
	schema   rschema.Schema
}

func registeredResources(t *testing.T) []registeredResource {
	t.Helper()
	ctx := t.Context()
	factories := provider.New("test")().Resources(ctx)
	out := make([]registeredResource, 0, len(factories))
	for _, factory := range factories {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		out = append(out, registeredResource{meta.TypeName, r, resp.Schema})
	}
	return out
}

// hasPlanModifier reports whether attr has a plan modifier of the given kind,
// such as "requiresReplace" or "useStateForUnknown". The framework offers no
// typed way to ask, so it matches the type name of the modifier.
func hasPlanModifier(attr rschema.Attribute, kind string) bool {
	modifiers := reflect.ValueOf(attr).FieldByName("PlanModifiers")
	if !modifiers.IsValid() {
		return false
	}
	for i := range modifiers.Len() {
		name := modifiers.Index(i).Elem().Type().Name()
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(kind)) {
			return true
		}
	}
	return false
}

func configurable(attr rschema.Attribute) bool {
	return attr.IsRequired() || attr.IsOptional()
}

// An id that is recomputed on every update makes dependent resources show
// "known after apply", and may force their replacement.
func TestResourceConformance_stableID(t *testing.T) {
	t.Parallel()
	for _, r := range registeredResources(t) {
		id, ok := r.schema.Attributes["id"]
		if !ok || !id.IsComputed() {
			continue
		}
		_, exempt := unstableIDs[r.name]
		if stable := hasPlanModifier(id, "useStateForUnknown"); stable == exempt {
			t.Errorf("%s: id has UseStateForUnknown: %v, exempt: %v", r.name, stable, exempt)
		}
	}
}

// A path parameter identifies the remote object. Changing it in place would
// update another object and leave the old one behind.
func TestResourceConformance_pathParamsRequireReplace(t *testing.T) {
	t.Parallel()
	for _, r := range registeredResources(t) {
		spec, ok := provider.ExportCrudSpec(r.resource)
		if !ok {
			continue
		}
		for name, attr := range r.schema.Attributes {
			immutable := slices.Contains(spec.PathParams, name) || !spec.HasUpdate
			if immutable && configurable(attr) && !attr.IsWriteOnly() && !hasPlanModifier(attr, "requiresReplace") {
				t.Errorf("%s.%s cannot be updated in place and needs RequiresReplace", r.name, name)
			}
		}
	}
}

// A configurable attribute that never reaches the API is accepted and ignored.
func TestResourceConformance_configurableAttributesAreSent(t *testing.T) {
	t.Parallel()
	for _, r := range registeredResources(t) {
		spec, ok := provider.ExportCrudSpec(r.resource)
		if !ok {
			continue
		}
		for _, name := range spec.BodyExclude {
			attr, ok := r.schema.Attributes[name]
			if !ok {
				t.Errorf("%s: bodyExclude names unknown attribute %q", r.name, name)
				continue
			}
			if configurable(attr) && !slices.Contains(spec.PathParams, name) && !spec.AmendsBody {
				t.Errorf("%s.%s is configurable but excluded from the request", r.name, name)
			}
		}
	}
}

// Secrets in regular attributes end up in state, so offer a write-only way too.
func TestResourceConformance_writeOnlyPasswords(t *testing.T) {
	t.Parallel()
	for _, r := range registeredResources(t) {
		for name, attr := range r.schema.Attributes {
			path := r.name + "." + name
			if strings.HasSuffix(name, "password") && configurable(attr) {
				_, exempt := passwordsWithoutWriteOnly[path]
				if _, ok := r.schema.Attributes[name+"_wo"]; !ok && !exempt {
					t.Errorf("%s needs a write-only alternative %s_wo", path, name)
				}
			}
			if strings.HasSuffix(name, "_wo") != attr.IsWriteOnly() {
				t.Errorf("%s: WriteOnly and the _wo suffix must go together", path)
			}
			if _, exempt := writeOnlyWithoutVersion[path]; attr.IsWriteOnly() && !exempt {
				if _, ok := r.schema.Attributes[name+"_version"]; !ok {
					t.Errorf("%s needs %s_version, or a changed value is never noticed", path, name)
				}
			}
		}
	}
}
