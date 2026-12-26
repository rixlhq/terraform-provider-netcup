package scptasks_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scp/scptasks"
)

func TestScpTasksDataSource_OnRollbackDeprecated(t *testing.T) {
	t.Parallel()
	s := scptasks.ScpTasksDataSourceSchema(context.Background())
	tasks, ok := s.Attributes["scp_tasks"].(schema.SetNestedAttribute)
	if !ok {
		t.Fatalf("scp_tasks expected SetNestedAttribute, got %T", s.Attributes["scp_tasks"])
	}
	attr, ok := tasks.NestedObject.Attributes["on_rollback"]
	if !ok {
		t.Fatal("on_rollback attribute missing")
	}
	dep := attr.GetDeprecationMessage()
	if !strings.Contains(dep, "state") || !strings.Contains(dep, "ROLLBACK") {
		t.Fatalf("unexpected deprecation message: %q", dep)
	}
}
