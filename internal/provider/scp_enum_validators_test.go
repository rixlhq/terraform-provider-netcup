package provider_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func TestScpEnumAndRangeValidators_Resources(t *testing.T) {
	t.Parallel()
	checkServerEnums(t)
	checkInterfaceAndRdns(t)
	checkFirewallRuleValidators(t)
}

func checkServerEnums(t *testing.T) {
	t.Helper()
	srv := provider.NewScpServerResource()
	assertStringValidatorCases(t, "os_optimization",
		resourceStringAttr(t, srv, "os_optimization").Validators,
		[]string{"LINUX", "WINDOWS", "BSD", "LINUX_LEGACY", "UNKNOWN"},
		[]string{"", "linux", "MACOS"})
	assertStringValidatorCases(t, "state",
		resourceStringAttr(t, srv, "state").Validators,
		[]string{"ON", "OFF", "SUSPENDED"},
		[]string{"", "on", "RUNNING"})

	bootAttr, ok := resourceSchema(t, srv).Attributes["bootorder"].(schema.ListAttribute)
	if !ok {
		t.Fatalf("bootorder expected ListAttribute")
	}
	for _, tc := range []struct {
		elems   []attr.Value
		wantErr bool
	}{
		{[]attr.Value{types.StringValue("HDD"), types.StringValue("CDROM"), types.StringValue("NETWORK")}, false},
		{[]attr.Value{types.StringValue("USB")}, true},
		{[]attr.Value{types.StringValue("hdd")}, true},
	} {
		var vresp validator.ListResponse
		req := validator.ListRequest{Path: path.Root("bootorder"), ConfigValue: types.ListValueMust(types.StringType, tc.elems)}
		for _, v := range bootAttr.Validators {
			v.ValidateList(context.Background(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() != tc.wantErr {
			t.Fatalf("bootorder=%v hasError=%v, want %v", tc.elems, vresp.Diagnostics.HasError(), tc.wantErr)
		}
	}
}

func checkInterfaceAndRdns(t *testing.T) {
	t.Helper()
	iface := provider.NewScpServerInterfaceResource()
	assertStringValidatorCases(t, "network_driver",
		resourceStringAttr(t, iface, "network_driver").Validators,
		[]string{"VIRTIO", "E1000", "E1000E", "RTL8139", "VMXNET3", "virtio", "e1000"},
		[]string{"", "ne2k_pci", "virtio-net"})

	rdns := provider.NewScpRdnsResource()
	assertStringValidatorCases(t, "ip_version",
		resourceStringAttr(t, rdns, "ip_version").Validators,
		[]string{"ipv4", "ipv6"},
		[]string{"", "v4", "IPv4"})
	assertStringValidatorCases(t, "rdns",
		resourceStringAttr(t, rdns, "rdns").Validators,
		[]string{"host.example.com", strings.Repeat("a", 255)},
		[]string{strings.Repeat("a", 256)})
}

func checkFirewallRuleValidators(t *testing.T) {
	t.Helper()
	rulesAttr, ok := resourceSchema(t, provider.NewScpUserFirewallPolicyResource()).Attributes["rules"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("rules expected ListNestedAttribute")
	}
	nested := func(name string) []validator.String {
		a, ok := rulesAttr.NestedObject.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Fatalf("rules.%s expected StringAttribute", name)
		}
		return a.Validators
	}
	assertStringValidatorCases(t, "action", nested("action"), []string{"ACCEPT", "DROP"}, []string{"", "accept", "REJECT"})
	assertStringValidatorCases(t, "direction", nested("direction"), []string{"INGRESS", "EGRESS"}, []string{"", "ingress", "IN"})
	assertStringValidatorCases(t, "protocol", nested("protocol"), []string{"TCP", "UDP", "ICMP", "ICMPv6"}, []string{"", "tcp", "ICMPV6"})
	validPorts := []string{"0", "80", "443", "65535", "1024-65535", "465,587", "80,443,8000-8080"}
	badPorts := []string{"", "65536", "80-", "-80", "80,,443", "http", "1-2-3"}
	assertStringValidatorCases(t, "source_ports", nested("source_ports"), validPorts, badPorts)
	assertStringValidatorCases(t, "destination_ports", nested("destination_ports"), validPorts, badPorts)
}

func TestScpServerMetricsDataSource_Validators(t *testing.T) {
	t.Parallel()
	var resp datasource.SchemaResponse
	provider.NewScpServerMetricsDataSource().Schema(context.Background(), datasource.SchemaRequest{}, &resp)

	metricAttr, ok := resp.Schema.Attributes["metric"].(dschema.StringAttribute)
	if !ok {
		t.Fatalf("metric expected StringAttribute")
	}
	assertStringValidatorCases(t, "metric", metricAttr.Validators,
		[]string{"cpu", "disk", "network", "network_packet"},
		[]string{"", "memory", "CPU"})

	hoursAttr, ok := resp.Schema.Attributes["hours"].(dschema.Int64Attribute)
	if !ok {
		t.Fatalf("hours expected Int64Attribute")
	}
	for _, tc := range []struct {
		val     int64
		wantErr bool
	}{
		{-1, true}, {0, true}, {1, false}, {1440, false}, {1441, true},
	} {
		var vresp validator.Int64Response
		req := validator.Int64Request{Path: path.Root("hours"), ConfigValue: types.Int64Value(tc.val)}
		for _, v := range hoursAttr.Validators {
			v.ValidateInt64(context.Background(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() != tc.wantErr {
			t.Fatalf("hours=%d hasError=%v, want %v", tc.val, vresp.Diagnostics.HasError(), tc.wantErr)
		}
	}
}
