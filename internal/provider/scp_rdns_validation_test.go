//nolint:testpackage // Exercises unexported rDNS validation helpers.
package provider

import (
	"strings"
	"testing"
)

func TestValidateRdnsIP(t *testing.T) {
	t.Parallel()

	valid := []struct{ ver, ip string }{
		{"ipv4", "192.0.2.10"},
		{"ipv4", "1.2.3.4"},
		{"ipv6", "2001:db8::10"},
		{"ipv6", "::1"},
		{"ipv6", "fe80::1%eth0"},
		{"ipv6", "::ffff:192.0.2.1"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.ver+"/"+tc.ip, func(t *testing.T) {
			t.Parallel()
			if err := validateRdnsIP(tc.ver, tc.ip); err != nil {
				t.Fatalf("unexpected error for (%s, %s): %v", tc.ver, tc.ip, err)
			}
		})
	}

	invalid := []struct{ ver, ip string }{
		{"ipv4", "2001:db8::10"},
		{"ipv4", "999.0.0.1"},
		{"ipv4", "192.0.2.1/24"},
		{"ipv4", "not-an-ip"},
		{"ipv6", "192.0.2.10"},
		{"ipv6", "2001:db8::/32"},
		{"ipv6", "gggg::1"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.ver+"/"+tc.ip, func(t *testing.T) {
			t.Parallel()
			if err := validateRdnsIP(tc.ver, tc.ip); err == nil {
				t.Fatalf("expected error for (%s, %s), got nil", tc.ver, tc.ip)
			}
		})
	}
}

func TestValidateRdnsHostname(t *testing.T) {
	t.Parallel()

	valid := []string{
		"host.example.com",
		"sub-1.host-2.example.museum",
		"a.de",
		strings.Repeat("a", 63) + ".example.com",
		strings.Repeat("a.", 124) + "a.com", // 253 chars (max)
	}
	for _, host := range valid {
		t.Run("valid/"+host, func(t *testing.T) {
			t.Parallel()
			if err := validateRdnsHostname(host); err != nil {
				t.Fatalf("unexpected error for %q: %v", host, err)
			}
		})
	}

	invalid := []string{
		"",
		"localhost",
		"-bad.example.com",
		"bad-.example.com",
		"host.example.com.",
		"host..example.com",
		"host_1.example.com",
		"host.example.c",
		"host.example.123",
		strings.Repeat("a", 64) + ".example.com",
		strings.Repeat("a.", 124) + "ab.com", // 254 chars
		strings.Repeat("a", 250) + ".com",
	}
	for _, host := range invalid {
		t.Run("invalid/"+host, func(t *testing.T) {
			t.Parallel()
			if err := validateRdnsHostname(host); err == nil {
				t.Fatalf("expected error for %q, got nil", host)
			}
		})
	}
}
