//nolint:testpackage // Exercises unexported token exchange helpers.
package provider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestValidateTokenURL(t *testing.T) {
	t.Parallel()

	valid := []string{
		"https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/token",
		"http://127.0.0.1:8080/token",
	}
	for _, u := range valid {
		if err := validateTokenURL(u); err != nil {
			t.Errorf("validateTokenURL(%q) unexpected error: %v", u, err)
		}
	}

	invalid := []string{
		"",
		"ftp://example.com/token",
		"https:///token",
		"https://user:pass@example.com/token",
		"https://example.com/token?foo=bar",
		"https://example.com/token?",
		"https://example.com/token#frag",
		"https://example.com/token#",
	}
	for _, u := range invalid {
		if err := validateTokenURL(u); err == nil {
			t.Errorf("validateTokenURL(%q) expected error, got nil", u)
		}
	}
}

func TestDoTokenExchangeRejectsRedirect(t *testing.T) {
	t.Parallel()

	var targetCalled atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalled.Store(true)
		_, _ = w.Write([]byte(`{"access_token":"leaked"}`))
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	req, err := tokenRequest(t.Context(), redirector.URL, "scp", "refresh")
	if err != nil {
		t.Fatalf("tokenRequest: %v", err)
	}
	if _, err := doTokenExchange(req); err == nil {
		t.Fatal("expected redirect error, got nil")
	}
	if targetCalled.Load() {
		t.Fatal("redirect target must not be called")
	}
}

func TestDoTokenExchangeRejectsMissingAccessToken(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"expires_in":300,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	req, err := tokenRequest(t.Context(), srv.URL, "scp", "refresh")
	if err != nil {
		t.Fatalf("tokenRequest: %v", err)
	}
	_, err = doTokenExchange(req)
	if err == nil || !strings.Contains(err.Error(), "access_token") {
		t.Fatalf("expected missing access_token error, got %v", err)
	}
}
