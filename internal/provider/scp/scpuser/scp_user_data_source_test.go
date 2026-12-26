package scpuser_test

import (
	"context"
	"strings"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuser"
)

func TestScpUserDataSource_SecureModeDeprecated(t *testing.T) {
	t.Parallel()
	s := scpuser.ScpUserDataSourceSchema(context.Background())
	attr, ok := s.Attributes["secure_mode"]
	if !ok {
		t.Fatal("secure_mode attribute missing")
	}
	dep := attr.GetDeprecationMessage()
	if !strings.Contains(dep, "passwordless_mode") || !strings.Contains(dep, "Removed") {
		t.Fatalf("unexpected deprecation message: %q", dep)
	}
}
