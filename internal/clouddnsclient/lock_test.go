package clouddnsclient_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

func lockClient(t *testing.T) *clouddnsclient.Client {
	t.Helper()
	c, err := clouddnsclient.New("key", "https://"+t.Name()+".example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCloudDNSLockSerializesDomain(t *testing.T) {
	t.Parallel()
	first, second := lockClient(t), lockClient(t)
	var active, overlaps atomic.Int32
	var wg sync.WaitGroup
	for i := range 20 {
		c := first
		if i%2 == 0 {
			c = second
		}
		wg.Go(func() {
			unlock, err := c.LockDomain(t.Context(), 42)
			if err != nil {
				t.Error(err)
				return
			}
			defer unlock()
			if active.Add(1) != 1 {
				overlaps.Add(1)
			}
			time.Sleep(time.Millisecond)
			active.Add(-1)
		})
	}
	wg.Wait()
	if overlaps.Load() != 0 {
		t.Fatalf("%d concurrent holders of one domain lock", overlaps.Load())
	}
}

func TestCloudDNSLockScopeAndCancellation(t *testing.T) {
	t.Parallel()
	c := lockClient(t)
	unlock, err := c.LockDomain(t.Context(), 42)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.LockDomain(ctx, 42); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiting error=%v", err)
	}
	other, err := c.LockDomain(t.Context(), 43)
	if err != nil {
		t.Fatalf("another domain is blocked: %v", err)
	}
	other()
	unlock()
	again, err := c.LockDomain(t.Context(), 42)
	if err != nil {
		t.Fatal(err)
	}
	again()
}

func TestCloudDNSNilClient(t *testing.T) {
	t.Parallel()
	var c *clouddnsclient.Client
	if _, err := c.Domains(t.Context()); !errors.Is(err, clouddnsclient.ErrNotConfigured) {
		t.Fatalf("error=%v", err)
	}
	if _, err := c.LockDomain(t.Context(), 42); !errors.Is(err, clouddnsclient.ErrNotConfigured) {
		t.Fatalf("error=%v", err)
	}
}
