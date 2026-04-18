// Request/response types for the FlyPush API

package flypush

// Platform is the target device platform.
type Platform string

const (
	PlatformIOS     Platform = "IOS"
	PlatformAndroid Platform = "ANDROID"
	PlatformWeb     Platform = "WEB"
)

// NotificationTarget specifies who receives a notification.
type NotificationTarget struct {
	Type      string `json:"type"`                // "device" | "topic" | "segment" | "all"
	Token     string `json:"token,omitempty"`
	Topic     string `json:"topic,omitempty"`
	SegmentID string `json:"segmentId,omitempty"`
}

func ToDevice(token string) NotificationTarget { return NotificationTarget{Type: "device", Token: token} }
func ToTopic(topic string) NotificationTarget  { return NotificationTarget{Type: "topic", Topic: topic} }
func ToSegment(id string) NotificationTarget   { return NotificationTarget{Type: "segment", SegmentID: id} }
func ToAll() NotificationTarget                { return NotificationTarget{Type: "all"} }

// SendOptions configures a single notification send.
type SendOptions struct {
	To          NotificationTarget `json:"to"`
	Title       string             `json:"title"`
	Body        string             `json:"body"`
	Data        map[string]any     `json:"data,omitempty"`
	ImageURL    string             `json:"imageUrl,omitempty"`
	ScheduledAt string             `json:"scheduledAt,omitempty"`
	Platforms   []Platform         `json:"platforms,omitempty"`
}

// BatchItem is one item in a batch send.
type BatchItem struct {
	To       NotificationTarget `json:"to"`
	Title    string             `json:"title"`
	Body     string             `json:"body"`
	Data     map[string]any     `json:"data,omitempty"`
	ImageURL string             `json:"imageUrl,omitempty"`
}

// RegisterOptions registers a device token.
type RegisterOptions struct {
	Platform Platform       `json:"platform"`
	Token    string         `json:"token"`
	UserID   string         `json:"userId,omitempty"`
	Tags     []string       `json:"tags,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// SendResponse is returned by notifications.Send.
type SendResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// DeviceResponse is returned by devices.Register.
type DeviceResponse struct {
	ID         string   `json:"id"`
	Platform   Platform `json:"platform"`
	Token      string   `json:"token"`
	UserID     string   `json:"userId"`
	Tags       []string `json:"tags"`
	LastSeenAt string   `json:"lastSeenAt"`
}
