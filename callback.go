package openplatform

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// CallbackService verifies and builds callback message signatures.
//
// Signature algorithm (identical to the Node and Java SDKs):
//
//	with event:    HMAC-SHA256(appSecret, appId + "." + event + "." + timestamp + "." + md5(sortedJSON(data)))
//	without event: HMAC-SHA256(appSecret, appId + "." + timestamp + "." + md5(sortedJSON(data)))
//
// data participates in the signature via md5 of its canonical JSON (object keys
// sorted recursively, arrays keep order, null values preserved). appSecret is
// only used as the HMAC key.
type CallbackService struct{}

// NewCallbackService creates a stateless callback signature service.
func NewCallbackService() *CallbackService {
	return &CallbackService{}
}

// VerifySignatureParams are the inputs for callback signature verification.
type VerifySignatureParams struct {
	// AppSecret is the application secret key.
	AppSecret string
	// AppID is the application ID (UUID).
	AppID string
	// Event is the event type (X-Event). Leave empty when the header is absent.
	Event string
	// Timestamp is the X-Timestamp header value (Unix milliseconds, as a string).
	Timestamp string
	// Signature is the HMAC-SHA256 signature in hex (without the "sha256=" prefix).
	Signature string
	// Data is the parsed callback body. Nil means "no data" (digest omitted);
	// use a non-nil value (e.g. an empty map) when the body is an empty object.
	Data any
}

// VerifySignature verifies a callback signature using HMAC-SHA256 and a
// constant-time comparison.
func (s *CallbackService) VerifySignature(params VerifySignatureParams) bool {
	expected := s.buildSignature(params.AppSecret, params.AppID, params.Timestamp, params.Event, params.Data != nil, params.Data)
	if len(expected) != len(params.Signature) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(params.Signature)) == 1
}

// BuildSignature builds a callback signature (useful for tests and local
// verification). Pass nil data to omit the data digest.
func (s *CallbackService) BuildSignature(appSecret, appID, timestamp, event string, data any) string {
	return s.buildSignature(appSecret, appID, timestamp, event, data != nil, data)
}

func (s *CallbackService) buildSignature(appSecret, appID, timestamp, event string, hasData bool, data any) string {
	var signData strings.Builder
	signData.WriteString(appID)
	if event != "" {
		signData.WriteByte('.')
		signData.WriteString(event)
	}
	signData.WriteByte('.')
	signData.WriteString(timestamp)
	if hasData {
		signData.WriteByte('.')
		signData.WriteString(MD5(serializeCanonical(data, false)))
	}
	return hmacSHA256Hex(appSecret, signData.String())
}

func hmacSHA256Hex(secret, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

// CallbackPayload is the decoded JSON body of a callback (pure business data).
type CallbackPayload map[string]any

// CallbackRequest carries callback metadata and the raw request body.
type CallbackRequest struct {
	// Headers are the HTTP request headers (X-App-Id, X-Timestamp, X-Signature,
	// optional X-Event).
	Headers http.Header
	// Body is the raw JSON request body exactly as sent by the platform.
	Body []byte
}

// CallbackHandler processes a verified callback. The event is empty when the
// X-Event header is absent.
type CallbackHandler func(payload CallbackPayload, event string) error

// OnCallback verifies a callback request and dispatches its payload to handler.
//
// Defences applied before the handler runs:
//   - X-App-Id must match the configured AppID;
//   - X-Timestamp must be within CallbackTimestampTolerance (default 5 minutes);
//   - the HMAC-SHA256 X-Signature (with optional "sha256=" prefix) must verify
//     over the parsed body.
//
// The handler may be nil to verify without dispatching. If the handler returns
// an error, that error is returned to the caller.
func (c *CregisCdkClient) OnCallback(req CallbackRequest, handler CallbackHandler) error {
	signature := strings.TrimPrefix(headerGet(req.Headers, "X-Signature"), "sha256=")
	timestamp := headerGet(req.Headers, "X-Timestamp")
	appID := headerGet(req.Headers, "X-App-Id")
	event := headerGet(req.Headers, "X-Event")

	if signature == "" || timestamp == "" || appID == "" {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Missing required signature, timestamp or appId headers",
		}
	}

	if appID != c.appID {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Callback appId does not match the configured appId",
		}
	}

	if c.callbackTolerance > 0 {
		ts, err := strconv.ParseFloat(timestamp, 64)
		if err != nil || math.IsNaN(ts) || math.IsInf(ts, 0) ||
			math.Abs(float64(time.Now().UnixMilli())-ts) > float64(c.callbackTolerance)/float64(time.Millisecond) {
			return &SDKError{
				ErrorCode: ErrCodeSignatureInvalid,
				Message:   "Callback timestamp outside the allowed window",
			}
		}
	}

	data, err := decodeCallbackBody(req.Body)
	if err != nil {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Invalid callback body: " + err.Error(),
			Cause:     err,
		}
	}

	expected := c.callbackService.buildSignature(c.appSecret, appID, timestamp, event, true, data)
	if len(expected) != len(signature) || subtle.ConstantTimeCompare([]byte(expected), []byte(signature)) != 1 {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Invalid callback signature",
		}
	}

	payload, ok := data.(CallbackPayload)
	if !ok {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Callback body must be a JSON object",
		}
	}

	if c.debug {
		log.Printf("[openplatform-sdk] Callback verified: event=%q timestamp=%s", event, timestamp)
	}

	if handler != nil {
		if err := handler(payload, event); err != nil {
			return err
		}
	}
	return nil
}

// OnCallbackHTTP reads r.Body and verifies/dispatches the callback like
// OnCallback. It is a convenience for net/http handlers.
func (c *CregisCdkClient) OnCallbackHTTP(r *http.Request, handler CallbackHandler) error {
	if r == nil {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Missing callback request",
		}
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return &SDKError{
			ErrorCode: ErrCodeSignatureInvalid,
			Message:   "Failed to read callback body: " + err.Error(),
			Cause:     err,
		}
	}
	return c.OnCallback(CallbackRequest{Headers: r.Header, Body: body}, handler)
}

// decodeCallbackBody parses the raw JSON body into a generic JSON tree using
// float64 numbers (the same representation JavaScript's JSON.parse produces).
func decodeCallbackBody(body []byte) (any, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return CallbackPayload{}, nil
	}
	var raw any
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		// Body was literally `null`; keep a non-nil marker so the data digest
		// is still included (Node: data !== undefined) and hashes as "null".
		return json.RawMessage("null"), nil
	}
	if m, ok := raw.(map[string]any); ok {
		if m == nil {
			m = map[string]any{}
		}
		return CallbackPayload(m), nil
	}
	return raw, nil
}

// headerGet looks up an HTTP header, tolerating non-canonical key casing in
// manually constructed http.Header maps.
func headerGet(h http.Header, name string) string {
	if v := h.Get(name); v != "" {
		return v
	}
	for k, values := range h {
		if strings.EqualFold(k, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}
