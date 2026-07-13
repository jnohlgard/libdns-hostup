package hostup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// zoneCache caches zone name to ID mappings to avoid repeated API calls.
type zoneCache struct {
	mu sync.RWMutex
	m  map[string]string // zone name -> zone ID
}

// Get returns the cached zone ID for the given name, or empty string if not cached.
func (c *zoneCache) Get(name string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	id, ok := c.m[name]
	return id, ok
}

// Set caches the zone ID for the given name.
func (c *zoneCache) Set(name, id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[string]string)
	}
	c.m[name] = id
}

// getZoneID resolves a zone name to its HostUp zone ID.
// Uses cache to avoid repeated API calls.
func (c *APIClient) getZoneID(ctx context.Context, zone string) (string, error) {
	// Check cache first
	if c.zoneCache != nil {
		if id, ok := c.zoneCache.Get(zone); ok {
			return id, nil
		}
	}

	// Query API for zone by name
	params := fmt.Sprintf("?name=%s", zone)
	resp, err := c.get(ctx, "/dns-zones"+params, nil)
	if err != nil {
		return "", fmt.Errorf("list zones: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := checkResponse(resp); err != nil {
		return "", fmt.Errorf("list zones: %w", err)
	}

	var result hostupZonesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode zones response: %w", err)
	}

	if len(result.Data) == 0 {
		return "", fmt.Errorf("zone %q not found", zone)
	}

	zoneID := result.Data[0].ID

	// Cache the result
	if c.zoneCache != nil {
		c.zoneCache.Set(zone, zoneID)
	}

	return zoneID, nil
}

// getRecords fetches all records for a zone, handling pagination.
func (c *APIClient) getRecords(ctx context.Context, zoneID string) ([]hostupRecord, error) {
	url := fmt.Sprintf("/dns-zones/%s/records", zoneID)

	resp, err := c.get(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("get records: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("get records: %w", err)
	}

	var result hostupRecordsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("decode records response: %w", err)
	}
	_ = resp.Body.Close()

	return result.Records, nil
}

// createRecord creates a new DNS record.
func (c *APIClient) createRecord(ctx context.Context, zoneID string, rec hostupRecord) (hostupRecord, error) {
	resp, err := c.post(ctx, fmt.Sprintf("/dns-zones/%s/records", zoneID), rec, nil)
	if err != nil {
		return hostupRecord{}, fmt.Errorf("create record: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := checkResponse(resp); err != nil {
		return hostupRecord{}, fmt.Errorf("create record: %w", err)
	}

	var result hostupRecord
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return hostupRecord{}, fmt.Errorf("decode created record: %w", err)
	}

	return result, nil
}

// updateRecord updates an existing DNS record.
func (c *APIClient) updateRecord(ctx context.Context, zoneID, recordID string, rec hostupRecord) (hostupRecord, error) {
	resp, err := c.put(ctx, fmt.Sprintf("/dns-zones/%s/records/%s", zoneID, recordID), rec, nil)
	if err != nil {
		return hostupRecord{}, fmt.Errorf("update record: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := checkResponse(resp); err != nil {
		return hostupRecord{}, fmt.Errorf("update record: %w", err)
	}

	var result hostupRecord
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return hostupRecord{}, fmt.Errorf("decode updated record: %w", err)
	}

	return result, nil
}

// deleteRecord deletes a DNS record.
func (c *APIClient) deleteRecord(ctx context.Context, zoneID, recordID string) error {
	resp, err := c.delete(ctx, fmt.Sprintf("/dns-zones/%s/records/%s", zoneID, recordID), nil)
	if err != nil {
		return fmt.Errorf("delete record: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	// DELETE returns 204 No Content on success
	if resp.StatusCode != http.StatusNoContent {
		return checkResponse(resp)
	}

	return nil
}
