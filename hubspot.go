package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// baseURL is the HubSpot CRM API root. The Private App access token is injected
// as HUBSPOT_TOKEN and sent as a bearer token on every request.
// baseURL is a var (not const) so tests can point the client at a stub server.
var baseURL = "https://api.hubapi.com"

const httpTimeout = 30 * time.Second

// client issues authenticated requests to the HubSpot API. The CRM v3 object
// API is uniform across object types (contacts, companies, deals, notes,
// tickets, tasks, and custom objects), so one generic client serves them all.
type client struct {
	token string
	http  *http.Client
}

func newClient() (*client, error) {
	tok := strings.TrimSpace(os.Getenv("HUBSPOT_TOKEN"))
	if tok == "" {
		return nil, fmt.Errorf("not configured: HUBSPOT_TOKEN is empty — create a Private App in HubSpot and paste its access token in settings")
	}
	return &client{token: tok, http: &http.Client{Timeout: httpTimeout}}, nil
}

// do performs a request and decodes a JSON response. A nil body skips encoding;
// a nil out skips decoding. Non-2xx responses return the HubSpot error message.
func (c *client) do(ctx context.Context, method, path string, body, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("hubspot %s: %s", resp.Status, hubspotError(data))
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// hubspotError pulls the human message out of a HubSpot error body, falling
// back to the raw payload.
func hubspotError(data []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &e) == nil && e.Message != "" {
		return e.Message
	}
	return string(data)
}

// Record is one CRM object as returned by the API.
type Record struct {
	ID         string            `json:"id"`
	Properties map[string]string `json:"properties"`
}

type listResponse struct {
	Results []Record `json:"results"`
}

// List returns up to limit records of the given object type, including the
// requested properties (comma-separated). Empty properties returns HubSpot's
// defaults.
func (c *client) List(ctx context.Context, objectType string, limit int, properties string) ([]Record, error) {
	if limit <= 0 {
		limit = 20
	}
	q := url.Values{}
	q.Set("limit", fmt.Sprintf("%d", limit))
	if properties != "" {
		q.Set("properties", properties)
	}
	var out listResponse
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/crm/v3/objects/%s?%s", url.PathEscape(objectType), q.Encode()), nil, &out)
	return out.Results, err
}

// Get returns a single record by ID with the requested properties.
func (c *client) Get(ctx context.Context, objectType, id, properties string) (*Record, error) {
	path := fmt.Sprintf("/crm/v3/objects/%s/%s", url.PathEscape(objectType), url.PathEscape(id))
	if properties != "" {
		path += "?properties=" + url.QueryEscape(properties)
	}
	var r Record
	if err := c.do(ctx, http.MethodGet, path, nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Search runs a full-text search over an object type, optionally returning the
// listed properties. ponytail: exposes HubSpot's simple `query` search; add
// structured filterGroups only if users need field-level filtering.
func (c *client) Search(ctx context.Context, objectType, query string, limit int, properties string) ([]Record, error) {
	if limit <= 0 {
		limit = 20
	}
	body := map[string]any{"query": query, "limit": limit}
	if properties != "" {
		body["properties"] = strings.Split(properties, ",")
	}
	var out listResponse
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/crm/v3/objects/%s/search", url.PathEscape(objectType)), body, &out)
	return out.Results, err
}

// Create makes a new record from the given properties.
func (c *client) Create(ctx context.Context, objectType string, properties map[string]string) (*Record, error) {
	var r Record
	body := map[string]any{"properties": properties}
	if err := c.do(ctx, http.MethodPost, fmt.Sprintf("/crm/v3/objects/%s", url.PathEscape(objectType)), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Update patches an existing record's properties.
func (c *client) Update(ctx context.Context, objectType, id string, properties map[string]string) (*Record, error) {
	var r Record
	body := map[string]any{"properties": properties}
	path := fmt.Sprintf("/crm/v3/objects/%s/%s", url.PathEscape(objectType), url.PathEscape(id))
	if err := c.do(ctx, http.MethodPatch, path, body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Delete archives a record (HubSpot soft-deletes via DELETE).
func (c *client) Delete(ctx context.Context, objectType, id string) error {
	path := fmt.Sprintf("/crm/v3/objects/%s/%s", url.PathEscape(objectType), url.PathEscape(id))
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// Associate links two records using HubSpot's default association between the
// two object types (e.g. note→contact, deal→company).
func (c *client) Associate(ctx context.Context, fromType, fromID, toType, toID string) error {
	path := fmt.Sprintf("/crm/v4/objects/%s/%s/associations/default/%s/%s",
		url.PathEscape(fromType), url.PathEscape(fromID), url.PathEscape(toType), url.PathEscape(toID))
	return c.do(ctx, http.MethodPut, path, nil, nil)
}
