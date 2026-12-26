package scptask_test

import (
	"context"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scptask"
)

func TestScpTaskDataSource_OnRollbackRemoved(t *testing.T) {
	t.Parallel()
	s := scptask.ScpTaskDataSourceSchema(context.Background())
	if _, ok := s.Attributes["on_rollback"]; ok {
		t.Fatal("on_rollback attribute must be removed")
	}
}
