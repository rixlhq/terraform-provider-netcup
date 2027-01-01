package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

// readState fetches the remote object after a write and maps it onto tfType.
func (r *scpCrudResource) readState(ctx context.Context, base tftypes.Value, tfType tftypes.Type) (tftypes.Value, error) {
	decoded, err := r.readObject(ctx, base)
	if err != nil {
		return tftypes.Value{}, err
	}
	return scpcommon.JSONToTfValue(ctx, tfType, decoded)
}

// refreshState maps the remote object onto tfType for Read and ImportState.
// Unlike after a write, the remote side wins: attributes the API explicitly
// reports as null are cleared so changes made outside Terraform show as drift.
// Attributes the API does not return at all keep their value from base.
func (r *scpCrudResource) refreshState(ctx context.Context, base tftypes.Value, tfType tftypes.Type) (tftypes.Value, error) {
	decoded, err := r.readObject(ctx, base)
	if err != nil {
		return tftypes.Value{}, err
	}
	obj, isObject := decoded.(map[string]any)
	if key := r.spec.absentWhenNull; key != "" && (!isObject || obj[key] == nil) {
		return tftypes.Value{}, fmt.Errorf("remote object has no %s: %w", key, scpclient.ErrNotFound)
	}
	if r.spec.inferInputs != nil {
		inferNullInputs(base, obj, r.spec.inferInputs(obj))
	}
	apiState, err := scpcommon.JSONToTfValue(ctx, tfType, decoded)
	if err != nil {
		return tftypes.Value{}, err
	}
	return r.applyIdFromAttr(base, overlayKnown(clearRemoteNulls(base, obj), apiState)), nil
}

// inferNullInputs adds the inferred attributes to obj that are null in base.
func inferNullInputs(base tftypes.Value, obj, inferred map[string]any) {
	var attrs map[string]tftypes.Value
	if err := base.As(&attrs); err != nil {
		return
	}
	for name, value := range inferred {
		if attrs[name].IsNull() {
			obj[name] = value
		}
	}
}

// clearRemoteNulls nulls the top-level attributes of base that obj explicitly
// reports as null. Empty strings are kept because the SCP API reports them as
// null, and clearing them would produce a permanent diff.
func clearRemoteNulls(base tftypes.Value, obj map[string]any) tftypes.Value {
	attrs := make(map[string]tftypes.Value)
	if err := base.As(&attrs); err != nil || attrs == nil {
		return base
	}
	for key, remote := range obj {
		name := scpcommon.TerraformIdentifier(key)
		current, ok := attrs[name]
		if remote != nil || !ok || current.Equal(tftypes.NewValue(tftypes.String, "")) {
			continue
		}
		attrs[name] = tftypes.NewValue(current.Type(), nil)
	}
	return tftypes.NewValue(base.Type(), attrs)
}

// readObject fetches the remote object and unwraps it to the JSON value that
// maps onto the resource schema.
func (r *scpCrudResource) readObject(ctx context.Context, base tftypes.Value) (any, error) {
	path, err := r.buildPath(base, r.spec.readPath)
	if err != nil {
		return nil, fmt.Errorf("read path: %w", err)
	}
	readBody, err := r.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, fmt.Errorf("scp api read: %w", err)
	}
	decoded, err := scpcommon.DecodeJSONResponse(readBody)
	if err != nil {
		return nil, err
	}
	if r.spec.readFromList {
		if decoded, err = r.findInList(base, decoded); err != nil {
			return nil, err
		}
	}
	return r.unwrapObject(decoded)
}

func (r *scpCrudResource) findInList(base tftypes.Value, decoded any) (any, error) {
	list, ok := decoded.([]any)
	if !ok {
		return nil, errors.New("expected list response for readFromList")
	}

	searchVal, err := r.valueAsStringByAttr(base, r.spec.listSearchConfigAttr)
	if err != nil {
		return nil, fmt.Errorf("search value: %w", err)
	}
	responseAttr := r.spec.listSearchResponseAttr
	if responseAttr == "" {
		responseAttr = r.spec.listSearchConfigAttr
	}
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if candidate, ok := m[responseAttr]; ok && jsonValueAsString(candidate) == searchVal {
			return m, nil
		}
	}
	return nil, fmt.Errorf("list item with %s=%s: %w", responseAttr, searchVal, scpclient.ErrNotFound)
}

func (r *scpCrudResource) responseToState(ctx context.Context, tfType tftypes.Type, body []byte) (tftypes.Value, error) {
	decoded, err := scpcommon.DecodeJSONResponse(body)
	if err != nil {
		return tftypes.Value{}, err
	}
	if decoded, err = r.unwrapObject(decoded); err != nil {
		return tftypes.Value{}, err
	}
	return scpcommon.JSONToTfValue(ctx, tfType, decoded)
}

// unwrapObject descends into responseRoot and applies transformResponse.
func (r *scpCrudResource) unwrapObject(decoded any) (any, error) {
	obj, isObject := decoded.(map[string]any)
	if r.spec.responseRoot != "" {
		if !isObject {
			return nil, fmt.Errorf("expected object response for root %q", r.spec.responseRoot)
		}
		obj = descend(obj, r.spec.responseRoot)
	}
	if obj == nil {
		return decoded, nil
	}
	if r.spec.transformResponse != nil {
		r.spec.transformResponse(obj)
	}
	return obj, nil
}

// descend follows a dot-separated path into obj. Some methods return the
// resource directly while others wrap it, so the top-level object is returned
// when the path is not present.
func descend(obj map[string]any, root string) map[string]any {
	current := obj
	for part := range strings.SplitSeq(root, ".") {
		next, ok := current[part].(map[string]any)
		if !ok {
			return obj
		}
		current = next
	}
	return current
}
