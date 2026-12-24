package openplatform

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func assertSDKError(t *testing.T, err error, wantCode SDKErrorCode) *SDKError {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error with code %s, got nil", wantCode)
	}
	var sdkErr *SDKError
	if !errors.As(err, &sdkErr) {
		t.Fatalf("expected *SDKError, got %T: %v", err, err)
	}
	if sdkErr.ErrorCode != wantCode {
		t.Fatalf("ErrorCode = %s, want %s (message: %s)", sdkErr.ErrorCode, wantCode, sdkErr.Message)
	}
	return sdkErr
}

func TestSDKErrorBasicFields(t *testing.T) {
	err := NewSDKError(ErrCodeAPIError, "boom", 500)
	if err.Error() != "boom" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if err.ErrorCode != ErrCodeAPIError {
		t.Fatalf("ErrorCode = %s", err.ErrorCode)
	}
	if err.HTTPStatus != 500 {
		t.Fatalf("HTTPStatus = %d", err.HTTPStatus)
	}
	if !err.IsRetryable() || !err.Retryable {
		t.Fatal("500 error should be retryable")
	}

	if err4xx := NewSDKError(ErrCodeAPIError, "bad", 400); err4xx.Retryable {
		t.Fatal("400 error should not be retryable")
	}
	if timeout := NewSDKError(ErrCodeHTTPTimeout, "timeout"); !timeout.Retryable {
		t.Fatal("HTTP_TIMEOUT should be retryable")
	}
	if cfg := NewConfigError(ErrCodeConfigMissingAppID, "missing"); cfg.Retryable {
		t.Fatal("config errors should not be retryable")
	}
}

func TestSDKErrorToJSON(t *testing.T) {
	err := FromAPIResponse(CustodyBoardNotExist, "BOARD_NOT_EXIST", 200, "trace-1")
	m := err.ToJSON()
	if m["name"] != "SDKError" || m["code"] != "CUSTODY_STATE_ERROR" {
		t.Fatalf("ToJSON = %#v", m)
	}
	if m["apiCode"] != CustodyBoardNotExist {
		t.Fatalf("apiCode = %#v", m["apiCode"])
	}
	if m["apiConstant"] != "BOARD_NOT_EXIST" {
		t.Fatalf("apiConstant = %#v", m["apiConstant"])
	}
	if m["isRetryable"] != false {
		t.Fatalf("isRetryable = %#v", m["isRetryable"])
	}
	// Errors with no API code map apiCode to nil.
	local := NewSDKError(ErrCodeAPINotFound, "not found").ToJSON()
	if local["apiCode"] != nil || local["apiConstant"] != nil {
		t.Fatalf("local error ToJSON = %#v", local)
	}
}

func TestFromAPIResponseGatewayCodes(t *testing.T) {
	tests := []struct {
		code int
		want SDKErrorCode
	}{
		{40001, ErrCodeValidationMissingRequired},
		{40002, ErrCodeValidationInvalidFormat},
		{40101, ErrCodeAPIUnauthorized},
		{40102, ErrCodeAPIUnauthorized},
		{40103, ErrCodeAPIUnauthorized},
		{40104, ErrCodeAPIUnauthorized},
		{40105, ErrCodeAPIUnauthorized},
		{40106, ErrCodeAPIUnauthorized},
		{40107, ErrCodeAPIUnauthorized},
		{40301, ErrCodeAPIForbidden},
		{40401, ErrCodeAPINotFound},
		{40901, ErrCodeAPIConflict},
		{40902, ErrCodeAPIConflict},
		{42901, ErrCodeAPIRateLimited},
		{500, ErrCodeAPIServerError},
		{50001, ErrCodeAPIServerError},
		{50301, ErrCodeAPIServerError},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("code_%d", tt.code), func(t *testing.T) {
			err := FromAPIResponse(tt.code, "x", 400, "t")
			if err.ErrorCode != tt.want {
				t.Fatalf("ErrorCode = %s, want %s", err.ErrorCode, tt.want)
			}
			if err.APICode != tt.code {
				t.Fatalf("APICode = %d, want %d", err.APICode, tt.code)
			}
			if err.TraceID != "t" {
				t.Fatalf("TraceID = %q", err.TraceID)
			}
			if err.Details["traceId"] != "t" || err.Details["apiCode"] != tt.code {
				t.Fatalf("Details = %#v", err.Details)
			}
		})
	}

	err := FromAPIResponse(45000, "custom", 400, "t")
	if err.ErrorCode != ErrCodeAPIError {
		t.Fatalf("ErrorCode = %s", err.ErrorCode)
	}
	if !strings.Contains(err.Message, "[45000]") {
		t.Fatalf("Message = %q, want [45000]", err.Message)
	}
}

func TestCustodyErrorMapping(t *testing.T) {
	t.Run("BOARD_NOT_EXIST", func(t *testing.T) {
		err := FromAPIResponse(CustodyBoardNotExist, "BOARD_NOT_EXIST", 200, "t")
		if err.ErrorCode != ErrCodeCustodyStateError {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
		if err.APICode != CustodyBoardNotExist {
			t.Fatalf("APICode = %d", err.APICode)
		}
		if err.APIConstant != "BOARD_NOT_EXIST" || err.Constant() != "BOARD_NOT_EXIST" {
			t.Fatalf("APIConstant = %q", err.APIConstant)
		}
		if err.Category != CustodyCategoryState {
			t.Fatalf("Category = %s", err.Category)
		}
		if !strings.Contains(err.Message, "BOARD_NOT_EXIST") {
			t.Fatalf("Message = %q", err.Message)
		}
		if err.Retryable {
			t.Fatal("BOARD_NOT_EXIST should not be retryable")
		}
	})

	t.Run("ACCOUNT_NOT_EXIST", func(t *testing.T) {
		err := FromAPIResponse(CustodyAccountNotExist, "ACCOUNT_NOT_EXIST", 200, "")
		if err.ErrorCode != ErrCodeCustodyStateError {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
		if !strings.Contains(err.Message, "does not belong to this company") {
			t.Fatalf("Message = %q", err.Message)
		}
		info, ok := GetCustodyErrorInfo(CustodyAccountNotExist)
		if !ok || !strings.Contains(info.MeaningZh, "账户不存在") {
			t.Fatalf("custody info = %+v", info)
		}
	})

	t.Run("THIRD_PARTY_RESOURCE_KEY_NOT_EXISTS", func(t *testing.T) {
		err := FromAPIResponse(CustodyThirdPartyResourceKeyNotExists, "THIRD_PARTY_RESOURCE_KEY_NOT_EXISTS", 200, "")
		if err.ErrorCode != ErrCodeCustodyResourceNotExists {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
	})

	t.Run("insufficient funds", func(t *testing.T) {
		for _, code := range []int{CustodyAccountBalanceNotEnough, CustodyAddressBalanceNotEnough} {
			err := FromAPIResponse(code, "X", 200, "")
			if err.ErrorCode != ErrCodeCustodyInsufficientFunds {
				t.Fatalf("code %d -> %s", code, err.ErrorCode)
			}
		}
	})

	t.Run("NETWORK_NOT_SUPPORT", func(t *testing.T) {
		err := FromAPIResponse(CustodyNetworkNotSupport, "NETWORK_NOT_SUPPORT", 200, "")
		if err.ErrorCode != ErrCodeCustodyValidationError {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
	})

	t.Run("infra code retryable", func(t *testing.T) {
		err := FromAPIResponse(CustodyAddressBalanceCheckFailed, "ADDRESS_BALANCE_CHECK_FAILED", 200, "")
		if err.Category != CustodyCategoryInfra {
			t.Fatalf("Category = %s", err.Category)
		}
		if !err.Retryable {
			t.Fatal("ADDRESS_BALANCE_CHECK_FAILED should be retryable")
		}
	})

	t.Run("gateway 500 mapped server error retryable", func(t *testing.T) {
		err := FromAPIResponse(500, "Request failed with status code 502", 500, "")
		if err.ErrorCode != ErrCodeAPIServerError {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
		if err.APIConstant != "" {
			t.Fatalf("APIConstant = %q", err.APIConstant)
		}
		if !err.Retryable {
			t.Fatal("500 should be retryable")
		}
	})

	t.Run("unknown 4xxxx code", func(t *testing.T) {
		err := FromAPIResponse(45000, "boom", 200, "")
		if err.ErrorCode != ErrCodeAPIError {
			t.Fatalf("ErrorCode = %s", err.ErrorCode)
		}
		if !err.IsRetryable() == false {
			t.Fatal("unknown code at HTTP 200 should not be retryable")
		}
	})
}

func TestCustodyHelpers(t *testing.T) {
	custodyErr := FromAPIResponse(CustodyBoardNotExist, "x", 200, "")
	if !IsCustodyError(custodyErr) {
		t.Fatal("IsCustodyError(400030) = false")
	}
	if IsCustodyError(FromAPIResponse(40102, "x", 401, "")) {
		t.Fatal("IsCustodyError(40102) = true")
	}
	if IsCustodyError(errors.New("x")) {
		t.Fatal("IsCustodyError(plain error) = true")
	}
	if !IsRetryableError(FromAPIResponse(CustodyAddressBalanceCheckFailed, "x", 200, "")) {
		t.Fatal("IsRetryableError(400441) = false")
	}
	if IsRetryableError(FromAPIResponse(CustodyBoardNotExist, "x", 200, "")) {
		t.Fatal("IsRetryableError(400030) = true")
	}
	if !custodyErr.IsCustodyError() {
		t.Fatal("SDKError.IsCustodyError() = false")
	}
	if _, ok := AsSDKError(custodyErr); !ok {
		t.Fatal("AsSDKError failed")
	}
}

func TestCustodyRegistryConsistency(t *testing.T) {
	if len(CustodyErrorInfos) != 35 {
		t.Fatalf("CustodyErrorInfos has %d entries, want 35", len(CustodyErrorInfos))
	}
	if got := CustodyErrorInfos[CustodyBoardNotExist].Constant; got != "BOARD_NOT_EXIST" {
		t.Fatalf("400030 constant = %q", got)
	}
	if got := CustodyErrorInfos[300004].Constant; got != "ACCOUNT_BALANCE_NOT_ENOUGH" {
		t.Fatalf("300004 constant = %q", got)
	}
	if got := CustodyErrorInfos[120042].Constant; got != "ONLY_ACQUIRING_ACCOUNT_ALLOWED" {
		t.Fatalf("120042 constant = %q", got)
	}
	validCategories := map[CustodyErrorCategory]bool{
		CustodyCategoryValidation: true,
		CustodyCategoryAuth:       true,
		CustodyCategoryState:      true,
		CustodyCategoryCapacity:   true,
		CustodyCategoryInfra:      true,
	}
	for code, info := range CustodyErrorInfos {
		if info.Constant == "" {
			t.Errorf("code %d has empty Constant", code)
		}
		if info.Meaning == "" {
			t.Errorf("code %d has empty Meaning", code)
		}
		if info.MeaningZh == "" {
			t.Errorf("code %d has empty MeaningZh", code)
		}
		if !validCategories[info.Category] {
			t.Errorf("code %d has invalid category %q", code, info.Category)
		}
		if info.Retryable && info.Category != CustodyCategoryInfra {
			t.Errorf("code %d is retryable but category is %s", code, info.Category)
		}
	}

	if !containsInt(CustodyErrorsByRoute["treasury-payout"], CustodyAccountBalanceNotEnough) {
		t.Error("treasury-payout route should contain ACCOUNT_BALANCE_NOT_ENOUGH")
	}
	if !containsInt(CustodyErrorsByRoute["board-init"], CustodySignerNotExistOrNotEnough) {
		t.Error("board-init route should contain SIGNER_NOT_EXIST_OR_NOT_ENOUGH")
	}
	for route, codes := range CustodyErrorsByRoute {
		if len(codes) == 0 {
			t.Errorf("route %q has no codes", route)
		}
		for _, code := range codes {
			if _, ok := CustodyErrorInfos[code]; !ok {
				t.Errorf("route %q references unknown custody code %d", route, code)
			}
		}
	}
}

func containsInt(list []int, want int) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func TestErrorCodeMessagesComplete(t *testing.T) {
	for _, code := range AllSDKErrorCodes {
		if ErrorCodeMessages[code] == "" {
			t.Errorf("ErrorCodeMessages missing %s", code)
		}
	}
	if len(AllSDKErrorCodes) != 28 {
		t.Fatalf("AllSDKErrorCodes has %d entries", len(AllSDKErrorCodes))
	}
	if len(ErrorCodeMessages) != len(AllSDKErrorCodes) {
		t.Fatalf("ErrorCodeMessages has %d entries, want %d", len(ErrorCodeMessages), len(AllSDKErrorCodes))
	}
}
