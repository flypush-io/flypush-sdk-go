// Notifications, Devices, and Topics resources

package flypush

import (
	"context"
	"fmt"
	"net/url"
)

// NotificationsResource sends push notifications.
type NotificationsResource struct{ c *httpClient }

func (r *NotificationsResource) Send(ctx context.Context, opts SendOptions) (*SendResponse, error) {
	raw, err := r.c.do(ctx, "POST", "/v1/notifications/send", opts)
	return decode[SendResponse](raw, err)
}

func (r *NotificationsResource) SendBatch(ctx context.Context, items []BatchItem) ([]string, error) {
	type batchReq struct {
		Notifications []BatchItem `json:"notifications"`
	}
	type batchResp struct {
		IDs []string `json:"ids"`
	}
	raw, err := r.c.do(ctx, "POST", "/v1/notifications/send-batch", batchReq{Notifications: items})
	res, err := decode[batchResp](raw, err)
	if err != nil {
		return nil, err
	}
	return res.IDs, nil
}

func (r *NotificationsResource) Get(ctx context.Context, id string) (map[string]any, error) {
	raw, err := r.c.do(ctx, "GET", "/v1/notifications/"+url.PathEscape(id), nil)
	return decode[map[string]any](raw, err)
}

// DevicesResource manages device tokens.
type DevicesResource struct{ c *httpClient }

func (r *DevicesResource) Register(ctx context.Context, opts RegisterOptions) (*DeviceResponse, error) {
	raw, err := r.c.do(ctx, "POST", "/v1/devices/register", opts)
	return decode[DeviceResponse](raw, err)
}

func (r *DevicesResource) Update(ctx context.Context, deviceID string, userID *string, tags []string) (*DeviceResponse, error) {
	body := map[string]any{}
	if userID != nil {
		body["userId"] = *userID
	}
	if tags != nil {
		body["tags"] = tags
	}
	raw, err := r.c.do(ctx, "PUT", "/v1/devices/"+url.PathEscape(deviceID), body)
	return decode[DeviceResponse](raw, err)
}

func (r *DevicesResource) Unregister(ctx context.Context, deviceID string) error {
	_, err := r.c.do(ctx, "DELETE", "/v1/devices/"+url.PathEscape(deviceID), nil)
	return err
}

func (r *DevicesResource) Subscribe(ctx context.Context, deviceID, topic string) error {
	_, err := r.c.do(ctx, "POST", fmt.Sprintf("/v1/devices/%s/subscribe", url.PathEscape(deviceID)), map[string]string{"topic": topic})
	return err
}

func (r *DevicesResource) Unsubscribe(ctx context.Context, deviceID, topic string) error {
	_, err := r.c.do(ctx, "POST", fmt.Sprintf("/v1/devices/%s/unsubscribe", url.PathEscape(deviceID)), map[string]string{"topic": topic})
	return err
}

// TopicsResource manages notification topics.
type TopicsResource struct{ c *httpClient }

func (r *TopicsResource) List(ctx context.Context) ([]map[string]any, error) {
	raw, err := r.c.do(ctx, "GET", "/v1/topics", nil)
	return decode[[]map[string]any](raw, err)
}

func (r *TopicsResource) Create(ctx context.Context, name, description string) (map[string]any, error) {
	body := map[string]string{"name": name}
	if description != "" {
		body["description"] = description
	}
	raw, err := r.c.do(ctx, "POST", "/v1/topics", body)
	return decode[map[string]any](raw, err)
}

func (r *TopicsResource) Delete(ctx context.Context, topicID string) error {
	_, err := r.c.do(ctx, "DELETE", "/v1/topics/"+url.PathEscape(topicID), nil)
	return err
}
