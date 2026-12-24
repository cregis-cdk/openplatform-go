package openplatform

import (
	"math"
	"strings"
	"testing"
)

const (
	testAppID     = "00000000-0000-4000-8000-000000000000"
	testAppSecret = "test-app-secret"
	testAuthID    = "11111111-1111-4111-8111-111111111111"
)

func TestMD5(t *testing.T) {
	if got := MD5("{}"); got != "99914b932bd37a50b983c5e7c90ae93b" {
		t.Fatalf("MD5({}) = %s", got)
	}
	if got := MD5(`{"key":"value"}`); got != "a7353f7cddce808de0032747a0b7be50" {
		t.Fatalf("MD5(key:value) = %s", got)
	}
}

func TestGenerateNonce(t *testing.T) {
	nonce := GenerateNonce()
	if len(nonce) != 32 {
		t.Fatalf("nonce length = %d, want 32", len(nonce))
	}
	for _, c := range nonce {
		if !strings.ContainsRune(nonceChars, c) {
			t.Fatalf("nonce contains invalid character %q", c)
		}
	}
	other := GenerateNonce()
	if nonce == other {
		t.Fatal("two nonces should differ")
	}
	if got := GenerateNonceWithLength(16); len(got) != 16 {
		t.Fatalf("GenerateNonceWithLength(16) length = %d", len(got))
	}
	if got := GenerateNonceWithLength(0); got != "" {
		t.Fatalf("GenerateNonceWithLength(0) = %q", got)
	}
}

func TestGetTimestampIsUnixSeconds(t *testing.T) {
	ts := GetTimestamp()
	if ts < 1_000_000_000 || ts > 2_000_000_000 {
		t.Fatalf("timestamp %d does not look like Unix seconds", ts)
	}
}

func TestIsValidUUID(t *testing.T) {
	valid := []string{
		testAppID,
		"550e8400-e29b-41d4-a716-446655440000",
		"11111111-1111-4111-8111-111111111111",
	}
	for _, v := range valid {
		if !IsValidUUID(v) {
			t.Errorf("IsValidUUID(%q) = false, want true", v)
		}
	}
	invalid := []string{"", "not-a-uuid", "00000000-0000-0000-0000-000000000000", "zzzzzzzz-zzzz-4zzz-8zzz-zzzzzzzzzzzz"}
	for _, v := range invalid {
		if IsValidUUID(v) {
			t.Errorf("IsValidUUID(%q) = true, want false", v)
		}
	}
}

// Golden values shared with the Node SDK test suite.
func TestCalculateBasicSignatureNodeGolden(t *testing.T) {
	const appID = "00000000-0000-4000-8000-000000000000"
	const appSecret = "test-app-secret"
	const timestamp = int64(1742947200)
	const nonce = "abc123def456"
	const authorizationID = "11111111-1111-4111-8111-111111111111"

	business := map[string]any{"key": "value"}
	if got := CalculateBasicSignature(appID, appSecret, timestamp, nonce, business); got != "ef2f001fc1afbd56b4008bef79bda694" {
		t.Fatalf("basic signature = %s, want ef2f001fc1afbd56b4008bef79bda694", got)
	}
	if got := CalculateResourceSignature(appID, appSecret, authorizationID, timestamp, nonce, business); got != "68002763ce9a8b5ca6f5a2d9199056d6" {
		t.Fatalf("resource signature = %s, want 68002763ce9a8b5ca6f5a2d9199056d6", got)
	}
}

// Golden values shared with the Java SDK test suite.
func TestCalculateSignatureJavaGolden(t *testing.T) {
	const appID = "550e8400-e29b-41d4-a716-446655440000"
	const appSecret = "test-secret-key"
	const authorizationID = "123e4567-e89b-12d3-a456-426614174000"
	const timestamp = int64(1742947200)
	const nonce = "abc123def456"

	business := map[string]any{"key": "value"}
	if got := CalculateBasicSignature(appID, appSecret, timestamp, nonce, business); got != "41efb76d9da6762a71fa4e74b9b19065" {
		t.Fatalf("basic signature = %s, want 41efb76d9da6762a71fa4e74b9b19065", got)
	}
	if got := CalculateResourceSignature(appID, appSecret, authorizationID, timestamp, nonce, business); got != "6d9a8bf996f20f28c870f76c1394fdb6" {
		t.Fatalf("resource signature = %s, want 6d9a8bf996f20f28c870f76c1394fdb6", got)
	}
}

func TestSignatureStabilityAndOrderIndependence(t *testing.T) {
	a := CalculateBasicSignature(testAppID, testAppSecret, 1742947200, "nonce", map[string]any{"a": 1, "b": 2})
	b := CalculateBasicSignature(testAppID, testAppSecret, 1742947200, "nonce", map[string]any{"b": 2, "a": 1})
	if a != b {
		t.Fatalf("signature must be key-order independent: %s != %s", a, b)
	}

	// Objects nested inside arrays must also be key-sorted.
	nestedA := map[string]any{
		"coinIds":        []any{map[string]any{"coinId": "CLCC", "network": "ethereum-sepolia"}},
		"primaryManager": []any{map[string]any{"unitId": 1, "coinId": "CLCC"}},
	}
	nestedB := map[string]any{
		"primaryManager": []any{map[string]any{"coinId": "CLCC", "unitId": 1}},
		"coinIds":        []any{map[string]any{"network": "ethereum-sepolia", "coinId": "CLCC"}},
	}
	if gotA, gotB := SerializeWithSortedKeys(nestedA), SerializeWithSortedKeys(nestedB); gotA != gotB {
		t.Fatalf("nested key sorting mismatch:\n%s\n%s", gotA, gotB)
	}

	// Array element order must be preserved.
	arrA := CalculateBasicSignature(testAppID, testAppSecret, 1742947200, "nonce", map[string]any{"items": []any{map[string]any{"i": 1}, map[string]any{"i": 2}}})
	arrB := CalculateBasicSignature(testAppID, testAppSecret, 1742947200, "nonce", map[string]any{"items": []any{map[string]any{"i": 2}, map[string]any{"i": 1}}})
	if arrA == arrB {
		t.Fatal("array element order must affect the signature")
	}
}

func TestSerializeWithSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{
			name: "nil top level",
			in:   nil,
			want: "{}",
		},
		{
			name: "empty map",
			in:   map[string]any{},
			want: "{}",
		},
		{
			name: "keys sorted",
			in:   map[string]any{"b": 2, "a": 1},
			want: `{"a":1,"b":2}`,
		},
		{
			name: "null values dropped",
			in:   map[string]any{"a": 1, "b": nil},
			want: `{"a":1}`,
		},
		{
			name: "nested map sorted",
			in:   map[string]any{"z": map[string]any{"b": 2, "a": 1}},
			want: `{"z":{"a":1,"b":2}}`,
		},
		{
			name: "array keeps order and sorts objects",
			in:   map[string]any{"items": []any{map[string]any{"b": 2, "a": 1}, map[string]any{"d": 4, "c": 3}}},
			want: `{"items":[{"a":1,"b":2},{"c":3,"d":4}]}`,
		},
		{
			name: "nil array element becomes empty object",
			in:   map[string]any{"items": []any{nil, map[string]any{"a": 1}}},
			want: `{"items":[{},{"a":1}]}`,
		},
		{
			name: "booleans",
			in:   map[string]any{"a": true, "b": false},
			want: `{"a":true,"b":false}`,
		},
		{
			name: "struct tags and omitempty",
			in: struct {
				A string `json:"a"`
				B string `json:"b,omitempty"`
				C string `json:"-"`
			}{A: "x", C: "hidden"},
			want: `{"a":"x"}`,
		},
		{
			name: "strings are not HTML escaped",
			in:   map[string]any{"s": `<a href="x">&`},
			want: `{"s":"<a href=\"x\">&"}`,
		},
		{
			name: "control characters use short escapes",
			in:   map[string]any{"s": "a\n\t\r\b\f\x01"},
			want: "{\"s\":\"a\\n\\t\\r\\b\\f\\u0001\"}",
		},
		{
			name: "non ascii preserved",
			in:   map[string]any{"s": "中文"},
			want: `{"s":"中文"}`,
		},
		{
			name: "JS number formatting",
			in: map[string]any{
				"a": 1e-7,
				"b": 1e21,
				"c": 1e20,
				"d": math.Copysign(0, -1),
				"e": 1000000.0,
				"f": 0.000001,
			},
			want: `{"a":1e-7,"b":1e+21,"c":100000000000000000000,"d":0,"e":1000000,"f":0.000001}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SerializeWithSortedKeys(tt.in); got != tt.want {
				t.Fatalf("SerializeWithSortedKeys() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestBuildBasicInfo(t *testing.T) {
	info := BuildBasicInfo(testAppID, testAppSecret, 1742947200, "abc123def456", map[string]any{"key": "value"})
	if info.AppID != testAppID || info.Timestamp != 1742947200 || info.Nonce != "abc123def456" {
		t.Fatalf("unexpected basic info: %+v", info)
	}
	if info.Signature != "ef2f001fc1afbd56b4008bef79bda694" {
		t.Fatalf("signature = %s", info.Signature)
	}

	auth := BuildBasicInfoWithAuthorization(testAppID, testAppSecret, testAuthID, 1742947200, "abc123def456", map[string]any{"key": "value"})
	if auth.AuthorizationID != testAuthID {
		t.Fatalf("authorizationId = %s", auth.AuthorizationID)
	}
	if auth.Signature != "68002763ce9a8b5ca6f5a2d9199056d6" {
		t.Fatalf("signature = %s", auth.Signature)
	}
}

func TestIsTimestampValid(t *testing.T) {
	now := GetTimestamp()
	if !IsTimestampValid(now) {
		t.Fatal("current timestamp should be valid")
	}
	if !IsTimestampValid(now - 300) {
		t.Fatal("timestamp 300s old should be valid by default")
	}
	if IsTimestampValid(now - 301) {
		t.Fatal("timestamp 301s old should be invalid by default")
	}
	if !IsTimestampValid(now-400, 600) {
		t.Fatal("custom tolerance should apply")
	}
}

func TestSignatureTypeConstants(t *testing.T) {
	if SignatureTypeBasic != "basic" || SignatureTypeResource != "resource" {
		t.Fatalf("unexpected signature types: %q %q", SignatureTypeBasic, SignatureTypeResource)
	}
}
