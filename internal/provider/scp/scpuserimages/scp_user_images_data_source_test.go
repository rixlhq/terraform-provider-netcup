package scpuserimages_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserimages"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

func TestJSONToTfValueUserImages_IncludesType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tfType := scpuserimages.ScpUserImagesDataSourceSchema(ctx).Type().TerraformType(ctx)
	body := []byte(`[
		{"key": "disk.img", "lastModified": "2026-01-01T00:00:00Z", "sizeInB": 1024, "type": "DISK"},
		{"key": "snap.img", "lastModified": "2026-01-02T00:00:00Z", "sizeInB": 2048, "type": "SNAPSHOT"}
	]`)
	jsonVal, err := scpcommon.DecodeJSONResponse(body)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	tfVal, err := scpcommon.JSONToTfValue(ctx, tfType, map[string]any{"scp_user_images": jsonVal})
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	got := extractObjectTypes(t, tfVal, "scp_user_images")
	if got["disk.img"] != "DISK" || got["snap.img"] != "SNAPSHOT" {
		t.Fatalf("unexpected decoded types: %v", got)
	}
}

func TestScpUserImagesValue_TypeRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	attrTypes := scpuserimages.ScpUserImagesValue{}.AttributeTypes(ctx)
	val, diags := scpuserimages.NewScpUserImagesValue(attrTypes, map[string]attr.Value{
		"key":           types.StringValue("backup.img"),
		"last_modified": types.StringValue("2026-01-03T00:00:00Z"),
		"size_in_b":     types.Int64Value(4096),
		"type":          types.StringValue("BACKUP"),
	})
	if diags.HasError() {
		t.Fatalf("NewScpUserImagesValue: %v", diags)
	}
	obj, diags := val.ToObjectValue(ctx)
	if diags.HasError() {
		t.Fatalf("ToObjectValue: %v", diags)
	}
	got, diags := (scpuserimages.ScpUserImagesType{}).ValueFromObject(ctx, obj)
	if diags.HasError() {
		t.Fatalf("ValueFromObject: %v", diags)
	}
	if !val.Equal(got) {
		t.Fatalf("expected equal round-tripped value")
	}
	tfVal, err := val.ToTerraformValue(ctx)
	if err != nil {
		t.Fatalf("ToTerraformValue: %v", err)
	}
	var typ scpuserimages.ScpUserImagesType
	typ.AttrTypes = attrTypes
	fromTF, err := typ.ValueFromTerraform(ctx, tfVal)
	if err != nil {
		t.Fatalf("ValueFromTerraform: %v", err)
	}
	if !val.Equal(fromTF) {
		t.Fatalf("expected equal terraform round-tripped value")
	}
}

func extractObjectTypes(t *testing.T, tfVal tftypes.Value, setAttr string) map[string]string {
	t.Helper()
	var attrs map[string]tftypes.Value
	if err := tfVal.As(&attrs); err != nil {
		t.Fatalf("root object: %v", err)
	}
	var items []tftypes.Value
	if err := attrs[setAttr].As(&items); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := make(map[string]string, len(items))
	for _, item := range items {
		var m map[string]tftypes.Value
		if err := item.As(&m); err != nil {
			t.Fatalf("item: %v", err)
		}
		var key, objType string
		if err := m["key"].As(&key); err != nil {
			t.Fatalf("key: %v", err)
		}
		if err := m["type"].As(&objType); err != nil {
			t.Fatalf("type: %v", err)
		}
		got[key] = objType
	}
	return got
}
