package provider

import (
	"maps"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// resourceChange holds the values available while a write request is built.
// state is null on create. config is the only place where write-only
// attributes carry a value.
type resourceChange struct {
	config tftypes.Value
	plan   tftypes.Value
	state  tftypes.Value
}

// configString returns a configured string, including write-only values.
func (c resourceChange) configString(attr string) (string, bool) {
	return knownStringAttr(objectAttrs(c.config), attr)
}

// changed reports whether attr has a planned value that differs from state.
func (c resourceChange) changed(attr string) bool {
	planned, ok := objectAttrs(c.plan)[attr]
	if !ok || planned.IsNull() || !planned.IsKnown() {
		return false
	}
	current, ok := objectAttrs(c.state)[attr]
	return !ok || !planned.Equal(current)
}

func objectAttrs(v tftypes.Value) map[string]tftypes.Value {
	attrs := make(map[string]tftypes.Value)
	if !v.IsKnown() || v.IsNull() || v.As(&attrs) != nil {
		return nil
	}
	return attrs
}

// resolveUnknowns replaces top-level attributes that are unknown in plan with
// their value from state. Attributes the plan sets to null stay null, so
// removing an optional attribute from the configuration also clears it.
func resolveUnknowns(plan, state tftypes.Value) tftypes.Value {
	planned, current := objectAttrs(plan), objectAttrs(state)
	if planned == nil || current == nil {
		return plan
	}
	resolved := maps.Clone(planned)
	for attr, v := range planned {
		if prior, ok := current[attr]; ok && !v.IsKnown() {
			resolved[attr] = prior
		}
	}
	return tftypes.NewValue(plan.Type(), resolved)
}
