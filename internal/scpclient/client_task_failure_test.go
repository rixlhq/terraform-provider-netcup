package scpclient_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

func taskClient(t *testing.T, accepted, polled string) *scpclient.Client {
	t.Helper()
	return scpclient.New("token", "", "https://scp.invalid", &http.Client{Transport: retryTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			return retryResponse(http.StatusOK, polled), nil
		}
		return retryResponse(http.StatusAccepted, accepted), nil
	})})
}

func TestTaskFailureReportsResponseError(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ task, want string }{
		"response error": {`{"uuid":"u","state":"ERROR","message":null,"responseError":{"code":"disk.full","message":"no space left"}}`, "no space left; code disk.full"},
		"message only":   {`{"uuid":"u","state":"ROLLBACK","message":"rolled back"}`, "rolled back"},
		"no details":     {`{"uuid":"u","state":"CANCELED"}`, "no reason reported"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := taskClient(t, tc.task, "").Post(t.Context(), "/api/v1/servers/1/image", nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestTaskWaitEnds(t *testing.T) {
	t.Parallel()
	const pending = `{"uuid":"u","state":"RUNNING"}`

	t.Run("timeout", func(t *testing.T) {
		t.Parallel()
		c := taskClient(t, pending, pending)
		c.SetTaskTimeout(10 * time.Millisecond)
		_, err := c.Post(t.Context(), "/api/v1/servers/1/image", nil)
		if err == nil || !strings.Contains(err.Error(), "scp_task_timeout") {
			t.Fatalf("timeout error should point to scp_task_timeout, got %v", err)
		}
	})
	t.Run("canceled", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancel()
		_, err := taskClient(t, pending, pending).Post(ctx, "/api/v1/servers/1/image", nil)
		if err == nil || !strings.Contains(err.Error(), "may still be running") {
			t.Fatalf("expected an interruption error, got %v", err)
		}
	})
}
