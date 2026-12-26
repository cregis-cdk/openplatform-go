package openplatform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// maxResponseBytes bounds how much of a response body the SDK will read.
const maxResponseBytes = 64 << 20 // 64 MiB

// apiEnvelope is the gateway response envelope: {code, message, data, traceId}.
type apiEnvelope struct {
	Code    json.RawMessage `json:"code"`
	Message json.RawMessage `json:"message"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"traceId"`
}

func (e *apiEnvelope) codeInt() (int, bool) {
	if len(e.Code) == 0 || bytes.Equal(bytes.TrimSpace(e.Code), []byte("null")) {
		return 0, false
	}
	var num json.Number
	if err := json.Unmarshal(e.Code, &num); err != nil {
		return 0, false
	}
	if n, err := num.Int64(); err == nil {
		return int(n), true
	}
	if f, err := num.Float64(); err == nil && f == math.Trunc(f) {
		return int(f), true
	}
	return 0, false
}

func (e *apiEnvelope) messageString() string {
	if len(e.Message) == 0 || bytes.Equal(bytes.TrimSpace(e.Message), []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(e.Message, &s); err != nil {
		return strings.Trim(string(e.Message), `"`)
	}
	return s
}

// do sends the request, applies the per-request timeout and unwraps the
// response envelope. It returns the unwrapped `data` payload and whether the
// envelope actually carried a `data` field.
func (c *CregisCdkClient) do(ctx context.Context, method, path string, body any) (json.RawMessage, bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	var reqBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, false, &SDKError{
				ErrorCode: ErrCodeHTTPRequestFailed,
				Message:   "Failed to encode request body: " + err.Error(),
				Cause:     err,
			}
		}
		reqBody = bytes.NewReader(encoded)
	}

	endpoint := c.endpoint(path)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return nil, false, &SDKError{
			ErrorCode: ErrCodeHTTPRequestFailed,
			Message:   "Failed to create request: " + err.Error(),
			Cause:     err,
		}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("X-SDK-Name", SDKName)
	req.Header.Set("X-SDK-Version", SDKVersion)
	req.Header.Set("X-SDK-Language", SDKLanguage)

	if c.debug {
		log.Printf("[openplatform-sdk] %s %s", method, endpoint)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, false, transportError(err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, false, transportError(err)
	}

	if c.debug {
		log.Printf("[openplatform-sdk] %s %s -> HTTP %d", method, endpoint, resp.StatusCode)
	}

	return c.handleResponse(resp.StatusCode, raw)
}

// handleResponse implements the response envelope / HTTP status error rules
// of the Node SDK.
func (c *CregisCdkClient) handleResponse(status int, raw []byte) (json.RawMessage, bool, error) {
	var env apiEnvelope
	envErr := json.Unmarshal(raw, &env)
	hasEnvelope := envErr == nil && len(raw) > 0

	// HTTP error statuses (>=300) are errors even when the body has a code;
	// the code is preferred over the generic HTTP message.
	if status < 200 || status >= 300 {
		if hasEnvelope {
			if code, ok := env.codeInt(); ok {
				msg := env.messageString()
				if msg == "" {
					msg = "Unknown error"
				}
				return nil, false, FromAPIResponse(code, msg, status, env.TraceID)
			}
		}
		code, message := httpStatusError(status)
		e := &SDKError{ErrorCode: code, Message: message, HTTPStatus: status}
		e.Retryable = determineRetryable(code, status)
		return nil, false, e
	}

	if !hasEnvelope {
		message := "Invalid API response"
		if envErr != nil {
			message = "Invalid API response: " + envErr.Error()
		}
		e := &SDKError{ErrorCode: ErrCodeAPIError, Message: message, HTTPStatus: status}
		e.Retryable = determineRetryable(e.ErrorCode, status)
		return nil, false, e
	}

	code, ok := env.codeInt()
	if !ok {
		e := &SDKError{
			ErrorCode:  ErrCodeAPIError,
			Message:    "Invalid API response: missing code",
			HTTPStatus: status,
			TraceID:    env.TraceID,
		}
		e.Retryable = determineRetryable(e.ErrorCode, status)
		return nil, false, e
	}

	if code == 0 || code == 200 {
		if env.Data == nil {
			// The response had no `data` field (e.g. void endpoints).
			return nil, false, nil
		}
		return env.Data, true, nil
	}

	return nil, false, FromAPIResponse(code, env.messageString(), status, env.TraceID)
}

// httpStatusError maps an HTTP error status without an API body to an SDK
// error code and message, mirroring the Node SDK.
func httpStatusError(status int) (SDKErrorCode, string) {
	code := ErrCodeAPIError
	if status >= 500 {
		code = ErrCodeAPIServerError
	}
	message := "HTTP " + strconv.Itoa(status)
	switch status {
	case 400:
		message = "Bad request"
	case 401:
		message = "Unauthorized"
	case 403:
		message = "Forbidden"
	case 404:
		message = "Not found"
	case 429:
		message = "Rate limit exceeded"
	case 500:
		message = "Internal server error"
	case 502:
		message = "Bad gateway"
	case 503:
		message = "Service unavailable"
	case 504:
		message = "Gateway timeout"
	}
	return code, message
}

// transportError classifies a transport failure as timeout or network error.
func transportError(err error) *SDKError {
	if isTimeoutError(err) {
		return &SDKError{
			ErrorCode:  ErrCodeHTTPTimeout,
			Message:    "Request timeout",
			HTTPStatus: 0,
			Retryable:  true,
			Cause:      err,
		}
	}
	return NewNetworkError(err)
}

func isTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	// net/http wraps client timeouts as "context deadline exceeded (CregisCdkClient.Timeout exceeded...)"
	// or "CregisCdkClient.Timeout exceeded while awaiting headers".
	return strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded")
}

// postData performs a POST request and decodes the unwrapped data payload into T.
func postData[T any](ctx context.Context, c *CregisCdkClient, path string, body any) (T, error) {
	var zero T
	raw, hasData, err := c.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return zero, err
	}
	if !hasData {
		return zero, nil
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return zero, &SDKError{
			ErrorCode: ErrCodeAPIError,
			Message:   "Failed to decode API response: " + err.Error(),
			Cause:     err,
		}
	}
	return out, nil
}
