//nolint:testpackage // Exercises unexported buildServerPatches helper.
package provider

import (
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBuildServerPatches_VsockOrdering(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		plan, state ScpServerResourceModel
		want        []string
	}{
		{
			name:  "turning off emits state before vsock",
			plan:  ScpServerResourceModel{State: types.StringValue("OFF"), Vsock: types.BoolValue(true)},
			state: ScpServerResourceModel{State: types.StringValue("ON"), Vsock: types.BoolValue(false)},
			want:  []string{`{"state":"OFF"}`, `{"vsock":true}`},
		},
		{
			name:  "turning on emits vsock before state",
			plan:  ScpServerResourceModel{State: types.StringValue("ON"), Vsock: types.BoolValue(true)},
			state: ScpServerResourceModel{State: types.StringValue("OFF"), Vsock: types.BoolValue(false)},
			want:  []string{`{"vsock":true}`, `{"state":"ON"}`},
		},
		{
			name:  "vsock only emits single patch",
			plan:  ScpServerResourceModel{State: types.StringValue("OFF"), Vsock: types.BoolValue(false)},
			state: ScpServerResourceModel{State: types.StringValue("OFF"), Vsock: types.BoolValue(true)},
			want:  []string{`{"vsock":false}`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			patches := buildServerPatches(tc.plan, tc.state)
			got := make([]string, len(patches))
			for i, p := range patches {
				got[i] = string(p)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("patches = %v, want %v", got, tc.want)
			}
		})
	}
}
