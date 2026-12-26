package provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpservergpudriver"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpserverrescuesystem"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpserversnapshot"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserimage"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserimagepart"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuseriso"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuserisopart"
)

func TestS3DownloadInfosAttributes_Sensitive(t *testing.T) {
	t.Parallel()

	snapRes := resourceSchema(t, provider.NewScpServerSnapshotResource())
	nestedRes, ok := snapRes.Attributes["download_infos"].(rschema.SingleNestedAttribute)
	if !ok {
		t.Fatal("scp_server_snapshot resource download_infos expected SingleNestedAttribute")
	}
	assertResourceAttrSensitive(t, "scp_server_snapshot.download_infos", nestedRes.Attributes)

	snapDS := dataSourceSchema(t, scpserversnapshot.NewScpServerSnapshotDataSource())
	nestedDS, ok := snapDS.Attributes["download_infos"].(dschema.SingleNestedAttribute)
	if !ok {
		t.Fatal("scp_server_snapshot data source download_infos expected SingleNestedAttribute")
	}
	assertDataSourceAttrSensitive(t, "data.scp_server_snapshot.download_infos", nestedDS.Attributes)

	for _, tc := range []struct {
		name string
		ds   datasource.DataSource
	}{
		{name: "data.scp_user_image", ds: scpuserimage.NewScpUserImageDataSource()},
		{name: "data.scp_user_iso", ds: scpuseriso.NewScpUserIsoDataSource()},
		{name: "data.scp_server_gpu_driver", ds: scpservergpudriver.NewScpServerGpuDriverDataSource()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertDataSourceAttrSensitive(t, tc.name, dataSourceSchema(t, tc.ds).Attributes)
		})
	}
}

func dataSourceSchema(t *testing.T, ds datasource.DataSource) dschema.Schema {
	t.Helper()
	var resp datasource.SchemaResponse
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &resp)
	return resp.Schema
}

func assertResourceAttrSensitive(t *testing.T, prefix string, attrs map[string]rschema.Attribute) {
	t.Helper()
	urlAttr, ok := attrs["presigned_url"].(rschema.StringAttribute)
	if !ok || !urlAttr.IsSensitive() {
		t.Fatalf("%s.presigned_url must be a sensitive StringAttribute", prefix)
	}
	headersAttr, ok := attrs["headers"].(rschema.MapAttribute)
	if !ok || !headersAttr.IsSensitive() {
		t.Fatalf("%s.headers must be a sensitive MapAttribute", prefix)
	}
}

func assertDataSourceAttrSensitive(t *testing.T, prefix string, attrs map[string]dschema.Attribute) {
	t.Helper()
	urlAttr, ok := attrs["presigned_url"].(dschema.StringAttribute)
	if !ok || !urlAttr.IsSensitive() {
		t.Fatalf("%s.presigned_url must be a sensitive StringAttribute", prefix)
	}
	headersAttr, ok := attrs["headers"].(dschema.MapAttribute)
	if !ok || !headersAttr.IsSensitive() {
		t.Fatalf("%s.headers must be a sensitive MapAttribute", prefix)
	}
}

func TestRescueAndMultipartUploadAttributes_Sensitive(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		ds   datasource.DataSource
		attr string
	}{
		{name: "data.scp_server_rescuesystem", ds: scpserverrescuesystem.NewScpServerRescuesystemDataSource(), attr: "password"},
		{name: "data.scp_user_image_part", ds: scpuserimagepart.NewScpUserImagePartDataSource(), attr: "url"},
		{name: "data.scp_user_iso_part", ds: scpuserisopart.NewScpUserIsoPartDataSource(), attr: "url"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			attrs := dataSourceSchema(t, tc.ds).Attributes
			a, ok := attrs[tc.attr].(dschema.StringAttribute)
			if !ok || !a.IsSensitive() {
				t.Fatalf("%s.%s must be a sensitive StringAttribute", tc.name, tc.attr)
			}
		})
	}
}
