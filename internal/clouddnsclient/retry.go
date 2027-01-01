package clouddnsclient

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	maxAttempts    = 4
	initialBackoff = 200 * time.Millisecond
	maxRetryAfter  = 30 * time.Second
)

// retryHint tells the retry loop whether a failed attempt may be repeated.
type retryHint struct {
	retry bool
	after time.Duration
}

// SetRetryBackoff overrides the delay before the first retry of a read.
// The delay doubles for every further retry.
func (c *Client) SetRetryBackoff(initial time.Duration) { c.backoff = initial }

// getWithRetry repeats reads on transport errors, HTTP 429 and HTTP 5xx.
// Writes must not go through here: CloudDNS POST and DELETE are not idempotent.
func (c *Client) getWithRetry(ctx context.Context, path string) (envelope, error) {
	backoff := c.backoff
	for attempt := 1; ; attempt++ {
		result, hint, err := c.attempt(ctx, http.MethodGet, path, nil)
		if err == nil || !hint.retry {
			return result, err
		}
		if attempt == maxAttempts {
			return result, fmt.Errorf("after %d attempts: %w", attempt, err)
		}
		wait := backoff
		if hint.after > 0 {
			wait = hint.after
		}
		backoff *= 2
		tflog.Debug(ctx, "retrying CloudDNS request", map[string]any{"path": path, "attempt": attempt, "wait": wait.String()})
		select {
		case <-ctx.Done():
			return envelope{}, fmt.Errorf("CloudDNS retry: %w (last error: %s)", ctx.Err(), err.Error())
		case <-time.After(wait):
		}
	}
}

// parseRetryAfter accepts delay seconds or an HTTP date and caps the result.
func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		return time.Duration(max(0, min(seconds, int64(maxRetryAfter/time.Second)))) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return max(0, min(time.Until(date), maxRetryAfter))
}
