// FlyPush Go SDK — send push notifications from your Go backend

package flypush

import "strings"

// Client is the main FlyPush client.
type Client struct {
	Notifications *NotificationsResource
	Devices       *DevicesResource
	Topics        *TopicsResource
}

// New creates a new FlyPush client.
//
//	client := flypush.New("fp_your_api_key")
func New(apiKey string, opts ...Option) *Client {
	cfg := config{baseURL: defaultBaseURL}
	for _, o := range opts {
		o(&cfg)
	}
	h := newHTTPClient(apiKey, strings.TrimRight(cfg.baseURL, "/"))
	return &Client{
		Notifications: &NotificationsResource{c: h},
		Devices:       &DevicesResource{c: h},
		Topics:        &TopicsResource{c: h},
	}
}

type config struct{ baseURL string }

// Option configures the FlyPush client.
type Option func(*config)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option {
	return func(c *config) { c.baseURL = u }
}
