package scpclient

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	logKeyMethod     = "method"
	logKeyPath       = "path"
	logKeyStatus     = "status"
	logKeyError      = "error"
	logKeyAttempt    = "attempt"
	maxRetryAfterSec = 60
)

func (c *Client) doWithRetry(ctx context.Context, method, path string, query url.Values, body []byte) ([]byte, error) {
	if c == nil {
		return nil, ErrNotConfigured
	}
	return c.retryLoop(ctx, method, path, query, body)
}

func (c *Client) retryLoop(ctx context.Context, method, path string, query url.Values, body []byte) ([]byte, error) {
	backoff := initialBackoff
	var nextWait time.Duration
	var lastErr error

	for attempt := range maxRetries {
		if attempt > 0 {
			wait := nextWait
			if wait <= 0 {
				wait = backoff
				backoff = nextBackoff(backoff)
			}
			nextWait = 0
			tflog.Debug(ctx, "retrying SCP request", map[string]any{
				logKeyMethod:  method,
				logKeyPath:    path,
				logKeyAttempt: attempt,
			})
			if err := backoffWait(ctx, wait); err != nil {
				return nil, err
			}
		}

		accessToken := c.currentAccessToken()
		bodyBytes, headers, status, err := c.do(ctx, method, path, query, body, accessToken)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !retrySafe(method) {
				return nil, fmt.Errorf("scp request outcome may be uncertain; not automatically retrying %s: %w", method, err)
			}
			lastErr = err
			tflog.Warn(ctx, "SCP request failed, will retry", map[string]any{
				logKeyMethod:  method,
				logKeyPath:    path,
				logKeyError:   err.Error(),
				logKeyAttempt: attempt + 1,
			})
			continue
		}

		res, retry, retryAfter, err := c.handleResult(ctx, method, path, bodyBytes, headers, status, accessToken)
		if !retry {
			return res, err
		}
		nextWait = retryAfter
		lastErr = err
	}

	return nil, fmt.Errorf("scp request %s %s failed after %d attempts: %w", method, path, maxRetries, lastErr)
}

func (c *Client) handleResult(ctx context.Context, method, path string, body []byte, headers http.Header, status int, accessToken string) ([]byte, bool, time.Duration, error) {
	switch {
	case status == http.StatusAccepted:
		tflog.Debug(ctx, "SCP request returned 202, waiting for task", map[string]any{
			logKeyMethod: method,
			logKeyPath:   path,
		})
		taskResult, err := c.waitForTask(ctx, body)
		if err != nil {
			return nil, false, 0, err
		}
		// Some endpoints return the created object in the task result.
		// Return it when present so callers can derive a stable id.
		if taskResult != nil {
			return taskResult, false, 0, nil
		}
		// Otherwise callers perform a read-back.
		return nil, false, 0, nil
	case status == http.StatusUnauthorized:
		retry, err := c.refresh(ctx, accessToken)
		if err != nil {
			return nil, false, 0, fmt.Errorf("token refresh failed: %w", err)
		}
		return nil, retry, 0, &APIError{StatusCode: status, Body: string(body)}
	case status == http.StatusTooManyRequests || status >= 500:
		if !retrySafe(method) {
			return nil, false, 0, &APIError{StatusCode: status, Body: string(body)}
		}
		tflog.Warn(ctx, "SCP request returned retryable status, will retry", map[string]any{
			logKeyMethod: method,
			logKeyPath:   path,
			logKeyStatus: status,
		})
		var wait time.Duration
		if status == http.StatusTooManyRequests {
			wait = parseRetryAfter(headers)
		}
		return nil, true, wait, &APIError{StatusCode: status, Body: string(body)}
	case status >= 300:
		return nil, false, 0, &APIError{StatusCode: status, Body: string(body)}
	default:
		return body, false, 0, nil
	}
}

func parseRetryAfter(headers http.Header) time.Duration {
	if headers == nil {
		return 0
	}
	raw := strings.TrimSpace(headers.Get("Retry-After"))
	if raw == "" {
		return 0
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs <= 0 {
		return 0
	}
	if secs > maxRetryAfterSec {
		secs = maxRetryAfterSec
	}
	return time.Duration(secs) * time.Second
}

func backoffWait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func nextBackoff(current time.Duration) time.Duration {
	return time.Duration(math.Min(float64(current)*2, float64(30*time.Second)))
}

// Only methods with idempotent semantics may be replayed after an ambiguous
// transport error or server failure. POST/PATCH actions have no idempotency key.
func retrySafe(method string) bool {
	return method == http.MethodGet || method == http.MethodPut || method == http.MethodDelete
}
