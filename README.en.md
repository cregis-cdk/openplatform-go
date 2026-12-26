<p align="center">English | <a href="./README.md">简体中文</a></p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/cregis-cdk/.github/main/assets/logo-horizontal-white.svg">
    <img src="https://raw.githubusercontent.com/cregis-cdk/.github/main/assets/logo-horizontal.svg" width="320" alt="Cregis CDK">
  </picture>
</p>

<p align="center">
  <a href="https://cregis-cdk.github.io">Website</a> ·
  <a href="https://github.com/cregis-cdk">GitHub Organization</a> ·
  <a href="https://github.com/cregis-cdk/openplatform-go">Go SDK</a>
</p>

<p align="center">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/go-1.21%2B-00ADD8.svg" alt="Go 1.21+"></a>
  <a href="https://pkg.go.dev/github.com/cregis-cdk/openplatform-go"><img src="https://img.shields.io/badge/module-github.com%2Fcregis--cdk%2Fopenplatform--go-blue.svg" alt="module github.com/cregis-cdk/openplatform-go"></a>
</p>

# Cregis OpenPlatform Go SDK

## Introduction

The official Go SDK for Cregis Custody OpenPlatform, with package name `openplatform` and current version `0.1.0`. It implements the same protocol as the Node SDK and Java SDK and depends only on the Go standard library.

- **Automatic signing**: two types of MD5 signatures — Basic (OAuth / merchant registration) and Resource (business APIs, carrying `authorizationId`); the request body is always `{ "basic": {...}, "business": {...} }`
- **Consistent canonicalization**: recursive key sorting inside nested objects / arrays, `null` handling, and number formatting are all fully consistent with the Node SDK
- **Unified error model**: `*openplatform.SDKError`, retaining the gateway business code `apiCode` and `traceId`, with a built-in Custody business error code table (`4xxxx` / `300004` / `120042`) and retry determination
- **Callback verification**: HMAC-SHA256 verification, timestamp replay protection, `X-App-Id` validation, directly usable with `net/http`
- **Complete API coverage**: covers all business APIs including OAuth authorization, merchant / user / board, treasury unit, addresses, coins / fund control / whitelist, payout / pooling, approval tasks, and transaction record queries
- **Zero third-party dependencies**: uses only the Go standard library

## Access Modes & Vault Environment

The OpenPlatform supports three access modes. **The vault runtime environment (TEE) is determined by the provisioning method and the authorizing entity**:

| Access Mode | Identity Relationship | Authorization & Calls | Who Determines the Vault Environment |
| --- | --- | --- | --- |
| 1. Target enterprise authorizes the developer to act on its behalf | The developer has no Custody enterprise identity; the target enterprise does | The target enterprise completes authorization on the authorization page; the developer uses `authorizationId` to create treasury units, initiate payouts, etc. on behalf of the target enterprise | The target enterprise (its enterprise environment in Custody) |
| 2. Developer has its own enterprise and creates treasury units for target customers to use | The developer has a Custody enterprise identity; the target customer does not need one | The developer's enterprise authorizes its own app, then creates treasury units for direct use by target customers | The developer enterprise (DEDICATED enterprises use an independent TEE) |
| 3. Developer has its own enterprise and provisions enterprises on behalf of target customers | The developer has a Custody enterprise identity; the customer enterprise is provisioned by the platform | The host enterprise (the developer's own enterprise) completes authorization first, then calls `registerMerchant` to provision the customer enterprise, vault, and project | The host enterprise authorization determines the sharing scope (see below) |

**Vault Runtime Environment (TEE) Notes**

- Enterprises created **directly through the Custody platform** are **DEDICATED enterprises** with an independent TEE environment.
- Enterprises created **through third-party platform APIs** (`merchant/register`) are all of the **SHARED shared TEE type**, with two sharing modes:
  - **Public security domain**: when no independent DEDICATED enterprise provides a TEE environment, the enterprise shares the platform's public TEE security environment.
  - **Private security domain**: when the business service provider (developer) has registered a DEDICATED enterprise in Custody, the enterprises it provisions for merchants share that independent TEE (private security domain).
- In mode 3, the environment of hosted enterprises is determined automatically by the host enterprise authorization — no environment parameters are needed.
- Corresponding SDK methods: authorization `GetAuthorizationURL(...)`; mode 3 enterprise provisioning `RegisterMerchantWithAuthorization(ctx, authorizationID, request)`.

---

## Contents

- [Access Modes & Vault Environment](#access-modes--vault-environment)
- [Requirements](#requirements)
- [Installation](#installation)
- [Quick Start](#quick-start)
  - [Complete Flow Example](#complete-flow-example)
- [Configuration](#configuration)
- [Authentication & Signing](#authentication--signing)
  - [Two Signature Types](#two-signature-types)
  - [business Normalization](#business-normalization)
  - [Request Headers & Version](#request-headers--version)
  - [Signing Helpers](#signing-helpers)
- [API Reference](#api-reference)
  - [Conventions](#conventions)
  - [OAuth Authorization](#oauth-authorization)
  - [Merchant / User / Board](#merchant--user--board)
  - [Treasury Unit](#treasury-unit)
  - [Addresses](#addresses)
  - [Coins / Fund Control / Whitelist](#coins--fund-control--whitelist)
  - [Payout & Pooling](#payout--pooling)
  - [Task Approval](#task-approval)
  - [Transaction Records](#transaction-records)
- [Callback Verification](#callback-verification)
  - [HTTP Handler Example](#http-handler-example)
  - [Constructing Requests Manually](#constructing-requests-manually)
  - [Using CallbackService Directly](#using-callbackservice-directly)
- [Error Handling](#error-handling)
  - [Error Code Mapping](#error-code-mapping)
  - [Custody Business Codes](#custody-business-codes)
  - [SDK Error Code Constants](#sdk-error-code-constants)
- [Environment Endpoints](#environment-endpoints)
- [Related Links](#related-links)
- [License](#license)

---

## Requirements

- Go 1.21+ (`go.mod` declares `go 1.21`)
- No third-party dependencies

---

## Installation

```bash
go get github.com/cregis-cdk/openplatform-go
```

Module path: `github.com/cregis-cdk/openplatform-go`, package name: `openplatform`.

---

## Quick Start

All network methods take `ctx context.Context` as the first parameter; passing `nil` is treated as `context.Background()`. `Config.Timeout` is applied to every request.

### Complete Flow Example

Client initialization → get authorization URL → list treasury units → initiate payout → submit approval:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/cregis-cdk/openplatform-go"
)

func main() {
	client, err := openplatform.NewCregisCdkClient(openplatform.Config{
		BaseURL:   "https://custody-sit.cregis.ae/openplatform", // no trailing slash (one is normalized automatically if present)
		AppID:     "550e8400-e29b-41d4-a716-446655440000",      // must be a UUID
		AppSecret: "your-app-secret",
		Timeout:   30 * time.Second, // defaults to 30s
	})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// 1. Get the authorization URL (Basic signature), hand it to the frontend to open
	auth, err := client.GetAuthorizationURL(ctx, openplatform.GetAuthorizationURLRequest{
		State:    "random-state-string",
		Callback: "https://your-app.com/oauth/callback",
		Token:    "user-42-order-1",
	})
	if err != nil {
		handleErr(err)
		return
	}
	fmt.Println("open in browser:", auth.AuthorizeURL)

	// 2. After the user confirms on the authorization page, the frontend sends the authorization record ID (authorizationId) back to the backend
	//    All subsequent business APIs use this ID as authorizationId (Resource signature)
	authorizationID := "your-authorization-id"

	// 3. List treasury units (Resource signature)
	units, err := client.ListTreasuryUnits(ctx, authorizationID, &openplatform.ListTreasuryUnitsOptions{
		PageNum:  1,
		PageSize: 10,
	})
	if err != nil {
		handleErr(err)
		return
	}
	if len(units) == 0 {
		log.Fatal("no treasury unit")
	}
	unit := units[0]

	// 4. Initiate a payout: returns an approval task; task.TaskID is used to submit the approval later
	task, err := client.CreatePayout(ctx, authorizationID, openplatform.CreatePayoutRequest{
		UnitID:        unit.ID,
		FromAccountID: 10001,
		CoinID:        "USDT",
		Network:       "ETH",
		FromAddress:   "0x0000000000000000000000000000000000000000",
		PayTo: []openplatform.PayTo{
			{To: "0x0000000000000000000000000000000000000001", Amount: 1_000_000},
		},
		OrderID:      "ORDER-20261225-001",
		Operation:    openplatform.PayoutOperationPayout,
		MerchantType: openplatform.MerchantTypeNonFinancialCorporate,
	})
	if err != nil {
		handleErr(err)
		return
	}
	fmt.Printf("payout task: id=%s state=%s\n", task.TaskID, task.State)

	// 5. Submit approval (confirmed=true approves, false rejects)
	if err := client.SubmitTask(ctx, authorizationID, task.TaskID, openplatform.SubmitTaskRequest{
		Confirmed: true,
	}); err != nil {
		handleErr(err)
		return
	}
	fmt.Println("task submitted")
}

func handleErr(err error) {
	var sdkErr *openplatform.SDKError
	if errors.As(err, &sdkErr) {
		log.Printf("sdk error: code=%s apiCode=%d traceId=%s retryable=%v message=%s",
			sdkErr.ErrorCode, sdkErr.APICode, sdkErr.TraceID, sdkErr.Retryable, sdkErr.Message)
		return
	}
	log.Printf("error: %v", err)
}
```

---

## Configuration

```go
type Config struct {
	BaseURL                    string        // Gateway base URL (required)
	AppID                      string        // App ID, must be a UUID (required)
	AppSecret                  string        // App secret (required)
	Timeout                    time.Duration // Per-request timeout; 0 or negative uses the default 30s
	Debug                      bool          // Output request / callback debug logs via the standard log package
	CallbackTimestampTolerance time.Duration // Callback X-Timestamp tolerance; 0 defaults to 5 minutes; negative disables the replay protection window
	HTTPClient                 *http.Client  // Optionally inject a custom HTTP client (custom Transport / proxy)
}
```

`NewCregisCdkClient(cfg)` validates the configuration (same rules as the Node SDK):

| Condition | Error Code |
| --- | --- |
| `BaseURL` missing | `CONFIG_MISSING_BASE_URL` |
| `AppID` missing | `CONFIG_MISSING_APP_ID` |
| `AppID` is not a UUID | `CONFIG_INVALID_APP_ID` |
| `AppSecret` missing | `CONFIG_MISSING_APP_SECRET` |

- A trailing `/` on `BaseURL` is removed automatically.
- `Timeout` is applied to each request via `context.WithTimeout`; an injected `HTTPClient` is used directly and the SDK does not override its settings.
- `client.Config()` returns a redacted `PublicConfig` (`BaseURL` / `AppID` / `Timeout` / `Debug`, without `AppSecret`).
- `client.Callback()` returns the built-in `*CallbackService`.

---

## Authentication & Signing

The request body is always:

```json
{
  "basic": { "appId": "...", "timestamp": 1742947200, "nonce": "...", "signature": "...", "authorizationId": "..." },
  "business": { }
}
```

`basic` fields:

| Field | Description |
| --- | --- |
| `appId` | App ID (UUID) |
| `timestamp` | Unix timestamp in **seconds** (not milliseconds) |
| `nonce` | 32-character random alphanumeric string (`crypto/rand` unbiased sampling) |
| `signature` | 32-character lowercase hexadecimal MD5 |
| `authorizationId` | Present only for Resource signatures (authorization record ID) |

### Two Signature Types

```text
Basic:    MD5(appSecret + appId + timestamp + nonce + MD5(sortedBusinessJSON))
Resource: MD5(appSecret + appId + authorizationId + timestamp + nonce + MD5(sortedBusinessJSON))
```

- **Basic**: not tied to an authorization record; used for `GetAuthorizationURL` and `RegisterMerchant`.
- **Resource**: carries the authorization record ID in `basic.authorizationId`; used for the remaining business APIs; `RegisterMerchantWithAuthorization` falls back to Basic when `authorizationID` is empty.

### business Normalization

Rules of `SerializeWithSortedKeys` (consistent with the Node SDK):

1. Object keys are recursively sorted at all levels (UTF-16 code unit order, matching JS default sorting);
2. Array elements keep their original order; objects / nested arrays inside arrays are likewise recursively sorted;
3. Fields whose value is `null` in an object are dropped;
4. `null` elements in arrays and top-level `nil` / `null` are normalized to an empty object `{}`;
5. JSON is compact with no spaces; strings are encoded per `JSON.stringify` rules (`<>&` not escaped, non-ASCII characters kept);
6. Numbers are formatted per JS `JSON.stringify` rules (e.g. `1e-7`, `1e+21`).

The request body sent and the `business` used for signing are the same data. Request structs already use `omitempty` for optional fields; do not pass explicit `null` fields.

### Request Headers & Version

The SDK automatically attaches the following request headers:

| Header | Value |
| --- | --- |
| `User-Agent` | `github.com/cregis-cdk/openplatform-go/0.1.0 (go)` |
| `X-SDK-Name` | `github.com/cregis-cdk/openplatform-go` |
| `X-SDK-Version` | `0.1.0` |
| `X-SDK-Language` | `go` |
| `Content-Type` | `application/json` |
| `Accept` | `application/json` |

Corresponding exported constants: `SDKName`, `Version`, `SDKVersion`, `SDKLanguage`, `UserAgent`.

### Signing Helpers

Signing helper functions and constants exported by `openplatform`:

- Hash / nonce / time: `MD5`, `GenerateNonce`, `GenerateNonceWithLength`, `GetTimestamp`
- Validation: `IsValidUUID`, `IsTimestampValid`
- Serialization and signing: `SerializeWithSortedKeys`, `CalculateBasicSignature`, `CalculateResourceSignature`
- Building the `basic` block: `BuildBasicInfo`, `BuildBasicInfoWithAuthorization`
- Signature type constants: `SignatureTypeBasic`, `SignatureTypeResource`

---

## API Reference

### Conventions

- All APIs are `POST`, with paths starting with `/api/thirdparty/`; `BaseURL` is prepended automatically by the SDK.
- All network methods take `ctx context.Context` as the first parameter (`nil` is treated as `context.Background()`).
- The second parameter of Resource APIs is `authorizationID` (authorization record ID); path parameters are URL-escaped.
- Optional parameters may be `nil`: `*ListTreasuryUnitsOptions`, `*PaginationQuery`, `*TaskListQuery`, `*GetUnitAddressRequest`.
- `PaginationQuery.PageIndex` is `*int` (`0` is a valid page number; pass it explicitly with `openplatform.Ptr(0)`); `TaskListQuery`'s `PageNum` / `PageSize` are also `*int`, so use `openplatform.Ptr(1)`.
- Return values are the unwrapped `data` from the gateway response envelope; response struct fields match the API JSON and are defined in `types.go`.

### OAuth Authorization

> The authorization page language is carried by the returned `authorizeUrl`: the gateway writes a `language` parameter based on the request language (`Accept-Language`, `zh` / `en`), and the authorization page follows it automatically — no extra parameter is needed.

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `GetAuthorizationURL(ctx, GetAuthorizationURLRequest)` | `/api/thirdparty/oauth/authorizeUrl` | Basic | `GetAuthorizationURLResult` |

- `GetAuthorizationURLRequest`: `State` (anti-CSRF state value), `Callback` (callback notification URL after authorization completes), `Token` (business identity mapping, echoed back verbatim in the callback), `Permissions` (recommended to omit in the current implementation: the gateway writes it into the URL and the authorization page splits it by commas, so a non-empty array may cause authorization page initialization to fail).
- `RedirectURI` is deprecated and never sent (`json:"-"`); use `Callback` for the callback URL.
- Returns `AuthorizeURL` / `ExpiresIn` (seconds) for the frontend to open. `oauth/verify` is a Custody internal API and is not provided by the SDK.
- After authorization completes, the frontend obtains an `authorizationId`; subsequent business APIs pass it as `authorizationId`.

### Merchant / User / Board

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `RegisterMerchant(ctx, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Basic | `MerchantRegisterResult` |
| `RegisterMerchantWithAuthorization(ctx, authorizationID, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Resource (falls back to Basic when `authorizationID` is empty) | `MerchantRegisterResult` |
| `AddUser(ctx, authorizationID, AddUserRequest)` | `/api/thirdparty/user/add` | Resource | `ConsoleUser` |
| `InitBoard(ctx, authorizationID, InitBoardRequest)` | `/api/thirdparty/board/init` | Resource | `MerchantBoard` |
| `UpdateBoard(ctx, authorizationID, UpdateBoardRequest)` | `/api/thirdparty/board/update` | Resource | `WCCIPCmdAuditTask` |

> **`RegisterMerchantWithAuthorization` notes**: When `authorizationID` is non-empty, Resource signing is used and it is carried in `basic.authorizationId` (the gateway validates the authorization record and determines the ownership); when empty, it falls back to Basic signing, consistent with the Node SDK behavior.
> Typical scenario: to host a customer enterprise's vault in a DEDICATED enterprise TEE environment the enterprise has enabled, just pass the `authorizationId` corresponding to that enterprise.
>
> Because `UpdateBoard` goes through an approval flow, it returns the approval task `WCCIPCmdAuditTask`, not the updated Board.

### Treasury Unit

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `CreateTreasuryUnit(ctx, authorizationID, CreateTreasuryUnitRequest)` | `/api/thirdparty/treasury/create` | Resource | `CreateTreasuryUnitResponse` (`= TreasuryUnit`) |
| `CreateCustomUnit(ctx, authorizationID, CreateCustomUnitRequest)` | `/api/thirdparty/treasury/create-custom` | Resource | `TreasuryUnit` |
| `ListTreasuryUnits(ctx, authorizationID, *ListTreasuryUnitsOptions)` | `/api/thirdparty/treasury/list` | Resource | `[]TreasuryUnit` |
| `ListUnitAccount(ctx, authorizationID, unitID int64)` | `/api/thirdparty/treasury/list-unit-account/{unitId}` | Resource | `[]UnitAccount` |

- When `opts` for `ListTreasuryUnits` is `nil`, an empty `business` `{}` is sent; `PageNum` / `PageSize` / `SortFields` are omitted when 0 or empty.
- `unitId` for `ListUnitAccount` is in the path, and the signed `business` is an empty object `{}` (consistent with the Node SDK).

### Addresses

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `GetTreasuryUnitAddress(ctx, authorizationID, GetUnitAddressRequest)` | `/api/thirdparty/treasury/address` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `GetUnitAddressByAccount(ctx, authorizationID, cusAccountID int64, *GetUnitAddressRequest)` | `/api/thirdparty/treasury/address-by-account/{cusAccountId}` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `CreateUnitAddress(ctx, authorizationID, CreateUnitAddressRequest)` | `/api/thirdparty/treasury/create-unit-address/{unitId}/{accountType}/{network}/{coinId}/{number}` | Resource | `[]AccountAddressVO` |
| `CreateUnitAddressByAccount(ctx, authorizationID, cusAccountID int64, number int)` | `/api/thirdparty/treasury/create-unit-address-by-account/{cusAccountId}/{number}` | Resource | `[]AccountAddressVO` |

- When `req` for `GetUnitAddressByAccount` is `nil`, an empty `business` `{}` is sent.
- All parameters of `CreateUnitAddress` / `CreateUnitAddressByAccount` are in the path, and the signed `business` is `{}`.
- `GetUnitAddressRequest` additionally supports `balanceGt` (balance filter); `ProjectUnitAccountAddress` additionally includes a `balance` field (the on-chain balance returned by the `address-by-account` query).

### Coins / Fund Control / Whitelist

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `AddCoins(ctx, authorizationID, AddUnitCoinsRequest)` | `/api/thirdparty/treasury/add-coins` | Resource | `[]WCCIPCmdAuditTask` |
| `UpdateFundControl(ctx, authorizationID, FundControlUpdateRequest)` | `/api/thirdparty/treasury/fund-control-update` | Resource | `WCCIPCmdAuditTask` |
| `UpdateWhitelist(ctx, authorizationID, WhitelistUpdateRequest)` | `/api/thirdparty/treasury/whitelist-update` | Resource | `WCCIPCmdAuditTask` |

### Payout & Pooling

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `Pooling(ctx, authorizationID, PoolingRequest)` | `/api/thirdparty/treasury/pooling` | Resource | `ProjectUnitTransferOutOrder` |
| `CreatePayout(ctx, authorizationID, CreatePayoutRequest)` | `/api/thirdparty/treasury/payout` | Resource | `WCCIPCmdAuditTask` |

- The `WCCIPCmdAuditTask.taskId` returned by `CreatePayout` is used for `SubmitTask`.
- The source account for `Pooling` is restricted by custody (only platform-created acquiring accounts are allowed); otherwise it returns `120042 ONLY_ACQUIRING_ACCOUNT_ALLOWED`.

### Task Approval

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `SubmitTask(ctx, authorizationID, taskID, SubmitTaskRequest)` | `/api/thirdparty/treasury/submit-task/{taskId}` | Resource | `error` (no response data) |
| `ListTasks(ctx, authorizationID, *TaskListQuery)` | `/api/thirdparty/treasury/tasks` | Resource | `PaginatedResponse[WCCIPCmdAuditTask]` |
| `GetTaskDetail(ctx, authorizationID, TaskDetailQuery)` | `/api/thirdparty/task/detail` | Resource | `[]WCCIPCmdAuditTask` |

- `SubmitTaskRequest`: `Confirmed` (`true` approves, `false` rejects), `Signatures` (`map[string][]string`, signer → list of signatures, optional).
- `GetTaskDetail` returns a plain array with no `{records,total,...}` pagination envelope; both `BusinessID` and `TaskType` are required.

### Transaction Records

| Method | API | Signature | Returns |
| --- | --- | --- | --- |
| `ListTransferOutOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-out-orders` | Resource | `PaginatedResponse[ProjectUnitTransferOutOrder]` |
| `ListTransferInOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-in-orders` | Resource | `PaginatedResponse[ProjectUnitTransferInOrder]` |
| `ListActivities(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/activities` | Resource | `PaginatedResponse[ProjectUnitActivity]` |
| `ListFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/fund-records` | Resource | `PaginatedResponse[ProjectUnitFundRecord]` |
| `ListUnitFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/unit-fund-records` | Resource | `PaginatedResponse[ProjectUnitLedgerFundRecord]` |

### Common Enum Constants

`BusinessScopeDedicatedAccount` / `BusinessScopeOmnibusAccount` / `BusinessScopeOpenAPIProxy`,
`TopologyOrbit` / `TopologySingleGeneral` / `TopologyQuadSmartIsolation`,
`AccountTypeFreeze` / `AccountTypeDeposit` / `AccountTypePrimary` / `AccountTypeReceivable` / `AccountTypePayout` / `AccountTypePayin` / `AccountTypeGeneralGas` / `AccountTypeQuarantine` / `AccountTypeDirty`,
`PayoutOperationWithdraw` / `PayoutOperationAllocate` / `PayoutOperationPayout`,
`MerchantTypeNonFinancialCorporate` / `MerchantTypeRegulatedVASP` / `MerchantTypeInternalSystem`,
as well as the callback event constants `CallbackEventAuthorizationCreated` / `CallbackEventAuthorizationRevoked` / `CallbackEventAuthorizationExpired` / `CallbackEventTransactionCompleted` / `CallbackEventTransactionFailed`.

Enum fields are `string` in the structs, so string constants can be passed directly.

---

## Callback Verification

Platform callback headers (business data is in the request body, metadata is in the headers):

| Header | Description |
| --- | --- |
| `X-App-Id` | App ID; must match the configured `AppID` |
| `X-Timestamp` | Unix timestamp in **milliseconds** (string) |
| `X-Signature` | HMAC-SHA256 hexadecimal, optionally with a `sha256=` prefix |
| `X-Event` | Event type (optional; when absent, the signed string omits the event segment) |

Signature algorithm:

```text
With event:    signData = appId + "." + event + "." + timestamp + "." + md5(sortedJSON(data))
Without event: signData = appId + "." + timestamp + "." + md5(sortedJSON(data))
signature = lowerHex(HMAC-SHA256(appSecret, signData))
```

Where `sortedJSON(data)` recursively sorts object keys while preserving array element order (objects inside arrays are also sorted); unlike request signing, **callback canonicalization preserves `null`** (consistent with the Node SDK).

`OnCallback` validates the following in order before invoking the handler:

1. `X-App-Id`, `X-Timestamp`, and `X-Signature` are all present;
2. `X-App-Id` matches the configured `AppID`;
3. `X-Timestamp` (milliseconds) is within `CallbackTimestampTolerance` (default 5 minutes; negative disables);
4. HMAC-SHA256 signature verification passes (constant-time comparison).

The request body must be a JSON object; `handler` may be `nil` to verify the signature only. The body is read as raw bytes — do not pre-parse, trim, or rewrite it. Failed verification returns `SIGNATURE_INVALID`.

### HTTP Handler Example

```go
package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/cregis-cdk/openplatform-go"
)

func callbackHandler(client *openplatform.CregisCdkClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		err := client.OnCallbackHTTP(r, func(payload openplatform.CallbackPayload, event string) error {
			// payload is the parsed JSON object; event is an empty string when X-Event is missing
			switch event {
			case openplatform.CallbackEventTransactionCompleted:
				fmt.Println("completed:", payload["orderId"])
			case openplatform.CallbackEventAuthorizationCreated:
				fmt.Println("authorized:", payload["authorizationId"])
			}
			return nil
		})
		if err != nil {
			var sdkErr *openplatform.SDKError
			if errors.As(err, &sdkErr) && sdkErr.ErrorCode == openplatform.ErrCodeSignatureInvalid {
				http.Error(w, "invalid signature", http.StatusUnauthorized)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
```

### Constructing Requests Manually

```go
err := client.OnCallback(openplatform.CallbackRequest{
	Headers: r.Header,
	Body:    rawBody, // raw JSON request body sent by the platform
}, handler)
```

### Using CallbackService Directly

```go
svc := openplatform.NewCallbackService()

timestamp := "1766620800000" // X-Timestamp, Unix milliseconds as a string
sig := svc.BuildSignature(appSecret, appID, timestamp, openplatform.CallbackEventTransactionCompleted, data)
ok := svc.VerifySignature(openplatform.VerifySignatureParams{
	AppSecret: appSecret,
	AppID:     appID,
	Event:     openplatform.CallbackEventTransactionCompleted,
	Timestamp: timestamp,
	Signature: sig,
	Data:      data,
})
```

Passing `nil` as `data` to `BuildSignature` omits the data digest (consistent with a "no data" request); `client.Callback()` returns the very same service instance.

---

## Error Handling

All errors implement the `error` interface; configuration, network, and API errors are unified as `*openplatform.SDKError`.

```go
units, err := client.ListTreasuryUnits(ctx, authorizationID, nil)
if err != nil {
	var sdkErr *openplatform.SDKError
	if errors.As(err, &sdkErr) {
		fmt.Println(sdkErr.ErrorCode)   // Mapped SDK error code, e.g. CUSTODY_STATE_ERROR
		fmt.Println(sdkErr.APICode)     // Raw gateway / business code, e.g. 400030
		fmt.Println(sdkErr.TraceID)     // Gateway traceId
		fmt.Println(sdkErr.HTTPStatus)  // HTTP status code; 0 for network errors
		fmt.Println(sdkErr.APIConstant) // e.g. BOARD_NOT_EXIST
		fmt.Println(sdkErr.Category)    // VALIDATION / AUTH / STATE / CAPACITY / INFRA
		fmt.Println(sdkErr.Retryable)   // Whether retryable
	}
	if openplatform.IsCustodyError(err) {
		// Carries a known custody business code
	}
	if openplatform.IsRetryableError(err) {
		// Safe to retry
	}
	if sdkErr, ok := openplatform.AsSDKError(err); ok {
		fmt.Println(sdkErr.ToJSON())
	}
}
```

`SDKError` fields: `ErrorCode`, `Message`, `HTTPStatus`, `APICode`, `TraceID`, `APIConstant`, `APIMeaning`, `Category`, `Retryable`, `Details`, `Cause`;
methods: `Error()`, `Unwrap()`, `IsRetryable()`, `Constant()`, `IsCustodyError()`, `ToJSON()`.

### Error Code Mapping

- A response envelope `code` of `0` or `200` is treated as success, returning `data` (a zero value when there is no `data` field);
- Other `code` values are mapped to `SDKError` by `FromAPIResponse(code, message, httpStatus, traceId)`;
- When the HTTP status code is `< 200` or `>= 300`: if the response body contains a numeric `code`, handle it as an envelope error; otherwise map by HTTP status (`400 Bad request`, `401 Unauthorized`, `403 Forbidden`, `404 Not found`, `429 Rate limit exceeded`, `500 Internal server error`, `502 Bad gateway`, `503 Service unavailable`, `504 Gateway timeout`, any other as `HTTP <status>`); `>= 500` gives `API_SERVER_ERROR`, others give `API_ERROR`;
- Network timeout → `HTTP_TIMEOUT`; other transport errors → `HTTP_NETWORK_ERROR` (both have `HTTPStatus == 0`);
- Gateway / business code mapping (consistent with the Node SDK):
  - `40001` → `VALIDATION_MISSING_REQUIRED`, `40002` → `VALIDATION_INVALID_FORMAT`
  - `40101`–`40107` → `API_UNAUTHORIZED`, `40301` → `API_FORBIDDEN`, `40401` → `API_NOT_FOUND`
  - `40901` / `40902` → `API_CONFLICT`, `42901` → `API_RATE_LIMITED`
  - `500` / `50001` / `50301` → `API_SERVER_ERROR`
- Retry determination: for custody business codes, the `Retryable` value in the code table takes precedence; otherwise, HTTP status `>= 500` is retryable, or when there is no HTTP status, `HTTP_TIMEOUT` / `HTTP_NETWORK_ERROR` / `API_RATE_LIMITED` / `API_SERVER_ERROR` are retryable.

### Custody Business Codes

Custody business codes (`4xxxx`, `300004`, `120042`) are mapped as:

- `400103` → `CUSTODY_RESOURCE_NOT_EXISTS` (`THIRD_PARTY_RESOURCE_KEY_NOT_EXISTS`)
- `300004` / `400440` → `CUSTODY_INSUFFICIENT_FUNDS`
- `VALIDATION` category → `CUSTODY_VALIDATION_ERROR`, `STATE` category → `CUSTODY_STATE_ERROR`, all others → `CUSTODY_BUSINESS_ERROR`

`SDKError.APIConstant` / `APIMeaning` / `Category` / `Retryable` come from the custody error code table:

- `CustodyErrorInfos[code]` / `GetCustodyErrorInfo(code)`: look up `Constant`, `Meaning`, `MeaningZh`, `Category`, `Retryable`
- `CustodyErrorsByRoute`: business codes each gateway route may return
- Code value constants such as `CustodyBoardNotExist`, `CustodyAccountBalanceNotEnough`, etc.

### SDK Error Code Constants

`SDKErrorCode` constants (Go names are `ErrCode*`; see `AllSDKErrorCodes` for the full list, and `ErrorCodeMessages` for default messages):

`CONFIG_MISSING_BASE_URL`, `CONFIG_MISSING_APP_ID`, `CONFIG_MISSING_APP_SECRET`, `CONFIG_INVALID_APP_ID`, `TOKEN_NOT_FOUND`, `TOKEN_EXPIRED`, `TOKEN_REFRESH_FAILED`, `SIGNATURE_INVALID`, `SIGNATURE_TIMESTAMP_INVALID`, `SIGNATURE_NONCE_MISSING`, `HTTP_REQUEST_FAILED`, `HTTP_TIMEOUT`, `HTTP_NETWORK_ERROR`, `API_ERROR`, `API_UNAUTHORIZED`, `API_FORBIDDEN`, `API_NOT_FOUND`, `API_CONFLICT`, `API_RATE_LIMITED`, `API_SERVER_ERROR`, `VALIDATION_ERROR`, `VALIDATION_MISSING_REQUIRED`, `VALIDATION_INVALID_FORMAT`, `CUSTODY_VALIDATION_ERROR`, `CUSTODY_STATE_ERROR`, `CUSTODY_RESOURCE_NOT_EXISTS`, `CUSTODY_INSUFFICIENT_FUNDS`, `CUSTODY_BUSINESS_ERROR`.

---

## Environment Endpoints

| Environment | BaseURL |
| --- | --- |
| Local | `http://127.0.0.1:1000` |
| SIT Sandbox | `https://custody-sit.cregis.ae/openplatform` |
| Keyfort Sandbox | `https://custody.cregis.ae/openplatform` |
| Keyfort Production | `https://keyfort.cregis.com/openplatform` |

The SDK automatically prepends the `/api/thirdparty/...` path; a trailing `/` on `BaseURL` is removed automatically. Mixing `authorizationId` / `AppSecret` across environments yields `40102`, `40301`, or `400103`.

---

## Related Links

- Website: <https://cregis-cdk.github.io>
- GitHub Organization: <https://github.com/cregis-cdk>
- Go SDK repository: <https://github.com/cregis-cdk/openplatform-go>
- Go module documentation: <https://pkg.go.dev/github.com/cregis-cdk/openplatform-go>

---

## License

MIT License; see [LICENSE](./LICENSE) for details.
