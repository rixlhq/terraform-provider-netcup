package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func TestScpUserArtifactUpload_PresignedURLSensitive(t *testing.T) {
	t.Parallel()
	for name, res := range map[string]rschema.Schema{
		"netcup_scp_user_image_upload": resourceSchema(t, provider.NewScpUserImageUploadResource()),
		"netcup_scp_user_iso_upload":   resourceSchema(t, provider.NewScpUserIsoUploadResource()),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			attr, ok := res.Attributes["presigned_url"].(rschema.StringAttribute)
			if !ok || !attr.IsSensitive() {
				t.Fatalf("%s.presigned_url must be a sensitive StringAttribute", name)
			}
		})
	}
}

func TestAccScpUserImageUpload_multipartLifecycle(t *testing.T) {
	testAccArtifactUploadLifecycle(t, "images", "netcup_scp_user_image_upload", "custom.qcow2")
}

func TestAccScpUserIsoUpload_multipartLifecycle(t *testing.T) {
	testAccArtifactUploadLifecycle(t, "isos", "netcup_scp_user_iso_upload", "custom.iso")
}

func TestAccScpUserImageUpload_singlePart(t *testing.T) {
	server, mock := newArtifactUploadMockServer(t, "images", "single.qcow2")
	defer server.Close()

	providerConfig := fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}
`, server.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
resource "netcup_scp_user_image_upload" "single" {
  user_id   = 12345
  key       = "single.qcow2"
  multipart = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_user_image_upload.single", "id", "12345/single.qcow2"),
					resource.TestCheckResourceAttr("netcup_scp_user_image_upload.single", "multipart", "false"),
					resource.TestCheckResourceAttr("netcup_scp_user_image_upload.single", "presigned_url", "https://s3.example.test/upload-single"),
					resource.TestCheckResourceAttr("netcup_scp_user_image_upload.single", "completed", "false"),
				),
			},
		},
	})

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if mock.lastMultipart != "false" || !mock.deleted {
		t.Fatalf("unexpected mock state: lastMultipart=%q deleted=%v", mock.lastMultipart, mock.deleted)
	}
}

func testAccArtifactUploadLifecycle(t *testing.T, kind, resType, key string) {
	t.Helper()
	server, mock := newArtifactUploadMockServer(t, kind, key)
	defer server.Close()

	addr := resType + ".test"
	step1 := artifactUploadConfig(server.URL, resType, key, false)
	step2 := artifactUploadConfig(server.URL, resType, key, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: step1,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "id", "12345/"+key),
					resource.TestCheckResourceAttr(addr, "upload_id", "upload-123"),
					resource.TestCheckResourceAttr(addr, "completed", "false"),
				),
			},
			{
				Config: step2,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "upload_id", "upload-123"),
					resource.TestCheckResourceAttr(addr, "completed", "true"),
				),
			},
			{
				ResourceName:            addr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"upload_id", "completed_parts", "presigned_url"},
			},
		},
	})

	mock.mu.Lock()
	defer mock.mu.Unlock()
	if mock.lastMultipart != "true" || !mock.completed || !mock.deleted || len(mock.parts) != 1 || mock.parts[0].ETag != `"etag-1"` || mock.parts[0].PartNumber != 1 {
		t.Fatalf("unexpected mock state: multipart=%q completed=%v deleted=%v parts=%+v", mock.lastMultipart, mock.completed, mock.deleted, mock.parts)
	}
}

func artifactUploadConfig(baseURL, resType, key string, withParts bool) string {
	parts := ""
	if withParts {
		parts = "\n  completed_parts = [\n    {\n      part_number = 1\n      etag        = \"\\\"etag-1\\\"\"\n    },\n  ]\n"
	}
	return fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}

resource %q "test" {
  user_id = 12345
  key     = %q%s
}
`, baseURL, resType, key, parts)
}

type artifactPartPayload struct {
	ETag       string `json:"ETag"`
	PartNumber int64  `json:"partNumber"`
}

type artifactUploadMock struct {
	mu            sync.Mutex
	exists        bool
	completed     bool
	deleted       bool
	lastMultipart string
	parts         []artifactPartPayload
}

func newArtifactUploadMockServer(t *testing.T, kind, key string) (*httptest.Server, *artifactUploadMock) {
	t.Helper()
	mock := &artifactUploadMock{}
	base := fmt.Sprintf("/scp-core/api/v1/users/12345/%s/%s", kind, key)
	completePath := base + "/upload-123"

	mux := http.NewServeMux()
	mux.HandleFunc(base, func(w http.ResponseWriter, r *http.Request) {
		mock.handleBase(w, r)
	})
	mux.HandleFunc(completePath, func(w http.ResponseWriter, r *http.Request) {
		mock.handleComplete(w, r)
	})
	return httptest.NewServer(mux), mock
}

func (m *artifactUploadMock) handleBase(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch r.Method {
	case http.MethodPost:
		m.lastMultipart = r.URL.Query().Get("multipart")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if m.lastMultipart == "false" {
			writeTestJSON(w, map[string]string{"presignedUrl": "https://s3.example.test/upload-single"})
			return
		}
		writeTestJSON(w, map[string]string{"uploadId": "upload-123"})
	case http.MethodGet:
		if !m.exists {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		writeTestJSON(w, map[string]string{"filename": strings.TrimPrefix(r.URL.Path, "/")})
	case http.MethodDelete:
		m.exists = false
		m.deleted = true
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
	}
}

func (m *artifactUploadMock) handleComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer func() { _ = r.Body.Close() }()
	var parts []artifactPartPayload
	if err := json.NewDecoder(r.Body).Decode(&parts); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	m.parts = parts
	m.completed = true
	m.exists = true
	m.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
