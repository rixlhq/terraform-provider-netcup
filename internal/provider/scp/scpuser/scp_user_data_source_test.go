package scpuser_test

import (
	"context"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scpuser"
)

func TestScpUserDataSource_SecureModeRemoved(t *testing.T) {
	t.Parallel()
	s := scpuser.ScpUserDataSourceSchema(context.Background())
	if _, ok := s.Attributes["secure_mode"]; ok {
		t.Fatal("secure_mode attribute must be removed")
	}
}
