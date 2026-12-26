package scpclient

import "time"

// HTTPClientTimeoutForTest exposes the configured HTTP client timeout for tests.
func (c *Client) HTTPClientTimeoutForTest() time.Duration {
	return c.httpClient.Timeout
}
