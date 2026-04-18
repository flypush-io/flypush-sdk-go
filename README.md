# flypush-go

FlyPush Go server SDK — send push notifications from your Go backend.

## Installation

```bash
go get github.com/flypush-io/flypush-go
```

## Quick start

```go
package main

import (
    "context"
    "log"

    "github.com/flypush-io/flypush-go/flypush"
)

func main() {
    client := flypush.New("fp_your_api_key")
    ctx := context.Background()

    // Send to all devices
    res, err := client.Notifications.Send(ctx, flypush.SendOptions{
        To:    flypush.ToAll(),
        Title: "Hello!",
        Body:  "Your order has shipped.",
        Data:  map[string]any{"orderId": "abc123"},
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Println("sent:", res.ID)
}
```

## Target helpers

```go
flypush.ToAll()                  // all devices
flypush.ToTopic("breaking-news") // a topic
flypush.ToDevice("token_here")  // a specific token
flypush.ToSegment("seg_id")     // a segment
```

## Batch send

```go
client.Notifications.SendBatch(ctx, []flypush.BatchItem{
    {To: flypush.ToDevice("tok1"), Title: "Hi Alice", Body: "..."},
    {To: flypush.ToDevice("tok2"), Title: "Hi Bob",   Body: "..."},
})
```

## Device management

```go
device, err := client.Devices.Register(ctx, flypush.RegisterOptions{
    Platform: flypush.PlatformIOS,
    Token:    "apns_token",
    UserID:   "user_123",
    Tags:     []string{"premium"},
})

userID := "user_456"
client.Devices.Update(ctx, device.ID, &userID, nil)
client.Devices.Subscribe(ctx, device.ID, "sports")
client.Devices.Unregister(ctx, device.ID)
```

## Error handling

```go
res, err := client.Notifications.Send(ctx, opts)
if err != nil {
    var fpErr *flypush.Error
    if errors.As(err, &fpErr) {
        log.Printf("API error %d %s: %s", fpErr.StatusCode, fpErr.Code, fpErr.Message)
    }
}
```

The SDK retries `5xx` errors up to 3 times (2s, 4s, 8s backoff). Pass a context with deadline/cancel to control total timeout.

## Requirements

Go 1.21+, no third-party dependencies.
