package clouddnsclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Domain identifies a domain visible to the CloudDNS API key.
type Domain struct {
	ID           int64  `json:"id"`
	FQDN         string `json:"fqdn"`
	IsDNSManaged bool   `json:"isDnsManaged"`
}

// Revision describes a zone revision. Drafts may have a null serial.
type Revision struct {
	Identifier string `json:"identifier"`
	State      string `json:"state"`
	Serial     *int64 `json:"serial"`
}

// RecordInput uses the API's DNS presentation format; MX priority belongs in RData.
type RecordInput struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	RData string `json:"rdata"`
	TTL   int64  `json:"ttl"`
}

// Record describes a record in a revision. System records may have no TTL.
type Record struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	RData      string `json:"rdata"`
	TTL        *int64 `json:"ttl"`
	Immutable  bool   `json:"immutable"`
}

// Domains returns all pages of the domain list.
func (c *Client) Domains(ctx context.Context) ([]Domain, error) {
	return list[Domain](ctx, c, "/v1/domain")
}

// Revisions returns all revisions without assuming server ordering. It returns
// ErrDomainNotFound when the domain itself is gone.
func (c *Client) Revisions(ctx context.Context, domainID int64) ([]Revision, error) {
	revisions, err := pages[Revision](ctx, c, domainPath(domainID)+"/dns/revision")
	if !isNotFound(err) {
		return revisions, err
	}
	// A 404 alone does not prove absence, so confirm against the domain list.
	domains, err := list[Domain](ctx, c, "/v1/domain?domainId="+strconv.FormatInt(domainID, 10))
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(domains, func(domain Domain) bool { return domain.ID == domainID }) {
		return nil, nil
	}
	return nil, fmt.Errorf("domain %d: %w", domainID, ErrDomainNotFound)
}

// Records returns the records in a specific revision.
func (c *Client) Records(ctx context.Context, domainID int64, revisionID string) ([]Record, error) {
	return list[Record](ctx, c, domainPath(domainID)+"/dns/revision/"+url.PathEscape(revisionID)+"/record")
}

// ChangeRecords atomically changes only the supplied records and commits the revision.
// Strict mode prevents silently ignoring a missing delete or an existing create.
func (c *Client) ChangeRecords(ctx context.Context, domainID int64, create, remove []RecordInput) (Revision, error) {
	body := struct {
		AutoCommit bool          `json:"autoCommit"`
		Strict     bool          `json:"strict"`
		Create     []RecordInput `json:"create,omitempty"`
		Delete     []RecordInput `json:"delete,omitempty"`
	}{AutoCommit: true, Strict: true, Create: create, Delete: remove}
	result, err := c.request(ctx, http.MethodPost, domainPath(domainID)+"/changeset", body)
	if err != nil {
		return Revision{}, err
	}
	var revision Revision
	if err = json.Unmarshal(result.Result, &revision); err != nil {
		return revision, fmt.Errorf("decode CloudDNS revision: %w", err)
	}
	if revision.Identifier == "" {
		return revision, errors.New("CloudDNS changeset returned no revision identifier")
	}
	return revision, nil
}

func domainPath(id int64) string { return "/v1/domain/" + strconv.FormatInt(id, 10) }

// list returns all pages; the API answers 404 instead of an empty first page.
func list[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	all, err := pages[T](ctx, c, path)
	if isNotFound(err) {
		return nil, nil
	}
	return all, err
}

func isNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// pages returns all pages and reports a 404 only for the first one.
func pages[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var all []T
	for page := 1; ; {
		requestPath := path
		if page > 1 {
			separator := "?"
			if strings.Contains(path, "?") {
				separator = "&"
			}
			requestPath += separator + "page=" + strconv.Itoa(page)
		}
		response, err := c.request(ctx, http.MethodGet, requestPath, nil)
		if err != nil {
			if page > 1 && isNotFound(err) {
				// Keep a vanished later page from looking like a missing list.
				return nil, fmt.Errorf("CloudDNS page %d disappeared: %s", page, err.Error())
			}
			return nil, err
		}
		var entries []T
		if err = json.Unmarshal(response.Result, &entries); err != nil {
			return nil, fmt.Errorf("decode CloudDNS list: %w", err)
		}
		all = append(all, entries...)
		if response.Meta == nil || response.Meta.Pagination == nil || response.Meta.Pagination.NextPage == 0 {
			return all, nil
		}
		next := response.Meta.Pagination.NextPage
		if next > 100000 {
			return nil, fmt.Errorf("invalid CloudDNS pagination: next page %d after %d", next, page)
		}
		if next <= page {
			// netcup reports nextPage equal to the current page (rather than
			// omitting it) once the last page has been reached, so a
			// single-page result returns nextPage 1 after page 1.
			return all, nil
		}
		page = next
	}
}
