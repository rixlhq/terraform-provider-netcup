package scptasks_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scptasks"
)

func TestScpTasksDataSource_OnRollbackRemoved(t *testing.T) {
	t.Parallel()
	s := scptasks.ScpTasksDataSourceSchema(context.Background())
	tasks, ok := s.Attributes["scp_tasks"].(schema.SetNestedAttribute)
	if !ok {
		t.Fatalf("scp_tasks expected SetNestedAttribute, got %T", s.Attributes["scp_tasks"])
	}
	if _, ok := tasks.NestedObject.Attributes["on_rollback"]; ok {
		t.Fatal("on_rollback attribute must be removed")
	}
}
