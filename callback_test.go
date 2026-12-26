package openplatform

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newTestClient(t *testing.T, cfg Config) *CregisCdkClient {
	t.Helper()
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://127.0.0.1:1"
	}
	if cfg.AppID == "" {
		cfg.AppID = testAppID
	}
	if cfg.AppSecret == "" {
		cfg.AppSecret = testAppSecret
	}
	client, err := NewCregisCdkClient(cfg)
	if err != nil {
		t.Fatalf("NewCregisCdkClient() error = %v", err)
	}
	return client
}

// Test vectors from docs/callback-webhook-spec.md.
func TestCallbackSpecVectors(t *testing.T) {
	const (
		appSecret  = "sk_demo_secret_9f8e7d6c"
		appID      = "550e8400-e29b-41d4-a716-446655440000"
		timestamp  = "1792404000000"
		event      = "transaction.completed"
		wantDigest = "bafebc702c519d75e2e3682b72ec2c13"
		wantEvent  = "a5579ed42e4dd08de06b58be599b534b1141f70f353affdf292330501acd3ea4"
		wantNoEvt  = "27cb791bd95c41922058729f9801eea94de2753ef66662321db8cbd930e30885"
	)
	data := map[string]any{
		"orderId": "ORDER-20261019-001",
		"unitId":  80,
		"amount":  100,
		"coinId":  "USDT",
		"network": "TRC20",
		"status":  "SUCCEED",
		"taskId":  "task-20261019-003",
		"txId":    "0xabc123",
	}

	if got := MD5(serializeCanonical(data, false)); got != wantDigest {
		t.Fatalf("data digest = %s, want %s", got, wantDigest)
	}

	svc := NewCallbackService()
	if got := svc.BuildSignature(appSecret, appID, timestamp, event, data); got != wantEvent {
		t.Fatalf("signature with event = %s, want %s", got, wantEvent)
	}
	if got := svc.BuildSignature(appSecret, appID, timestamp, "", data); got != wantNoEvt {
		t.Fatalf("signature without event = %s, want %s", got, wantNoEvt)
	}

	if !svc.VerifySignature(VerifySignatureParams{
		AppSecret: appSecret, AppID: appID, Event: event, Timestamp: timestamp, Signature: wantEvent, Data: data,
	}) {
		t.Fatal("VerifySignature() = false for the spec vector")
	}
}

func TestCallbackServiceBuildAndVerify(t *testing.T) {
	const timestamp = "1713600000000"
	const event = "transaction.completed"
	svc := NewCallbackService()

	// Without event or data.
	sigNoData := svc.BuildSignature(testAppSecret, testAppID, timestamp, "", nil)
	if !svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Timestamp: timestamp, Signature: sigNoData}) {
		t.Fatal("signature without event/data should verify")
	}
	if svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Timestamp: timestamp, Signature: "invalid-signature-hex"}) {
		t.Fatal("invalid signature should not verify")
	}

	// With event.
	sigEvent := svc.BuildSignature(testAppSecret, testAppID, timestamp, event, nil)
	if !svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Event: event, Timestamp: timestamp, Signature: sigEvent}) {
		t.Fatal("signature with event should verify")
	}

	// With event + data, order independent, tamper detected.
	data := map[string]any{"taskId": "T-1", "amount": "100"}
	reordered := map[string]any{"amount": "100", "taskId": "T-1"}
	sigData := svc.BuildSignature(testAppSecret, testAppID, timestamp, event, data)
	if sigData != svc.BuildSignature(testAppSecret, testAppID, timestamp, event, reordered) {
		t.Fatal("data digest should be key-order independent")
	}
	if !svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Event: event, Timestamp: timestamp, Signature: sigData, Data: data}) {
		t.Fatal("signature with data should verify")
	}
	tampered := map[string]any{"taskId": "T-1", "amount": "999"}
	if svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Event: event, Timestamp: timestamp, Signature: sigData, Data: tampered}) {
		t.Fatal("tampered data should not verify")
	}

	// Wrong secret.
	wrong := svc.BuildSignature("wrong-secret", testAppID, timestamp, "", nil)
	if svc.VerifySignature(VerifySignatureParams{AppSecret: testAppSecret, AppID: testAppID, Timestamp: timestamp, Signature: wrong}) {
		t.Fatal("signature with wrong secret should not verify")
	}
}

func TestCallbackCanonicalNullPreserved(t *testing.T) {
	// The callback canonicalizer preserves null values (unlike request signing).
	got := serializeCanonical(map[string]any{"b": nil, "a": 1}, false)
	if got != `{"a":1,"b":null}` {
		t.Fatalf("callback canonical JSON = %s", got)
	}
	// nil array elements are preserved as null.
	got = serializeCanonical(map[string]any{"items": []any{nil, map[string]any{"z": 1, "a": 2}}}, false)
	if got != `{"items":[null,{"a":2,"z":1}]}` {
		t.Fatalf("callback canonical JSON = %s", got)
	}
}

func nowMillis() string {
	return strconv.FormatInt(time.Now().UnixMilli(), 10)
}

type callbackOpts struct {
	appID           string
	appSecret       string
	timestamp       string
	event           string
	signaturePrefix string
	overrideSig     string
	bodyOverride    []byte
}

func buildCallbackRequest(t *testing.T, data any, opts callbackOpts) CallbackRequest {
	t.Helper()
	appID := opts.appID
	if appID == "" {
		appID = testAppID
	}
	secret := opts.appSecret
	if secret == "" {
		secret = testAppSecret
	}
	ts := opts.timestamp
	if ts == "" {
		ts = nowMillis()
	}
	body, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("json.Marshal(data): %v", err)
	}
	if opts.bodyOverride != nil {
		body = opts.bodyOverride
	}
	sig := opts.overrideSig
	if sig == "" {
		sig = NewCallbackService().BuildSignature(secret, appID, ts, opts.event, data)
	}
	prefix := opts.signaturePrefix
	if prefix == "" {
		prefix = "sha256="
	}
	h := http.Header{}
	h.Set("X-App-Id", appID)
	h.Set("X-Timestamp", ts)
	h.Set("X-Signature", prefix+sig)
	if opts.event != "" {
		h.Set("X-Event", opts.event)
	}
	return CallbackRequest{Headers: h, Body: body}
}

func TestOnCallbackValid(t *testing.T) {
	client := newTestClient(t, Config{})
	data := map[string]any{"unitId": 123, "orderId": "ORD-001"}
	var gotPayload CallbackPayload
	var gotEvent string
	called := 0
	err := client.OnCallback(buildCallbackRequest(t, data, callbackOpts{}), func(payload CallbackPayload, event string) error {
		called++
		gotPayload = payload
		gotEvent = event
		return nil
	})
	if err != nil {
		t.Fatalf("OnCallback() error = %v", err)
	}
	if called != 1 {
		t.Fatalf("handler called %d times, want 1", called)
	}
	if gotEvent != "" {
		t.Fatalf("event = %q, want empty", gotEvent)
	}
	if gotPayload["orderId"] != "ORD-001" {
		t.Fatalf("payload = %#v", gotPayload)
	}
	if gotPayload["unitId"] != float64(123) {
		t.Fatalf("unitId = %#v (want float64(123))", gotPayload["unitId"])
	}
}

func TestOnCallbackWithEventAndPrefix(t *testing.T) {
	client := newTestClient(t, Config{})
	data := map[string]any{"unitId": 123, "txHash": "0xabc"}
	req := buildCallbackRequest(t, data, callbackOpts{event: "transaction.completed", signaturePrefix: ""})
	var gotEvent string
	err := client.OnCallback(req, func(payload CallbackPayload, event string) error {
		gotEvent = event
		return nil
	})
	if err != nil {
		t.Fatalf("OnCallback() error = %v", err)
	}
	if gotEvent != "transaction.completed" {
		t.Fatalf("event = %q", gotEvent)
	}
}

func TestOnCallbackLowercaseHeaders(t *testing.T) {
	client := newTestClient(t, Config{})
	data := map[string]any{"unitId": 1}
	ts := nowMillis()
	sig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", data)
	body, _ := json.Marshal(data)
	h := http.Header{
		"x-app-id":    {testAppID},
		"x-timestamp": {ts},
		"x-signature": {"sha256=" + sig},
	}
	if err := client.OnCallback(CallbackRequest{Headers: h, Body: body}, nil); err != nil {
		t.Fatalf("OnCallback() with lowercase headers error = %v", err)
	}
}

func TestOnCallbackMissingHeaders(t *testing.T) {
	client := newTestClient(t, Config{})
	ts := nowMillis()
	validSig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", map[string]any{})
	cases := []struct {
		name    string
		headers http.Header
	}{
		{
			name: "missing signature",
			headers: http.Header{
				"X-App-Id":    {testAppID},
				"X-Timestamp": {ts},
			},
		},
		{
			name: "missing timestamp",
			headers: http.Header{
				"X-App-Id":    {testAppID},
				"X-Signature": {"sha256=" + validSig},
			},
		},
		{
			name: "missing appId",
			headers: http.Header{
				"X-Timestamp": {ts},
				"X-Signature": {"sha256=" + validSig},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := client.OnCallback(CallbackRequest{Headers: tc.headers, Body: []byte(`{}`)}, nil)
			assertSDKError(t, err, ErrCodeSignatureInvalid)
		})
	}
}

func TestOnCallbackAppIDMismatch(t *testing.T) {
	client := newTestClient(t, Config{})
	otherAppID := "22222222-2222-4222-8222-222222222222"
	req := buildCallbackRequest(t, map[string]any{"unitId": 1}, callbackOpts{appID: otherAppID})
	err := client.OnCallback(req, nil)
	sdkErr := assertSDKError(t, err, ErrCodeSignatureInvalid)
	if !strings.Contains(sdkErr.Message, "appId") {
		t.Fatalf("message = %q, want it to mention appId", sdkErr.Message)
	}
}

func TestOnCallbackTimestampTolerance(t *testing.T) {
	data := map[string]any{"unitId": 1}

	t.Run("stale timestamp rejected", func(t *testing.T) {
		client := newTestClient(t, Config{})
		stale := strconv.FormatInt(time.Now().Add(-10*time.Minute).UnixMilli(), 10)
		req := buildCallbackRequest(t, data, callbackOpts{timestamp: stale})
		err := client.OnCallback(req, nil)
		sdkErr := assertSDKError(t, err, ErrCodeSignatureInvalid)
		if !strings.Contains(sdkErr.Message, "timestamp") {
			t.Fatalf("message = %q, want it to mention timestamp", sdkErr.Message)
		}
	})

	t.Run("custom tolerance accepts stale timestamp", func(t *testing.T) {
		client := newTestClient(t, Config{CallbackTimestampTolerance: 15 * time.Minute})
		tenMinutesAgo := strconv.FormatInt(time.Now().Add(-10*time.Minute).UnixMilli(), 10)
		req := buildCallbackRequest(t, data, callbackOpts{timestamp: tenMinutesAgo})
		called := false
		err := client.OnCallback(req, func(CallbackPayload, string) error {
			called = true
			return nil
		})
		if err != nil {
			t.Fatalf("OnCallback() error = %v", err)
		}
		if !called {
			t.Fatal("handler was not called")
		}
	})

	t.Run("negative tolerance disables replay window", func(t *testing.T) {
		client := newTestClient(t, Config{CallbackTimestampTolerance: -1})
		longAgo := strconv.FormatInt(time.Now().Add(-24*time.Hour).UnixMilli(), 10)
		req := buildCallbackRequest(t, data, callbackOpts{timestamp: longAgo})
		called := false
		err := client.OnCallback(req, func(CallbackPayload, string) error {
			called = true
			return nil
		})
		if err != nil {
			t.Fatalf("OnCallback() error = %v", err)
		}
		if !called {
			t.Fatal("handler was not called")
		}
	})

	t.Run("non numeric timestamp rejected", func(t *testing.T) {
		client := newTestClient(t, Config{})
		req := buildCallbackRequest(t, data, callbackOpts{timestamp: "not-a-number"})
		assertSDKError(t, client.OnCallback(req, nil), ErrCodeSignatureInvalid)
	})
}

func TestOnCallbackInvalidSignatureAndBody(t *testing.T) {
	client := newTestClient(t, Config{})

	t.Run("invalid signature", func(t *testing.T) {
		req := buildCallbackRequest(t, map[string]any{"unitId": 1}, callbackOpts{overrideSig: "invalid"})
		assertSDKError(t, client.OnCallback(req, nil), ErrCodeSignatureInvalid)
	})

	t.Run("tampered body", func(t *testing.T) {
		original := map[string]any{"taskId": "TSK-001"}
		ts := nowMillis()
		sig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", original)
		body, _ := json.Marshal(map[string]any{"taskId": "TSK-999"})
		h := http.Header{}
		h.Set("X-App-Id", testAppID)
		h.Set("X-Timestamp", ts)
		h.Set("X-Signature", "sha256="+sig)
		err := client.OnCallback(CallbackRequest{Headers: h, Body: body}, nil)
		sdkErr := assertSDKError(t, err, ErrCodeSignatureInvalid)
		if !strings.Contains(sdkErr.Message, "Invalid callback signature") {
			t.Fatalf("message = %q", sdkErr.Message)
		}
	})

	t.Run("invalid JSON body", func(t *testing.T) {
		ts := nowMillis()
		sig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", nil)
		h := http.Header{}
		h.Set("X-App-Id", testAppID)
		h.Set("X-Timestamp", ts)
		h.Set("X-Signature", sig)
		err := client.OnCallback(CallbackRequest{Headers: h, Body: []byte("{not json")}, nil)
		sdkErr := assertSDKError(t, err, ErrCodeSignatureInvalid)
		if !strings.Contains(sdkErr.Message, "Invalid callback body") {
			t.Fatalf("message = %q", sdkErr.Message)
		}
	})

	t.Run("non object JSON body", func(t *testing.T) {
		ts := nowMillis()
		body := []byte(`[1,2]`)
		sig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", []any{1, 2})
		h := http.Header{}
		h.Set("X-App-Id", testAppID)
		h.Set("X-Timestamp", ts)
		h.Set("X-Signature", sig)
		err := client.OnCallback(CallbackRequest{Headers: h, Body: body}, nil)
		sdkErr := assertSDKError(t, err, ErrCodeSignatureInvalid)
		if !strings.Contains(sdkErr.Message, "JSON object") {
			t.Fatalf("message = %q", sdkErr.Message)
		}
	})
}

func TestOnCallbackHandlerError(t *testing.T) {
	client := newTestClient(t, Config{})
	wantErr := errors.New("business failure")
	req := buildCallbackRequest(t, map[string]any{"unitId": 1}, callbackOpts{})
	err := client.OnCallback(req, func(CallbackPayload, string) error { return wantErr })
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want handler error", err)
	}
}

func TestOnCallbackEmptyBody(t *testing.T) {
	client := newTestClient(t, Config{})
	ts := nowMillis()
	sig := NewCallbackService().BuildSignature(testAppSecret, testAppID, ts, "", CallbackPayload{})
	h := http.Header{}
	h.Set("X-App-Id", testAppID)
	h.Set("X-Timestamp", ts)
	h.Set("X-Signature", sig)
	var got CallbackPayload
	err := client.OnCallback(CallbackRequest{Headers: h, Body: nil}, func(p CallbackPayload, _ string) error {
		got = p
		return nil
	})
	if err != nil {
		t.Fatalf("OnCallback() error = %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("payload = %#v", got)
	}
}

func TestOnCallbackHTTP(t *testing.T) {
	client := newTestClient(t, Config{})
	data := map[string]any{"unitId": 42}
	req := buildCallbackRequest(t, data, callbackOpts{event: "transaction.completed"})
	httpReq := httptest.NewRequest(http.MethodPost, "/callback", bytes.NewReader(req.Body))
	httpReq.Header = req.Headers

	var gotEvent string
	if err := client.OnCallbackHTTP(httpReq, func(p CallbackPayload, event string) error {
		gotEvent = event
		return nil
	}); err != nil {
		t.Fatalf("OnCallbackHTTP() error = %v", err)
	}
	if gotEvent != "transaction.completed" {
		t.Fatalf("event = %q", gotEvent)
	}

	if err := client.OnCallbackHTTP(nil, nil); err == nil {
		t.Fatal("nil request should return an error")
	}
}
