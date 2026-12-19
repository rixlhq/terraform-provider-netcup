package clouddnsclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

func TestCloudDNSSafety(t *testing.T) {
	t.Parallel()
	t.Run("invalid configuration", testCloudDNSInvalidConfiguration)
	t.Run("cancelled context", testCloudDNSCancelledContext)
	t.Run("single page reports same next page", testCloudDNSSinglePageSameNext)
	t.Run("nonadvancing next page terminates", testCloudDNSNonAdvancingNext)
	t.Run("runaway next page", testCloudDNSRunawayNext)
	t.Run("no redirects", testNoRedirect)
}

func testCloudDNSInvalidConfiguration(t *testing.T) {
	t.Parallel()
	for _, base := range []string{"https://user:pass@example.com", "file:///tmp/api", "https://example.com?key=secret"} {
		if _, err := clouddnsclient.New("key", base, nil); err == nil {
			t.Errorf("accepted %s", base)
		}
	}
	if _, err := clouddnsclient.New("", "", nil); err == nil {
		t.Error("accepted empty key")
	}
}

func testCloudDNSCancelledContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c, err := clouddnsclient.New("key", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}

func testCloudDNSSinglePageSameNext(t *testing.T) {
	t.Parallel()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, `{"success":true,"result":[{"id":1,"fqdn":"example.com","isDnsManaged":true}],"meta":{"pagination":{"page":1,"perPage":50,"totalEntries":7,"previousPage":1,"nextPage":1,"lastPage":1}}}`)
	}))
	defer s.Close()
	c, err := clouddnsclient.New("key", s.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	domains, err := c.Domains(t.Context())
	if err != nil {
		t.Fatalf("single-page result should not error: %v", err)
	}
	if len(domains) != 1 || domains[0].ID != 1 {
		t.Fatalf("domains: %+v", domains)
	}
}

func testCloudDNSNonAdvancingNext(t *testing.T) {
	t.Parallel()
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		reply(t, w, `{"success":true,"result":[],"meta":{"pagination":{"nextPage":1}}}`)
	}))
	defer s.Close()
	c, err := clouddnsclient.New("key", s.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains(t.Context()); err != nil {
		t.Fatalf("nonadvancing page should terminate: %v", err)
	}
	if calls != 1 {
		t.Fatalf("requests=%d, want one", calls)
	}
}

func testCloudDNSRunawayNext(t *testing.T) {
	t.Parallel()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, `{"success":true,"result":[],"meta":{"pagination":{"nextPage":100001}}}`)
	}))
	defer s.Close()
	c, err := clouddnsclient.New("key", s.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains(t.Context()); err == nil {
		t.Fatal("accepted runaway page")
	}
}

func testNoRedirect(t *testing.T) {
	t.Helper()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("redirect followed")
		reply(t, w, `{"success":true,"result":[]}`)
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	c, err := clouddnsclient.New("key", source.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains(t.Context()); err == nil {
		t.Fatal("accepted redirect")
	}
}
