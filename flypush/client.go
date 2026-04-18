// HTTP client with automatic retry on 5xx (exponential backoff)

package flypush

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://api.flypush.io"
	maxRetries     = 3
	baseDelayMs    = 2000
)

// Error is returned for non-2xx API responses.
type Error struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("FlyPush %d %s: %s", e.StatusCode, e.Code, e.Message)
}

type httpClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

func newHTTPClient(apiKey, baseURL string) *httpClient {
	return &httpClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *httpClient) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var lastErr *Error

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(float64(baseDelayMs)*math.Pow(2, float64(attempt-1))) * time.Millisecond
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		var bodyReader io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("FlyPush: marshal body: %w", err)
			}
			bodyReader = bytes.NewReader(b)
		}

		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("FlyPush: build request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.apiKey)

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("FlyPush: http: %w", err)
		}
		defer resp.Body.Close()

		raw, _ := io.ReadAll(resp.Body)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return raw, nil
		}

		var errBody struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &errBody)
		code := errBody.Error.Code
		if code == "" {
			code = "UNKNOWN_ERROR"
		}
		msg := errBody.Error.Message
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}

		apiErr := &Error{StatusCode: resp.StatusCode, Code: code, Message: msg}
		if resp.StatusCode < 500 {
			return nil, apiErr
		}
		lastErr = apiErr
	}

	return nil, lastErr
}

func decode[T any](raw []byte, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	var v T
	if len(raw) == 0 {
		return &v, nil
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("FlyPush: decode response: %w", err)
	}
	return &v, nil
}
