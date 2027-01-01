package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	sampleBaseline = `{
  "openapi": "3.1.0",
  "info": {"title": "SCP REST API", "version": "2026.1201.000000"},
  "paths": {
    "/api/v1/servers": {
      "get": {
        "summary": "List servers",
        "parameters": [
          {"name": "limit", "in": "query", "required": false, "schema": {"type": "integer", "maximum": 100}}
        ],
        "responses": {"200": {"description": "OK"}}
      }
    },
    "/api/v1/old": {
      "delete": {"summary": "Old endpoint", "responses": {"204": {"description": "Deleted"}}}
    }
  },
  "components": {
    "schemas": {
      "Server": {
        "type": "object",
        "required": ["id"],
        "properties": {
          "id": {"type": "integer"},
          "legacyName": {"type": "string"},
          "state": {"type": "string", "enum": ["RUNNING", "STOPPED"]}
        }
      }
    }
  }
}`

	sampleReordered = `{
  "paths": {
    "/api/v1/old": {"delete": {"responses": {"204": {"description": "Deleted"}}, "summary": "Old endpoint"}},
    "/api/v1/servers": {
      "get": {
        "responses": {"200": {"description": "OK"}},
        "parameters": [
          {"schema": {"maximum": 100, "type": "integer"}, "required": false, "in": "query", "name": "limit"}
        ],
        "summary": "List servers"
      }
    }
  },
  "components": {
    "schemas": {
      "Server": {
        "properties": {
          "state": {"enum": ["RUNNING", "STOPPED"], "type": "string"},
          "legacyName": {"type": "string"},
          "id": {"type": "integer"}
        },
        "required": ["id"],
        "type": "object"
      }
    }
  },
  "info": {"version": "2026.1222.151737", "title": "SCP REST API"},
  "openapi": "3.1.0"
}`

	sampleDrifted = `{
  "openapi": "3.1.0",
  "info": {"title": "SCP REST API", "version": "2026.1230.010203"},
  "paths": {
    "/api/v1/servers": {
      "get": {
        "summary": "List servers",
        "deprecated": true,
        "parameters": [
          {"name": "limit", "in": "query", "required": false, "schema": {"type": "integer", "maximum": 50}}
        ],
        "responses": {"200": {"description": "OK"}}
      }
    },
    "/api/v1/servers/{id}/metrics": {
      "get": {"summary": "Get metrics", "responses": {"200": {"description": "OK"}}}
    }
  },
  "components": {
    "schemas": {
      "Server": {
        "type": "object",
        "required": ["id", "hostname"],
        "properties": {
          "id": {"type": "integer"},
          "hostname": {"type": "string"},
          "state": {"type": "string", "enum": ["RUNNING", "STOPPED", "SUSPENDED"], "deprecated": true}
        }
      }
    }
  }
}`
)

func TestDiffVersionOnlyBumpAndKeyOrder(t *testing.T) {
	report, err := diffSpecs([]byte(sampleBaseline), []byte(sampleReordered))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if report.HasDrift {
		t.Fatalf("expected no drift for version-only bump, got: %s", renderMarkdown(report))
	}
	if report.LiveVersion != "2026.1222.151737" {
		t.Fatalf("expected live version 2026.1222.151737, got %q", report.LiveVersion)
	}
}

func TestDiffEndpointsAndConstraintsAndEnums(t *testing.T) {
	report, err := diffSpecs([]byte(sampleBaseline), []byte(sampleDrifted))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if !report.HasDrift {
		t.Fatal("expected drift to be detected")
	}

	assertContains(t, report.AddedEndpoints, "GET /api/v1/servers/{id}/metrics")
	assertContains(t, report.RemovedEndpoints, "DELETE /api/v1/old")

	md := renderMarkdown(report)
	assertReportContains(t, md,
		apiProfiles()[apiSCP].marker,
		"<!-- openapi-drift-fingerprint:"+reportFingerprint(report)+" -->",
		"2026.1230.010203",
		"GET /api/v1/servers/{id}/metrics",
		"DELETE /api/v1/old",
		"marked deprecated",
		"constraint `maximum` changed: `100` -> `50`",
		"Property `hostname` added",
		"Property `legacyName` removed",
		"Property `state`: marked deprecated",
		"enum values added: `\"SUSPENDED\"`",
		"required fields added: `hostname`",
	)
}

func TestDiffOtherTopLevelChanges(t *testing.T) {
	live := strings.Replace(sampleBaseline, `"title": "SCP REST API"`, `"title": "SCP API v2"`, 1)
	report, err := diffSpecs([]byte(sampleBaseline), []byte(live))
	if err != nil {
		t.Fatalf("diffSpecs failed: %v", err)
	}
	if !report.HasDrift {
		t.Fatal("expected drift when info.title changes")
	}
	assertContains(t, report.OtherChanges, "Top-level `info` changed")
}

func assertContains(t *testing.T, items []string, want string) {
	t.Helper()
	if !slices.Contains(items, want) {
		t.Fatalf("expected %q in %v", want, items)
	}
}

func assertReportContains(t *testing.T, report string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(report, want) {
			t.Errorf("expected report to contain %q\nfull report:\n%s", want, report)
		}
	}
}
