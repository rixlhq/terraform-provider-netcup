package provider

import "github.com/hashicorp/terraform-plugin-framework/resource"

// ActionSpecOperation describes one entry in actionSpecs for parity testing.
type ActionSpecOperation struct {
	Action            string
	Method            string
	Path              string
	RequiresEmptyArgs bool
}

// ExportActionSpecOperations returns every action defined in actionSpecs.
func ExportActionSpecOperations() []ActionSpecOperation {
	out := make([]ActionSpecOperation, 0, len(actionSpecs))
	for action, spec := range actionSpecs {
		_, err := spec.bodyBuilder(nil, "")
		out = append(out, ActionSpecOperation{
			Action:            action,
			Method:            spec.method,
			Path:              spec.path,
			RequiresEmptyArgs: err != nil,
		})
	}
	return out
}

// CrudSpecInfo exposes the parts of a CRUD resource spec that conformance tests check.
type CrudSpecInfo struct {
	PathParams  []string
	BodyExclude []string
	HasUpdate   bool
	AmendsBody  bool
}

// ExportCrudSpec returns the spec of a generic SCP CRUD resource, and false for
// resources with their own implementation.
func ExportCrudSpec(r resource.Resource) (CrudSpecInfo, bool) {
	crud, ok := r.(*scpCrudResource)
	if !ok {
		return CrudSpecInfo{}, false
	}
	return CrudSpecInfo{
		PathParams:  crud.spec.pathParams,
		BodyExclude: crud.spec.bodyExclude,
		HasUpdate:   crud.spec.updatePath != "",
		AmendsBody:  crud.spec.amendBody != nil,
	}, true
}
