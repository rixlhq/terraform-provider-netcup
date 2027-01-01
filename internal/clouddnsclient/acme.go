package clouddnsclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// ErrChallengeNotFound reports an ACME challenge that does not exist.
var ErrChallengeNotFound = errors.New("CloudDNS ACME challenge does not exist")

// ACMEChallenge is one DNS-01 challenge of a domain.
type ACMEChallenge struct {
	Scope  string `json:"scope"`
	FQDN   string `json:"fqdn"`
	Value  string `json:"value"`
	Status string `json:"status"`
}

// CreateACMEChallenge publishes a challenge. The scope is "@" or a hostname relative to the zone.
// It returns ErrChallengeNotFound if the request succeeded without returning the challenge.
func (c *Client) CreateACMEChallenge(ctx context.Context, domainID int64, scope, value string) (ACMEChallenge, error) {
	body := struct {
		Scope string `json:"scope"`
		Value string `json:"value"`
	}{Scope: scope, Value: value}
	response, err := c.request(ctx, http.MethodPost, domainPath(domainID)+"/acme/challenge", body)
	if err != nil {
		return ACMEChallenge{}, err
	}
	return findACMEChallenge(response, scope, value)
}

// ACMEChallenge reads one challenge and returns ErrChallengeNotFound when it is absent.
func (c *Client) ACMEChallenge(ctx context.Context, domainID int64, scope, value string) (ACMEChallenge, error) {
	response, err := c.request(ctx, http.MethodGet, challengePath(domainID, scope, value), nil)
	if isNotFound(err) {
		return ACMEChallenge{}, ErrChallengeNotFound
	}
	if err != nil {
		return ACMEChallenge{}, err
	}
	return findACMEChallenge(response, scope, value)
}

// DeleteACMEChallenge removes a challenge. An absent challenge is not an error.
func (c *Client) DeleteACMEChallenge(ctx context.Context, domainID int64, scope, value string) error {
	_, err := c.request(ctx, http.MethodDelete, challengePath(domainID, scope, value), nil)
	if isNotFound(err) {
		return nil
	}
	return err
}

func challengePath(domainID int64, scope, value string) string {
	return domainPath(domainID) + "/acme/challenge/" + url.PathEscape(scope) + "/" + url.PathEscape(value)
}

func findACMEChallenge(response envelope, scope, value string) (ACMEChallenge, error) {
	var challenges []ACMEChallenge
	if err := json.Unmarshal(response.Result, &challenges); err != nil {
		return ACMEChallenge{}, fmt.Errorf("decode CloudDNS ACME challenge: %w", err)
	}
	index := slices.IndexFunc(challenges, func(challenge ACMEChallenge) bool {
		return strings.EqualFold(challenge.Scope, scope) && challenge.Value == value
	})
	if index < 0 {
		return ACMEChallenge{}, ErrChallengeNotFound
	}
	return challenges[index], nil
}
