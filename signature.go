package openplatform

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// SignatureType identifies the signature flavour used by an endpoint.
type SignatureType string

const (
	// SignatureTypeBasic is used by endpoints that do not operate on an
	// authorized resource (for example oauth/authorizeUrl).
	SignatureTypeBasic SignatureType = "basic"
	// SignatureTypeResource is used by endpoints bound to an authorizationId.
	SignatureTypeResource SignatureType = "resource"
)

// BasicInfo is the authentication block attached to every request.
type BasicInfo struct {
	AppID     string `json:"appId"`
	Timestamp int64  `json:"timestamp"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
}

// BasicInfoWithAuthorization is the authentication block for resource
// endpoints; it additionally carries the authorizationId.
type BasicInfoWithAuthorization struct {
	AppID           string `json:"appId"`
	Timestamp       int64  `json:"timestamp"`
	Nonce           string `json:"nonce"`
	Signature       string `json:"signature"`
	AuthorizationID string `json:"authorizationId"`
}

// requestBody is the request envelope: { "basic": {...}, "business": {...} }.
type requestBody struct {
	Basic    any `json:"basic"`
	Business any `json:"business"`
}

const nonceChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

var uuidRegex = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// MD5 returns the lowercase hex MD5 digest of data.
func MD5(data string) string {
	sum := md5.Sum([]byte(data))
	return hex.EncodeToString(sum[:])
}

// GenerateNonce returns a cryptographically random 32 character alphanumeric
// nonce (the default length used by the Node and Java SDKs).
func GenerateNonce() string {
	return GenerateNonceWithLength(32)
}

// GenerateNonceWithLength returns a cryptographically random alphanumeric
// nonce of the given length.
func GenerateNonceWithLength(length int) string {
	if length <= 0 {
		return ""
	}
	out := make([]byte, 0, length)
	// Rejection sampling keeps the distribution uniform (62 * 4 = 248).
	const limit = 256 - 256%len(nonceChars)
	var buf [64]byte
	for len(out) < length {
		if _, err := rand.Read(buf[:]); err != nil {
			// crypto/rand failures mean the OS entropy source is unusable.
			panic("openplatform: failed to generate nonce: " + err.Error())
		}
		for _, b := range buf {
			if int(b) >= limit {
				continue
			}
			out = append(out, nonceChars[int(b)%len(nonceChars)])
			if len(out) == length {
				break
			}
		}
	}
	return string(out)
}

// GetTimestamp returns the current Unix timestamp in seconds (not
// milliseconds), matching the request signature specification.
func GetTimestamp() int64 {
	return time.Now().Unix()
}

// IsValidUUID reports whether value is a valid RFC 4122 UUID (versions 1-5),
// matching the Node SDK's validation of appId.
func IsValidUUID(value string) bool {
	return uuidRegex.MatchString(value)
}

// IsTimestampValid reports whether timestamp is within toleranceSeconds of the
// current Unix time (seconds). When tolerance is omitted, 300 seconds (5
// minutes) is used.
func IsTimestampValid(timestamp int64, toleranceSeconds ...int64) bool {
	tolerance := int64(300)
	if len(toleranceSeconds) > 0 {
		tolerance = toleranceSeconds[0]
	}
	diff := GetTimestamp() - timestamp
	if diff < 0 {
		diff = -diff
	}
	return diff <= tolerance
}

// SerializeWithSortedKeys normalizes business to the canonical JSON string used
// for signing, matching the Node SDK exactly:
//
//   - object keys are sorted recursively (UTF-16 code unit order, like JS sort);
//   - array element order is preserved, but objects inside arrays are sorted;
//   - null / nil values at object level are dropped;
//   - nil array elements (and a nil top-level value) become {};
//   - JSON is compact (no spaces) and strings are encoded like JSON.stringify.
func SerializeWithSortedKeys(business any) string {
	return serializeCanonical(business, true)
}

// serializeCanonical serializes v to compact JSON after converting it to its
// JSON representation (so struct json tags and omitempty are honoured). When
// dropNulls is true it mirrors the signature sortKeys() rules (null object
// values dropped, null array elements normalized to {}); when false it mirrors
// the callback sortObjectKeys() rules (null values preserved).
func serializeCanonical(v any, dropNulls bool) string {
	if v == nil {
		if dropNulls {
			return "{}"
		}
		return "null"
	}
	// Round-trip through encoding/json: structs/maps/slices become the same
	// generic JSON tree that JS would see after JSON.parse / JSON.stringify.
	raw, err := json.Marshal(v)
	if err != nil {
		if dropNulls {
			return "{}"
		}
		return "null"
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		if dropNulls {
			return "{}"
		}
		return "null"
	}
	var buf bytes.Buffer
	writeCanonicalJSON(&buf, decoded, dropNulls)
	return buf.String()
}

func writeCanonicalJSON(buf *bytes.Buffer, v any, dropNulls bool) {
	switch t := v.(type) {
	case nil:
		if dropNulls {
			buf.WriteString("{}")
		} else {
			buf.WriteString("null")
		}
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return lessUTF16(keys[i], keys[j]) })
		buf.WriteByte('{')
		first := true
		for _, k := range keys {
			val := t[k]
			if dropNulls && val == nil {
				// Node sortKeys skips null/undefined object values.
				continue
			}
			if !first {
				buf.WriteByte(',')
			}
			first = false
			writeJSONString(buf, k)
			buf.WriteByte(':')
			writeCanonicalJSON(buf, val, dropNulls)
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			writeCanonicalJSON(buf, item, dropNulls)
		}
		buf.WriteByte(']')
	case string:
		writeJSONString(buf, t)
	case bool:
		if t {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case float64:
		writeJSONNumber(buf, t)
	case float32:
		writeJSONNumber(buf, float64(t))
	case json.Number:
		buf.WriteString(t.String())
	case int:
		buf.WriteString(strconv.Itoa(t))
	case int64:
		buf.WriteString(strconv.FormatInt(t, 10))
	case int32:
		buf.WriteString(strconv.FormatInt(int64(t), 10))
	default:
		// Anything else was already normalized by encoding/json; marshal it as
		// a last resort so callers still get valid JSON.
		if b, err := json.Marshal(t); err == nil {
			buf.Write(b)
		} else {
			buf.WriteString("null")
		}
	}
}

// writeJSONString encodes s the way JSON.stringify does: short escapes for
// control characters, no escaping of <, >, &, /, or non-ASCII characters, and
// no \u escape for U+2028/U+2029.
func writeJSONString(buf *bytes.Buffer, s string) {
	buf.WriteByte('"')
	const hexDigits = "0123456789abcdef"
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 {
				buf.WriteString(`\u00`)
				buf.WriteByte(hexDigits[(r>>4)&0xF])
				buf.WriteByte(hexDigits[r&0xF])
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

// writeJSONNumber formats a float64 the way JavaScript's JSON.stringify does.
func writeJSONNumber(buf *bytes.Buffer, f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		buf.WriteString("null")
		return
	}
	if f == 0 {
		// JSON.stringify(-0) === "0"
		buf.WriteByte('0')
		return
	}
	abs := math.Abs(f)
	if abs >= 1e-6 && abs < 1e21 {
		buf.WriteString(strconv.FormatFloat(f, 'f', -1, 64))
		return
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	if i := strings.IndexByte(s, 'e'); i >= 0 {
		mantissa, exp := s[:i], s[i+1:]
		sign := ""
		if len(exp) > 0 && (exp[0] == '+' || exp[0] == '-') {
			sign = exp[:1]
			exp = exp[1:]
		}
		exp = strings.TrimLeft(exp, "0")
		if exp == "" {
			exp = "0"
		}
		s = mantissa + "e" + sign + exp
	}
	buf.WriteString(s)
}

// lessUTF16 compares strings like JavaScript's default sort (UTF-16 code unit
// order), so key ordering matches the Node SDK and gateway.
func lessUTF16(a, b string) bool {
	if a == b {
		return false
	}
	a16 := utf16.Encode([]rune(a))
	b16 := utf16.Encode([]rune(b))
	n := len(a16)
	if len(b16) < n {
		n = len(b16)
	}
	for i := 0; i < n; i++ {
		if a16[i] != b16[i] {
			return a16[i] < b16[i]
		}
	}
	return len(a16) < len(b16)
}

// CalculateBasicSignature computes the Basic signature:
//
//	MD5(appSecret + appId + timestamp + nonce + MD5(JSON.stringify(sortKeys(business))))
func CalculateBasicSignature(appID, appSecret string, timestamp int64, nonce string, business any) string {
	businessMD5 := MD5(SerializeWithSortedKeys(business))
	signString := appID + strconv.FormatInt(timestamp, 10) + nonce + businessMD5
	return MD5(appSecret + signString)
}

// CalculateResourceSignature computes the Resource signature:
//
//	MD5(appSecret + appId + authorizationId + timestamp + nonce + MD5(JSON.stringify(sortKeys(business))))
func CalculateResourceSignature(appID, appSecret, authorizationID string, timestamp int64, nonce string, business any) string {
	businessMD5 := MD5(SerializeWithSortedKeys(business))
	signString := appID + authorizationID + strconv.FormatInt(timestamp, 10) + nonce + businessMD5
	return MD5(appSecret + signString)
}

// BuildBasicInfo builds the Basic authentication block for the given inputs.
func BuildBasicInfo(appID, appSecret string, timestamp int64, nonce string, business any) BasicInfo {
	return BasicInfo{
		AppID:     appID,
		Timestamp: timestamp,
		Nonce:     nonce,
		Signature: CalculateBasicSignature(appID, appSecret, timestamp, nonce, business),
	}
}

// BuildBasicInfoWithAuthorization builds the Resource authentication block
// (BasicInfo plus authorizationId).
func BuildBasicInfoWithAuthorization(appID, appSecret, authorizationID string, timestamp int64, nonce string, business any) BasicInfoWithAuthorization {
	return BasicInfoWithAuthorization{
		AppID:           appID,
		Timestamp:       timestamp,
		Nonce:           nonce,
		Signature:       CalculateResourceSignature(appID, appSecret, authorizationID, timestamp, nonce, business),
		AuthorizationID: authorizationID,
	}
}
