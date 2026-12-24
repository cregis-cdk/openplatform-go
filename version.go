// Package openplatform implements the official Go SDK for the Cregis
// OpenPlatform API.
//
// The SDK mirrors the Node.js and Java SDKs: it signs requests with the
// Basic / Resource MD5 signature algorithm, unwraps the gateway response
// envelope, maps custody business errors, verifies callback HMAC-SHA256
// signatures, and exposes all third-party business endpoints.
package openplatform

// SDK identification constants. The gateway records the User-Agent and
// X-SDK-* headers in its API logs, so keep these in sync with tags/releases.
const (
	// SDKName is the Go module path reported to the gateway.
	SDKName = "github.com/cregis-kit/openplatform-go"

	// Version is the SDK version reported to the gateway.
	Version = "0.1.0"

	// SDKVersion is an alias of Version kept for symmetry with the other SDKs.
	SDKVersion = Version

	// SDKLanguage is the implementation language reported to the gateway.
	SDKLanguage = "go"

	// UserAgent is the value of the User-Agent request header.
	UserAgent = SDKName + "/" + SDKVersion + " (" + SDKLanguage + ")"
)
