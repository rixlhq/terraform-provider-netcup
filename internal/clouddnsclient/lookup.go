package clouddnsclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// DomainByFQDN returns the domain whose name equals fqdn, ignoring case and a
// trailing dot. It returns ErrDomainNotFound when no visible domain matches.
func (c *Client) DomainByFQDN(ctx context.Context, fqdn string) (Domain, error) {
	name := strings.TrimSuffix(fqdn, ".")
	domains, err := list[Domain](ctx, c, "/v1/domain?fqdn="+url.QueryEscape(strings.ToLower(name)))
	if err != nil {
		return Domain{}, err
	}
	for _, domain := range domains {
		if strings.EqualFold(strings.TrimSuffix(domain.FQDN, "."), name) {
			return domain, nil
		}
	}
	return Domain{}, fmt.Errorf("%q: %w", fqdn, ErrDomainNotFound)
}

// RecordTypes returns the DNS record types CloudDNS reports, in API order.
func (c *Client) RecordTypes(ctx context.Context) ([]string, error) {
	response, err := c.request(ctx, http.MethodGet, "/v1/dns/recordType", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Type []json.RawMessage `json:"type"`
	}
	if err = json.Unmarshal(response.Result, &result); err != nil {
		return nil, fmt.Errorf("decode CloudDNS record types: %w", err)
	}
	if result.Type == nil {
		return nil, errors.New("CloudDNS record type response has no type list")
	}
	names := make([]string, 0, len(result.Type))
	for _, item := range result.Type {
		name, err := recordTypeName(item)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// recordTypeName accepts a string or an object naming the type, because the
// specification leaves the array items untyped.
func recordTypeName(item json.RawMessage) (string, error) {
	var name string
	if err := json.Unmarshal(item, &name); err == nil && name != "" {
		return name, nil
	}
	var object struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(item, &object); err == nil {
		if object.Name != "" {
			return object.Name, nil
		}
		if object.Type != "" {
			return object.Type, nil
		}
	}
	return "", fmt.Errorf("unsupported CloudDNS record type entry: %s", item)
}
