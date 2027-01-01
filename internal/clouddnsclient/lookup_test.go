package clouddnsclient_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

func staticClient(t *testing.T, body string) *clouddnsclient.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, body)
	}))
	t.Cleanup(server.Close)
	c, err := clouddnsclient.New("key", server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCloudDNSDomainByFQDN(t *testing.T) {
	t.Parallel()
	c := staticClient(t, `{"success":true,"result":[{"id":1,"fqdn":"sub.example.com"},{"id":42,"fqdn":"Example.COM."}]}`)
	domain, err := c.DomainByFQDN(t.Context(), "example.com")
	if err != nil || domain.ID != 42 {
		t.Fatalf("domain=%+v error=%v", domain, err)
	}
	if _, err := c.DomainByFQDN(t.Context(), "example.org"); !errors.Is(err, clouddnsclient.ErrDomainNotFound) {
		t.Fatalf("error=%v", err)
	}
}

func TestCloudDNSRecordTypes(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, result string
		want         []string
		fails        bool
	}{
		{"strings", `{"type":["A","AAAA"]}`, []string{"A", "AAAA"}, false},
		{"objects", `{"type":[{"name":"MX"},{"type":"TXT"}]}`, []string{"MX", "TXT"}, false},
		{"empty", `{"type":[]}`, []string{}, false},
		{"number", `{"type":[1]}`, nil, true},
		{"null item", `{"type":[null]}`, nil, true},
		{"missing list", `{}`, nil, true},
		{"array result", `["A"]`, nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := staticClient(t, `{"success":true,"result":`+test.result+`}`).RecordTypes(t.Context())
			if (err != nil) != test.fails || !slices.Equal(got, test.want) {
				t.Fatalf("types=%v error=%v", got, err)
			}
		})
	}
}
