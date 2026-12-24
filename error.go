package openplatform

import (
	"errors"
	"strconv"
	"strings"
)

// SDKErrorCode is the SDK-level error code assigned to an SDKError.
type SDKErrorCode string

// SDK error codes (mirroring the Node SDK's SDKErrorCode enum).
const (
	// Configuration errors
	ErrCodeConfigMissingBaseURL   SDKErrorCode = "CONFIG_MISSING_BASE_URL"
	ErrCodeConfigMissingAppID     SDKErrorCode = "CONFIG_MISSING_APP_ID"
	ErrCodeConfigMissingAppSecret SDKErrorCode = "CONFIG_MISSING_APP_SECRET"
	ErrCodeConfigInvalidAppID     SDKErrorCode = "CONFIG_INVALID_APP_ID"

	// Token errors
	ErrCodeTokenNotFound      SDKErrorCode = "TOKEN_NOT_FOUND"
	ErrCodeTokenExpired       SDKErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenRefreshFailed SDKErrorCode = "TOKEN_REFRESH_FAILED"

	// Signature errors
	ErrCodeSignatureInvalid          SDKErrorCode = "SIGNATURE_INVALID"
	ErrCodeSignatureTimestampInvalid SDKErrorCode = "SIGNATURE_TIMESTAMP_INVALID"
	ErrCodeSignatureNonceMissing     SDKErrorCode = "SIGNATURE_NONCE_MISSING"

	// HTTP errors
	ErrCodeHTTPRequestFailed SDKErrorCode = "HTTP_REQUEST_FAILED"
	ErrCodeHTTPTimeout       SDKErrorCode = "HTTP_TIMEOUT"
	ErrCodeHTTPNetworkError  SDKErrorCode = "HTTP_NETWORK_ERROR"

	// API errors
	ErrCodeAPIError        SDKErrorCode = "API_ERROR"
	ErrCodeAPIUnauthorized SDKErrorCode = "API_UNAUTHORIZED"
	ErrCodeAPIForbidden    SDKErrorCode = "API_FORBIDDEN"
	ErrCodeAPINotFound     SDKErrorCode = "API_NOT_FOUND"
	ErrCodeAPIConflict     SDKErrorCode = "API_CONFLICT"
	ErrCodeAPIRateLimited  SDKErrorCode = "API_RATE_LIMITED"
	ErrCodeAPIServerError  SDKErrorCode = "API_SERVER_ERROR"

	// Validation errors
	ErrCodeValidationError           SDKErrorCode = "VALIDATION_ERROR"
	ErrCodeValidationMissingRequired SDKErrorCode = "VALIDATION_MISSING_REQUIRED"
	ErrCodeValidationInvalidFormat   SDKErrorCode = "VALIDATION_INVALID_FORMAT"

	// Custody business errors (4xxxx / 300004 / 120042 after the gateway)
	ErrCodeCustodyValidationError   SDKErrorCode = "CUSTODY_VALIDATION_ERROR"
	ErrCodeCustodyStateError        SDKErrorCode = "CUSTODY_STATE_ERROR"
	ErrCodeCustodyResourceNotExists SDKErrorCode = "CUSTODY_RESOURCE_NOT_EXISTS"
	ErrCodeCustodyInsufficientFunds SDKErrorCode = "CUSTODY_INSUFFICIENT_FUNDS"
	ErrCodeCustodyBusinessError     SDKErrorCode = "CUSTODY_BUSINESS_ERROR"
)

// AllSDKErrorCodes lists every SDKErrorCode constant.
var AllSDKErrorCodes = []SDKErrorCode{
	ErrCodeConfigMissingBaseURL,
	ErrCodeConfigMissingAppID,
	ErrCodeConfigMissingAppSecret,
	ErrCodeConfigInvalidAppID,
	ErrCodeTokenNotFound,
	ErrCodeTokenExpired,
	ErrCodeTokenRefreshFailed,
	ErrCodeSignatureInvalid,
	ErrCodeSignatureTimestampInvalid,
	ErrCodeSignatureNonceMissing,
	ErrCodeHTTPRequestFailed,
	ErrCodeHTTPTimeout,
	ErrCodeHTTPNetworkError,
	ErrCodeAPIError,
	ErrCodeAPIUnauthorized,
	ErrCodeAPIForbidden,
	ErrCodeAPINotFound,
	ErrCodeAPIConflict,
	ErrCodeAPIRateLimited,
	ErrCodeAPIServerError,
	ErrCodeValidationError,
	ErrCodeValidationMissingRequired,
	ErrCodeValidationInvalidFormat,
	ErrCodeCustodyValidationError,
	ErrCodeCustodyStateError,
	ErrCodeCustodyResourceNotExists,
	ErrCodeCustodyInsufficientFunds,
	ErrCodeCustodyBusinessError,
}

// ErrorCodeMessages holds a default human-readable message for every error code.
var ErrorCodeMessages = map[SDKErrorCode]string{
	ErrCodeConfigMissingBaseURL:      "Configuration missing: baseUrl is required",
	ErrCodeConfigMissingAppID:        "Configuration missing: appId is required",
	ErrCodeConfigMissingAppSecret:    "Configuration missing: appSecret is required",
	ErrCodeConfigInvalidAppID:        "Configuration invalid: appId must be a valid UUID",
	ErrCodeTokenNotFound:             "Token not found in response",
	ErrCodeTokenExpired:              "Access token has expired",
	ErrCodeTokenRefreshFailed:        "Failed to refresh access token",
	ErrCodeSignatureInvalid:          "Invalid request signature",
	ErrCodeSignatureTimestampInvalid: "Request timestamp is invalid or expired",
	ErrCodeSignatureNonceMissing:     "Request nonce is missing",
	ErrCodeHTTPRequestFailed:         "HTTP request failed",
	ErrCodeHTTPTimeout:               "Request timed out",
	ErrCodeHTTPNetworkError:          "Network connection error",
	ErrCodeAPIError:                  "API request failed",
	ErrCodeAPIUnauthorized:           "Authentication failed",
	ErrCodeAPIForbidden:              "Access forbidden",
	ErrCodeAPINotFound:               "Resource not found",
	ErrCodeAPIConflict:               "Resource conflict",
	ErrCodeAPIRateLimited:            "Rate limit exceeded",
	ErrCodeAPIServerError:            "Server error",
	ErrCodeValidationError:           "Validation error",
	ErrCodeValidationMissingRequired: "Missing required field",
	ErrCodeValidationInvalidFormat:   "Invalid field format",
	ErrCodeCustodyValidationError:    "Custody rejected the request (invalid parameters or business rule)",
	ErrCodeCustodyStateError:         "Custody rejected the request because of the current state (missing/duplicate/pending)",
	ErrCodeCustodyResourceNotExists:  "resourceKey does not exist or is not active in custody (400103)",
	ErrCodeCustodyInsufficientFunds:  "Insufficient balance or poolable amount in custody",
	ErrCodeCustodyBusinessError:      "Other custody business error (see apiCode/apiConstant)",
}

// SDKError is the unified error type returned by the SDK.
//
// It carries the mapped SDK error code, the HTTP status, the raw business code
// returned by the gateway/custody backend, the trace id, and (for custody
// business codes) the symbolic constant, meaning, category and retryability.
type SDKError struct {
	// ErrorCode is the mapped SDK error code.
	ErrorCode SDKErrorCode
	// Message is the human-readable error message.
	Message string
	// HTTPStatus is the HTTP status code (0 when no HTTP response was received).
	HTTPStatus int
	// APICode is the raw numeric business code from the gateway/custody
	// response body (0 when the error did not originate from an API response).
	APICode int
	// TraceID is the gateway trace id, when present.
	TraceID string
	// APIConstant is the symbolic custody error constant (e.g. BOARD_NOT_EXIST)
	// when the API code is a known custody code.
	APIConstant string
	// APIMeaning is the English meaning of the custody error code.
	APIMeaning string
	// Category is the custody error category (VALIDATION/AUTH/STATE/CAPACITY/INFRA).
	Category CustodyErrorCategory
	// Retryable reports whether retrying the same request can help.
	Retryable bool
	// Details carries extra context (traceId / apiCode) for API-response errors.
	Details map[string]any
	// Cause is the underlying transport error, when applicable.
	Cause error
}

var _ error = (*SDKError)(nil)

// Error implements the error interface.
func (e *SDKError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return string(e.ErrorCode)
}

// Unwrap returns the underlying error, if any.
func (e *SDKError) Unwrap() error {
	return e.Cause
}

// IsRetryable reports whether the error is safe to retry.
func (e *SDKError) IsRetryable() bool {
	return e.Retryable
}

// Constant returns the symbolic custody error constant when present (an alias
// for APIConstant, mirroring the Node SDK's `constant` getter).
func (e *SDKError) Constant() string {
	return e.APIConstant
}

// IsCustodyError reports whether the error carries a known custody business code.
func (e *SDKError) IsCustodyError() bool {
	if e == nil || e.APICode == 0 {
		return false
	}
	_, ok := CustodyErrorInfos[e.APICode]
	return ok
}

// ToJSON serializes the error to a map suitable for structured logging.
func (e *SDKError) ToJSON() map[string]any {
	m := map[string]any{
		"name":        "SDKError",
		"code":        string(e.ErrorCode),
		"message":     e.Message,
		"isRetryable": e.Retryable,
	}
	m["httpStatus"] = e.HTTPStatus
	if e.APICode != 0 {
		m["apiCode"] = e.APICode
	} else {
		m["apiCode"] = nil
	}
	if e.APIConstant != "" {
		m["apiConstant"] = e.APIConstant
	} else {
		m["apiConstant"] = nil
	}
	if e.APIMeaning != "" {
		m["apiMeaning"] = e.APIMeaning
	} else {
		m["apiMeaning"] = nil
	}
	if e.Category != "" {
		m["category"] = string(e.Category)
	} else {
		m["category"] = nil
	}
	m["traceId"] = e.TraceID
	m["details"] = e.Details
	return m
}

// NewSDKError creates a local SDK error with the given code and message. An
// optional HTTP status may be supplied for status-based retryability.
func NewSDKError(code SDKErrorCode, message string, httpStatus ...int) *SDKError {
	status := 0
	if len(httpStatus) > 0 {
		status = httpStatus[0]
	}
	e := &SDKError{ErrorCode: code, Message: message, HTTPStatus: status}
	e.Retryable = determineRetryable(code, status)
	return e
}

// NewConfigError creates a configuration error.
func NewConfigError(code SDKErrorCode, message string) *SDKError {
	return NewSDKError(code, message)
}

// NewNetworkError wraps a transport error as an SDKError. A timeout-like error
// becomes HTTP_TIMEOUT; all other transport failures become HTTP_NETWORK_ERROR.
func NewNetworkError(err error) *SDKError {
	if err != nil && strings.Contains(err.Error(), "timeout") {
		return &SDKError{
			ErrorCode:  ErrCodeHTTPTimeout,
			Message:    "Request timeout",
			HTTPStatus: 0,
			Retryable:  true,
			Cause:      err,
		}
	}
	message := "Network error"
	if err != nil {
		message = "Network error: " + err.Error()
	}
	return &SDKError{
		ErrorCode:  ErrCodeHTTPNetworkError,
		Message:    message,
		HTTPStatus: 0,
		Retryable:  true,
		Cause:      err,
	}
}

// FromAPIResponse builds an SDKError from a gateway/custody response body.
func FromAPIResponse(code int, message string, httpStatus int, traceID string) *SDKError {
	mappedCode, mappedMessage := mapAPIError(code, message)
	e := &SDKError{
		ErrorCode:  mappedCode,
		Message:    mappedMessage,
		HTTPStatus: httpStatus,
		APICode:    code,
		TraceID:    traceID,
		Details: map[string]any{
			"traceId": traceID,
			"apiCode": code,
		},
	}
	if info, ok := CustodyErrorInfos[code]; ok {
		e.APIConstant = info.Constant
		e.APIMeaning = info.Meaning
		e.Category = info.Category
		e.Retryable = info.Retryable
	} else {
		e.Retryable = determineRetryable(mappedCode, httpStatus)
	}
	return e
}

// determineRetryable mirrors the Node SDK's determineRetryable().
func determineRetryable(code SDKErrorCode, httpStatus int) bool {
	// Retry on 5xx server errors (and transport failures reported with status 0).
	if httpStatus != 0 {
		return httpStatus >= 500
	}
	switch code {
	case ErrCodeHTTPTimeout, ErrCodeHTTPNetworkError, ErrCodeAPIRateLimited, ErrCodeAPIServerError:
		return true
	}
	return false
}

// mapAPIError maps a gateway/custody business code to an SDK error code and
// human-readable message, mirroring the Node SDK.
func mapAPIError(code int, message string) (SDKErrorCode, string) {
	switch code {
	case 40001:
		return ErrCodeValidationMissingRequired, "Missing required parameter: " + message
	case 40002:
		return ErrCodeValidationInvalidFormat, "Invalid parameter format: " + message
	case 40101, 40102, 40103, 40104, 40105, 40106, 40107:
		return ErrCodeAPIUnauthorized, "Authentication failed: " + message
	case 40301:
		return ErrCodeAPIForbidden, "Access denied: " + message
	case 40401:
		return ErrCodeAPINotFound, "Resource not found: " + message
	case 40901, 40902:
		return ErrCodeAPIConflict, "Conflict: " + message
	case 42901:
		return ErrCodeAPIRateLimited, "Rate limit exceeded: " + message
	case 500:
		return ErrCodeAPIServerError, "Upstream failure (gateway dropped custody body): " + message
	case 50001:
		return ErrCodeAPIServerError, "Server error: " + message
	case 50301:
		return ErrCodeAPIServerError, "Service unavailable: " + message
	}

	// Custody business codes (docs/third-party-api-error-codes.md).
	if info, ok := CustodyErrorInfos[code]; ok {
		text := custodyErrorText(code, info, message)
		switch code {
		case CustodyThirdPartyResourceKeyNotExists:
			return ErrCodeCustodyResourceNotExists, text
		case CustodyAccountBalanceNotEnough, CustodyAddressBalanceNotEnough:
			return ErrCodeCustodyInsufficientFunds, text
		}
		switch info.Category {
		case CustodyCategoryValidation:
			return ErrCodeCustodyValidationError, text
		case CustodyCategoryState:
			return ErrCodeCustodyStateError, text
		default:
			return ErrCodeCustodyBusinessError, text
		}
	}

	if code >= 40000 && code < 50000 {
		return ErrCodeAPIError, "API error [" + strconv.Itoa(code) + "]: " + message
	}
	return ErrCodeAPIError, message
}

// IsCustodyError reports whether err is an *SDKError carrying a known custody
// business code.
func IsCustodyError(err error) bool {
	var sdkErr *SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return sdkErr.IsCustodyError()
}

// IsRetryableError reports whether err is an *SDKError flagged retryable.
func IsRetryableError(err error) bool {
	var sdkErr *SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return sdkErr.Retryable
}

// AsSDKError extracts an *SDKError from err, if present.
func AsSDKError(err error) (*SDKError, bool) {
	var sdkErr *SDKError
	if errors.As(err, &sdkErr) {
		return sdkErr, true
	}
	return nil, false
}
