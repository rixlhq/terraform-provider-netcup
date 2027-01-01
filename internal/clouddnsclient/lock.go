package clouddnsclient

import (
	"context"
	"fmt"
	"strconv"
	"sync"
)

// domainLocks is shared by all clients so that provider aliases pointing at the
// same API also serialize their changes. Values are one-slot semaphores.
var domainLocks sync.Map

// LockDomain serializes changes to one domain within this process. Hold the lock
// from the check of the existing zone until the change has been committed.
// Call the returned function to release it.
func (c *Client) LockDomain(ctx context.Context, domainID int64) (func(), error) {
	if c == nil {
		return nil, ErrNotConfigured
	}
	value, _ := domainLocks.LoadOrStore(c.baseURL+"/"+strconv.FormatInt(domainID, 10), make(chan struct{}, 1))
	slot, ok := value.(chan struct{})
	if !ok {
		return nil, fmt.Errorf("unexpected CloudDNS domain lock type %T", value)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("wait for CloudDNS domain lock: %w", err)
	}
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for CloudDNS domain lock: %w", ctx.Err())
	}
}
