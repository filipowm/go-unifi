package unifi

import (
	"context"
	"fmt"
)

// ContentFilter is a content filtering rule of the UniFi Network gateway (CyberSecure "Content Filtering": blocked
// categories, allow and block lists, safe search) on networks or clients.
//
// The v2 API answers a GET of a single rule with 405, so rules are read from the list. GET is confirmed against UniFi
// Network 11.2; create, update and delete follow the UniFi Network UI's requests.
type ContentFilter struct {
	ID         string                `json:"_id,omitempty"`
	Name       string                `json:"name"`
	Enabled    bool                  `json:"enabled"`
	Categories []string              `json:"categories"`
	NetworkIDs []string              `json:"network_ids"`
	ClientMACs []string              `json:"client_macs"`
	AllowList  []string              `json:"allow_list"`
	BlockList  []string              `json:"block_list"`
	SafeSearch []string              `json:"safe_search"`
	Schedule   ContentFilterSchedule `json:"schedule"`
}

// ContentFilterSchedule is when a content filtering rule applies.
type ContentFilterSchedule struct {
	Mode string `json:"mode"` // ALWAYS, ...
}

func contentFilterPath(c *client, site string) string {
	return fmt.Sprintf("%s/site/%s/content-filtering", c.apiPaths.ApiV2Path, site)
}

// ListContentFilter lists the content filtering rules.
func (c *client) ListContentFilter(ctx context.Context, site string) ([]ContentFilter, error) {
	var filters []ContentFilter
	if err := c.Get(ctx, contentFilterPath(c, site), nil, &filters); err != nil {
		return nil, err
	}
	return filters, nil
}

// GetContentFilter returns one content filtering rule, or ErrNotFound.
func (c *client) GetContentFilter(ctx context.Context, site, id string) (*ContentFilter, error) {
	filters, err := c.ListContentFilter(ctx, site)
	if err != nil {
		return nil, err
	}
	for i := range filters {
		if filters[i].ID == id {
			return &filters[i], nil
		}
	}
	return nil, ErrNotFound
}

// CreateContentFilter adds a content filtering rule.
func (c *client) CreateContentFilter(ctx context.Context, site string, d *ContentFilter) (*ContentFilter, error) {
	var created ContentFilter
	if err := c.Post(ctx, contentFilterPath(c, site), d, &created); err != nil {
		return nil, err
	}
	if created.ID == "" {
		return nil, ErrNotFound
	}
	return &created, nil
}

// UpdateContentFilter changes a content filtering rule (d.ID must be set).
func (c *client) UpdateContentFilter(ctx context.Context, site string, d *ContentFilter) (*ContentFilter, error) {
	if err := c.Put(ctx, contentFilterPath(c, site)+"/"+d.ID, d, nil); err != nil {
		return nil, err
	}
	return c.GetContentFilter(ctx, site, d.ID)
}

// DeleteContentFilter removes a content filtering rule.
func (c *client) DeleteContentFilter(ctx context.Context, site, id string) error {
	return c.Delete(ctx, contentFilterPath(c, site)+"/"+id, struct{}{}, nil)
}
