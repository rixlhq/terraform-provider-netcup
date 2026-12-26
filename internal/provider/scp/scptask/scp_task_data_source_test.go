package scptask_test

import (
	"context"
	"strings"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scptask"
)

func TestScpTaskDataSource_OnRollbackDeprecated(t *testing.T) {
	t.Parallel()
	s := scptask.ScpTaskDataSourceSchema(context.Background())
	attr, ok := s.Attributes["on_rollback"]
	if !ok {
		t.Fatal("on_rollback attribute missing")
	}
	dep := attr.GetDeprecationMessage()
	if !strings.Contains(dep, "state") || !strings.Contains(dep, "ROLLBACK") {
		t.Fatalf("unexpected deprecation message: %q", dep)
	}
}
