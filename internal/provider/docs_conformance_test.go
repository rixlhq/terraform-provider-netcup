package provider_test

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

const (
	readmePath        = "../../README.md"
	coverageGuidePath = "../../templates/guides/api-coverage.md"
)

var (
	// guideRowRe matches a row like "| `/api/v1/x` | `GET`, `PUT` |". Rows of
	// the action table name the action and method first.
	guideRowRe       = regexp.MustCompile("(?m)^\\| `(/(?:api|v1)/[^`]+)` \\| ([^|]+) \\|")
	guideActionRowRe = regexp.MustCompile("(?m)^\\| `[a-z_]+` \\| `([A-Z]+)` \\| `(/api/[^`]+)` \\|")
	guideMethodRe    = regexp.MustCompile("`([A-Z]+)`")
	quotedParamRe    = regexp.MustCompile(`\\\{[^{}]+\\\}`)
)

// The README and the API coverage guide promise to be complete.
func TestDocsConformance_objectsAreListed(t *testing.T) {
	t.Parallel()
	readme, guide := readDoc(t, readmePath), readDoc(t, coverageGuidePath)
	for _, object := range registeredObjects(t) {
		name := testProviderType + "_" + object.stem
		if !strings.Contains(readme, "`"+name+"`") {
			t.Errorf("README.md does not list %s", name)
		}
		if link := "../" + object.category + "/" + object.stem + ".md"; !strings.Contains(guide, link) {
			t.Errorf("api-coverage.md does not link to %s", link)
		}
	}
}

func TestDocsConformance_operationsAreListed(t *testing.T) {
	t.Parallel()
	listed := guideOperations(t)
	for _, api := range []string{"scp", "clouddns"} {
		for _, op := range baselineOperations(t, api) {
			found := false
			for _, entry := range listed {
				found = found || entry.method == op.method && entry.path.MatchString(op.path)
			}
			if !found {
				t.Errorf("api-coverage.md does not mention %s %s of the %s API", op.method, op.path, api)
			}
		}
	}
}

type docObject struct{ category, stem string }

func registeredObjects(t *testing.T) []docObject {
	t.Helper()
	ctx := t.Context()
	p := provider.New("test")()
	var out []docObject
	add := func(category, typeName string) {
		out = append(out, docObject{category, strings.TrimPrefix(typeName, testProviderType+"_")})
	}
	for _, r := range registeredResources(t) {
		add("resources", r.name)
	}
	for name := range registeredListResources(t) {
		add("list-resources", name)
	}
	for _, factory := range p.DataSources(ctx) {
		var meta datasource.MetadataResponse
		factory().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		add("data-sources", meta.TypeName)
	}
	withEphemeral, ok := p.(frameworkprovider.ProviderWithEphemeralResources)
	if !ok {
		t.Fatal("provider does not implement ProviderWithEphemeralResources")
	}
	for _, factory := range withEphemeral.EphemeralResources(ctx) {
		var meta ephemeral.MetadataResponse
		factory().Metadata(ctx, ephemeral.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		add("ephemeral-resources", meta.TypeName)
	}
	withActions, ok := p.(frameworkprovider.ProviderWithActions)
	if !ok {
		t.Fatal("provider does not implement ProviderWithActions")
	}
	for _, factory := range withActions.Actions(ctx) {
		var meta action.MetadataResponse
		factory().Metadata(ctx, action.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		add("actions", meta.TypeName)
	}
	return out
}

// baselineOperations decodes only paths and methods, because the schemas of the
// two APIs differ in ways the SCP parity types do not model.
func baselineOperations(t *testing.T, api string) []openAPIOp {
	t.Helper()
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal([]byte(readDoc(t, "../../tools/openapidrift/baseline/"+api+".json")), &spec); err != nil {
		t.Fatal(err)
	}
	var out []openAPIOp
	for path, item := range spec.Paths {
		for method := range item {
			if supportedHTTPMethods[method] {
				out = append(out, openAPIOp{strings.ToUpper(method), path})
			}
		}
	}
	if len(out) == 0 {
		t.Fatalf("no operations in the %s baseline", api)
	}
	return out
}

type guideOperation struct {
	method string
	path   *regexp.Regexp
}

// guideOperations returns the operations listed in the coverage guide. A path
// parameter there also matches a fixed segment, so that one row can cover
// /rdns/ipv4 and /rdns/ipv6.
func guideOperations(t *testing.T) []guideOperation {
	t.Helper()
	guide := readDoc(t, coverageGuidePath)
	var out []guideOperation
	add := func(method, path string) {
		pattern := quotedParamRe.ReplaceAllString(regexp.QuoteMeta(path), `[^/:]+`)
		out = append(out, guideOperation{method, regexp.MustCompile("^" + pattern + "$")})
	}
	for _, row := range guideRowRe.FindAllStringSubmatch(guide, -1) {
		for _, method := range guideMethodRe.FindAllStringSubmatch(row[2], -1) {
			add(method[1], row[1])
		}
	}
	for _, row := range guideActionRowRe.FindAllStringSubmatch(guide, -1) {
		add(row[1], row[2])
	}
	if len(out) == 0 {
		t.Fatalf("no operations such as %s found in %s", http.MethodGet, coverageGuidePath)
	}
	return out
}

func readDoc(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
