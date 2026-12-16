package unifi

import (
	"context"
	"fmt"
)

// WireguardPeer is a peer (a "client" in the UniFi UI) of a WireGuard VPN server network (purpose "remote-user-vpn",
// vpn_type "wireguard-server").
//
// The v2 API has no endpoint for a single peer: peers are listed per server network and written in batches, as the
// UniFi Network UI does. GET is confirmed against UniFi Network 11.2; the batch writes follow the UI's requests.
type WireguardPeer struct {
	ID            string   `json:"_id,omitempty"`
	NetworkID     string   `json:"network_id,omitempty"`
	Name          string   `json:"name"`
	InterfaceIP   string   `json:"interface_ip,omitempty"`
	InterfaceIPV6 string   `json:"interface_ipv6,omitempty"`
	PublicKey     string   `json:"public_key"`
	PresharedKey  string   `json:"preshared_key,omitempty"`
	AllowedIPs    []string `json:"allowed_ips"`
}

func wireguardPeersPath(c *client, site, networkID string) string {
	return fmt.Sprintf("%s/site/%s/wireguard/%s/users", c.apiPaths.ApiV2Path, site, networkID)
}

// ListWireguardPeers lists the peers of a WireGuard server network.
func (c *client) ListWireguardPeers(ctx context.Context, site, networkID string) ([]WireguardPeer, error) {
	var peers []WireguardPeer
	if err := c.Get(ctx, wireguardPeersPath(c, site, networkID), nil, &peers); err != nil {
		return nil, err
	}
	return peers, nil
}

// GetWireguardPeer returns one peer of a WireGuard server network, or ErrNotFound.
func (c *client) GetWireguardPeer(ctx context.Context, site, networkID, id string) (*WireguardPeer, error) {
	peers, err := c.ListWireguardPeers(ctx, site, networkID)
	if err != nil {
		return nil, err
	}
	for i := range peers {
		if peers[i].ID == id {
			return &peers[i], nil
		}
	}
	return nil, ErrNotFound
}

// CreateWireguardPeer adds a peer to a WireGuard server network.
func (c *client) CreateWireguardPeer(ctx context.Context, site, networkID string, d *WireguardPeer) (*WireguardPeer, error) {
	var created []WireguardPeer
	if err := c.Post(ctx, wireguardPeersPath(c, site, networkID)+"/batch", []WireguardPeer{*d}, &created); err != nil {
		return nil, err
	}
	if len(created) == 1 && created[0].ID != "" {
		return &created[0], nil
	}
	// The batch answer did not carry the new peer: find it by its public key.
	peers, err := c.ListWireguardPeers(ctx, site, networkID)
	if err != nil {
		return nil, err
	}
	for i := range peers {
		if peers[i].PublicKey == d.PublicKey {
			return &peers[i], nil
		}
	}
	return nil, ErrNotFound
}

// UpdateWireguardPeer changes a peer of a WireGuard server network (d.ID must be set).
func (c *client) UpdateWireguardPeer(ctx context.Context, site, networkID string, d *WireguardPeer) (*WireguardPeer, error) {
	if err := c.Put(ctx, wireguardPeersPath(c, site, networkID)+"/batch", []WireguardPeer{*d}, nil); err != nil {
		return nil, err
	}
	return c.GetWireguardPeer(ctx, site, networkID, d.ID)
}

// DeleteWireguardPeer removes a peer from a WireGuard server network.
func (c *client) DeleteWireguardPeer(ctx context.Context, site, networkID, id string) error {
	return c.Post(ctx, wireguardPeersPath(c, site, networkID)+"/batch_delete", []string{id}, nil)
}
