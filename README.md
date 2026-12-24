# Cregis OpenPlatform Go SDK

Cregis Custody OpenPlatform 的官方 Go SDK。与 Node SDK、Java SDK 保持同一套协议实现：

- Basic / Resource 消息签名（MD5，`{ "basic": {...}, "business": {...} }` 请求结构）
- 统一响应信封 `{ code, message, data, traceId }` 解析与 HTTP/业务错误映射
- Custody 业务错误码表（`4xxxx` / `300004` / `120042`）与重试判断
- 回调消息 HMAC-SHA256 验签与分发
- 全部第三方业务接口（财务单元、地址、归集、出金、任务、商户、用户、Boards、资金流、白名单、流水查询等）

仅使用 Go 标准库，无任何第三方依赖。

## 安装

```bash
go get github.com/cregis-cdk/openplatform-go
```

模块路径：`github.com/cregis-cdk/openplatform-go`，包名：`openplatform`。

## 快速开始

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/cregis-cdk/openplatform-go"
)

func main() {
	client, err := openplatform.NewClient(openplatform.Config{
		BaseURL:   "https://api.cregis.com",
		AppID:     "550e8400-e29b-41d4-a716-446655440000",
		AppSecret: "your-app-secret",
		Timeout:   30 * time.Second, // 默认 30s
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Basic 签名接口：获取授权 URL
	auth, err := client.GetAuthorizationURL(ctx, openplatform.GetAuthorizationURLRequest{
		State:    "csrf-state",
		Callback: "https://example.com/cregis/oauth/callback",
		Token:    "user-42-order-1",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(auth.AuthorizeURL)

	// Resource 签名接口：查询财务单元列表
	units, err := client.ListTreasuryUnits(ctx, "authorization-id-from-oauth", &openplatform.ListTreasuryUnitsOptions{
		PageNum:  1,
		PageSize: 10,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", units)
}
```

所有网络方法均以 `ctx context.Context` 作为第一个参数（传入其他参数前）；传入 `nil` 时按
`context.Background()` 处理。每个请求都会应用 `Config.Timeout`。

## 配置

```go
type Config struct {
	BaseURL                    string        // 网关地址（必填）
	AppID                      string        // 应用 ID，必须是 UUID（必填）
	AppSecret                  string        // 应用密钥（必填）
	Timeout                    time.Duration // 单次请求超时，0 或负数使用默认 30s
	Debug                      bool          // 输出请求/回调调试日志（标准 log）
	CallbackTimestampTolerance time.Duration // 回调 X-Timestamp 容差；0 默认 5 分钟；负数关闭防重放窗口
	HTTPClient                 *http.Client  // 可注入自定义 HTTP 客户端（如自定义 Transport/代理）
}
```

`NewClient(cfg)` 会按与 Node SDK 相同的规则校验配置：
`BaseURL` 缺失 → `CONFIG_MISSING_BASE_URL`；`AppID` 缺失 → `CONFIG_MISSING_APP_ID`；
`AppID` 非 UUID → `CONFIG_INVALID_APP_ID`；`AppSecret` 缺失 → `CONFIG_MISSING_APP_SECRET`。

`client.Config()` 返回脱敏后的配置视图（不含 `AppSecret`）。
`Config` 中的 `HTTPClient` 注入后直接使用；请求仍会应用 `Timeout`（通过 context 超时）。

## 签名说明

请求体固定为：

```json
{
  "basic": { "appId": "...", "timestamp": 1742947200, "nonce": "...", "signature": "...", "authorizationId": "..." },
  "business": { }
}
```

`basic` 字段：

| 字段 | 说明 |
| --- | --- |
| `appId` | 应用 ID（UUID） |
| `timestamp` | Unix 时间戳，**秒**（不是毫秒） |
| `nonce` | 32 位随机字母数字（`crypto/rand`，无偏采样） |
| `signature` | Basic / Resource 签名，32 位小写十六进制 MD5 |
| `authorizationId` | 仅 Resource 签名存在（授权记录 ID） |

签名公式与 Node `signature.ts` / Java `Signer` 完全一致：

```text
Basic:    MD5(appSecret + appId + timestamp + nonce + MD5(sortedBusinessJSON))
Resource: MD5(appSecret + appId + authorizationId + timestamp + nonce + MD5(sortedBusinessJSON))
```

`business` 规范化（`SerializeWithSortedKeys`）规则：

1. 所有层级的对象 key 递归排序（按 UTF-16 code unit，与 JS 默认排序一致）；
2. 数组元素保持原顺序，但数组内的对象/嵌套数组同样递归排序；
3. 对象中值为 `null` 的字段被丢弃（Node `sortKeys` 行为）；
4. 数组中的 `null` 元素、顶层 `nil` / `null` 归一为空对象 `{}`；
5. JSON 紧凑无空格；字符串按 `JSON.stringify` 规则编码（不转义 `<>&`、非 ASCII 字符）；
6. 数字按 JS `JSON.stringify` 规则格式化（如 `1e-7`、`1e+21`）。

发送的请求体与参与签名的 `business` 是同一份数据；请求结构体已对可选字段使用 `omitempty`，
请勿在 `business` 中传入显式的 `null` 字段（与签名规范一致）。

SDK 识别请求头（与 Node `http.ts` 一致）：

| Header | 值 |
| --- | --- |
| `User-Agent` | `github.com/cregis-cdk/openplatform-go/0.1.0 (go)` |
| `X-SDK-Name` | `github.com/cregis-cdk/openplatform-go` |
| `X-SDK-Version` | `0.1.0` |
| `X-SDK-Language` | `go` |
| `Content-Type` | `application/json` |

导出的签名工具：`MD5`、`GenerateNonce`、`GenerateNonceWithLength`、`GetTimestamp`、
`IsValidUUID`、`SerializeWithSortedKeys`、`CalculateBasicSignature`、`CalculateResourceSignature`、
`BuildBasicInfo`、`BuildBasicInfoWithAuthorization`、`IsTimestampValid`。
`Version` 常量为 `0.1.0`。

## API 参考

所有方法内部均为 `POST`（与网关路由一致），路径参数会做 URL 转义。

### OAuth / 授权

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `GetAuthorizationURL(ctx, GetAuthorizationURLRequest)` | `/api/thirdparty/oauth/authorizeUrl` | Basic | `GetAuthorizationURLResult` |

### 财务单元 / 地址

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `CreateTreasuryUnit(ctx, authorizationID, CreateTreasuryUnitRequest)` | `/api/thirdparty/treasury/create` | Resource | `CreateTreasuryUnitResponse`（= `TreasuryUnit`） |
| `CreateCustomUnit(ctx, authorizationID, CreateCustomUnitRequest)` | `/api/thirdparty/treasury/create-custom` | Resource | `TreasuryUnit` |
| `ListTreasuryUnits(ctx, authorizationID, *ListTreasuryUnitsOptions)` | `/api/thirdparty/treasury/list` | Resource | `[]TreasuryUnit` |
| `GetTreasuryUnitAddress(ctx, authorizationID, GetUnitAddressRequest)` | `/api/thirdparty/treasury/address` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `GetUnitAddressByAccount(ctx, authorizationID, cusAccountID, *GetUnitAddressRequest)` | `/api/thirdparty/treasury/address-by-account/{cusAccountId}` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `ListUnitAccount(ctx, authorizationID, unitID)` | `/api/thirdparty/treasury/list-unit-account/{unitId}` | Resource | `[]UnitAccount` |
| `CreateUnitAddress(ctx, authorizationID, CreateUnitAddressRequest)` | `/api/thirdparty/treasury/create-unit-address/{unitId}/{accountType}/{network}/{coinId}/{number}` | Resource | `[]AccountAddressVO` |
| `CreateUnitAddressByAccount(ctx, authorizationID, cusAccountID, number)` | `/api/thirdparty/treasury/create-unit-address-by-account/{cusAccountId}/{number}` | Resource | `[]AccountAddressVO` |
| `Pooling(ctx, authorizationID, PoolingRequest)` | `/api/thirdparty/treasury/pooling` | Resource | `ProjectUnitTransferOutOrder` |

### 商户 / 用户 / Board / 规则

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `RegisterMerchant(ctx, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Basic | `MerchantRegisterResult` |
| `RegisterMerchantWithAuthorization(ctx, authorizationID, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Resource | `MerchantRegisterResult` |
| `AddUser(ctx, authorizationID, AddUserRequest)` | `/api/thirdparty/user/add` | Resource | `ConsoleUser` |
| `InitBoard(ctx, authorizationID, InitBoardRequest)` | `/api/thirdparty/board/init` | Resource | `MerchantBoard` |
| `UpdateBoard(ctx, authorizationID, UpdateBoardRequest)` | `/api/thirdparty/board/update` | Resource | `WCCIPCmdAuditTask` |
| `AddCoins(ctx, authorizationID, AddUnitCoinsRequest)` | `/api/thirdparty/treasury/add-coins` | Resource | `[]WCCIPCmdAuditTask` |
| `UpdateFundControl(ctx, authorizationID, FundControlUpdateRequest)` | `/api/thirdparty/treasury/fund-control-update` | Resource | `WCCIPCmdAuditTask` |
| `UpdateWhitelist(ctx, authorizationID, WhitelistUpdateRequest)` | `/api/thirdparty/treasury/whitelist-update` | Resource | `WCCIPCmdAuditTask` |

`RegisterMerchant` 使用 Basic 签名（`basic` 中没有 `authorizationId`）；
`RegisterMerchantWithAuthorization` 使用 Resource 签名（`authorizationID` 为空时回退到 Basic，
与 Node SDK 行为一致）。当把客户企业金库托管到该企业已开通的 DEDICATED 企业 TEE 环境时，
传入该企业的 `authorizationId` 即可。

### 出金 / 任务 / 查询

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `CreatePayout(ctx, authorizationID, CreatePayoutRequest)` | `/api/thirdparty/treasury/payout` | Resource | `WCCIPCmdAuditTask` |
| `ListTransferOutOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-out-orders` | Resource | `PaginatedResponse[ProjectUnitTransferOutOrder]` |
| `ListTransferInOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-in-orders` | Resource | `PaginatedResponse[ProjectUnitTransferInOrder]` |
| `SubmitTask(ctx, authorizationID, taskID, SubmitTaskRequest)` | `/api/thirdparty/treasury/submit-task/{taskId}` | Resource | `error`（无返回数据） |
| `ListTasks(ctx, authorizationID, *TaskListQuery)` | `/api/thirdparty/treasury/tasks` | Resource | `PaginatedResponse[WCCIPCmdAuditTask]` |
| `GetTaskDetail(ctx, authorizationID, TaskDetailQuery)` | `/api/thirdparty/task/detail` | Resource | `[]WCCIPCmdAuditTask`（无分页信封） |
| `ListActivities(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/activities` | Resource | `PaginatedResponse[ProjectUnitActivity]` |
| `ListFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/fund-records` | Resource | `PaginatedResponse[ProjectUnitFundRecord]` |
| `ListUnitFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/unit-fund-records` | Resource | `PaginatedResponse[ProjectUnitLedgerFundRecord]` |

说明：

- 可选参数（`*ListTreasuryUnitsOptions`、`*PaginationQuery`、`*TaskListQuery`、`*GetUnitAddressRequest`）可传 `nil`。
- `PaginationQuery.PageIndex` 为 `*int`（`0` 是有效页码，用 `openplatform.Ptr(0)` 显式传入）；
  `TaskListQuery.PageNum` / `PageSize` 同样为 `*int`，`openplatform.Ptr(1)` 可快速取值。
- `GetUnitAddressByAccount` 的 `req` 为 `nil` 时发送空 `business`（`{}`）。
- `ListUnitAccount` 的 `business` 为空对象 `{}`（与 Node SDK 一致，`unitId` 在路径中）。
- `CreateUnitAddress` 的 `unitId/accountType/network/coinId/number` 在路径中，签名 `business` 为 `{}`。
- `GetTaskDetail` 返回纯数组，没有 `{records,total,...}` 分页信封。
- 响应类型与字段对齐 Node `src/types.ts` / Java DTO；`GetUnitAddressRequest` 额外支持
  Java SDK 的 `balanceGt`（余额过滤），`ProjectUnitAccountAddress` 额外包含 `balance` 字段。
- `GetAuthorizationURL` 对应 Node 的 `getAuthorizationUrl`；`GetAuthorizationURLRequest.RedirectURI`
  已废弃且永不发送（回调地址使用 `Callback`）。

### 业务请求类型中常用的枚举常量

`BusinessScopeDedicatedAccount` / `BusinessScopeOmnibusAccount` / `BusinessScopeOpenAPIProxy`、
`TopologyOrbit` / `TopologySingleGeneral` / `TopologyQuadSmartIsolation`、
`AccountTypePrimary` / `AccountTypePayout` / `AccountTypePayin` 等、
`PayoutOperationPayout` / `PayoutOperationWithdraw` / `PayoutOperationAllocate`、
`MerchantTypeNonFinancialCorporate` / `MerchantTypeRegulatedVASP` / `MerchantTypeInternalSystem`，
以及回调事件常量 `CallbackEventAuthorizationCreated` 等。枚举字段在结构体中为 `string`，
可直接传字符串或使用上述常量。

## 回调验签

平台回调请求头（业务数据在请求体，元数据在头部）：

| Header | 说明 |
| --- | --- |
| `X-App-Id` | 应用 ID，必须与配置的 `AppID` 一致 |
| `X-Timestamp` | Unix **毫秒**时间戳（字符串） |
| `X-Signature` | HMAC-SHA256 十六进制，前缀 `sha256=`（可省略） |
| `X-Event` | 事件类型（可选；不存在时签名串不含事件段） |

签名算法：

```text
有事件：signData = appId + "." + event + "." + timestamp + "." + md5(sortedJSON(data))
无事件：signData = appId + "." + timestamp + "." + md5(sortedJSON(data))
signature = lowerHex(HMAC-SHA256(appSecret, signData))
```

其中 `sortedJSON(data)` 会递归排序对象 key；数组元素保序但数组内对象同样排序；
与请求签名不同，**回调规范化保留 `null`**（与 Node `sortObjectKeys` 一致）。

### 在 HTTP 处理函数中验签并分发

```go
http.HandleFunc("/cregis/callback", func(w http.ResponseWriter, r *http.Request) {
	err := client.OnCallbackHTTP(r, func(payload openplatform.CallbackPayload, event string) error {
		// 业务处理；event 在 X-Event 缺失时为空字符串
		fmt.Println(event, payload["orderId"])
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
})
```

也可以手动构造请求对象：

```go
err := client.OnCallback(openplatform.CallbackRequest{
	Headers: r.Header,
	Body:    rawBody, // 平台发送的原始 JSON 请求体
}, handler)
```

`OnCallback` 在调用处理函数前依次校验：

1. `X-App-Id`、`X-Timestamp`、`X-Signature` 均存在；
2. `X-App-Id` 与配置的 `AppID` 相同；
3. `X-Timestamp`（毫秒）在 `CallbackTimestampTolerance` 内（默认 5 分钟；负数关闭）；
4. HMAC-SHA256 签名校验通过（常数时间比较）。

`handler` 可传 `nil` 仅做验签。请求体必须以原始字节传入/读取，不要预先解析、裁剪或改写。

### 直接使用 CallbackService

```go
svc := openplatform.NewCallbackService()

sig := svc.BuildSignature(appSecret, appID, timestampMillis, event, data) // data 为 nil 时不带 data 摘要
ok := svc.VerifySignature(openplatform.VerifySignatureParams{
	AppSecret: appSecret,
	AppID:     appID,
	Event:     event,
	Timestamp: timestampMillis,
	Signature: sig,
	Data:      data,
})
```

## 错误处理

所有错误都实现 `error` 接口；API/网络/配置错误统一为 `*openplatform.SDKError`：

```go
units, err := client.ListTreasuryUnits(ctx, authID, nil)
if err != nil {
	var sdkErr *openplatform.SDKError
	if errors.As(err, &sdkErr) {
		fmt.Println(sdkErr.ErrorCode)   // 映射后的 SDK 错误码，如 CUSTODY_STATE_ERROR
		fmt.Println(sdkErr.APICode)     // 网关/业务原始码，如 400030
		fmt.Println(sdkErr.TraceID)     // 网关 traceId
		fmt.Println(sdkErr.HTTPStatus)  // HTTP 状态码；网络错误为 0
		fmt.Println(sdkErr.APIConstant) // 如 BOARD_NOT_EXIST
		fmt.Println(sdkErr.Category)    // VALIDATION / AUTH / STATE / CAPACITY / INFRA
		fmt.Println(sdkErr.Retryable)   // 是否可重试
	}
	if openplatform.IsCustodyError(err) {
		// 携带已知 custody 业务码
	}
	if openplatform.IsRetryableError(err) {
		// 可安全重试
	}
}
```

规则（与 Node `error.ts` 一致）：

- 响应信封 `code` 为 `0` 或 `200` 视为成功，返回 `data`；
- 其他 `code` 通过 `FromAPIResponse(code, message, httpStatus, traceId)` 映射为 `SDKError`；
- HTTP 状态码 `>= 300` 时：若响应体含数字 `code`，按信封错误处理；否则按 HTTP 状态映射
  （`400 Bad request`、`401 Unauthorized`、`403 Forbidden`、`404 Not found`、`429 Rate limit exceeded`、
  `500 Internal server error`、`502 Bad gateway`、`503 Service unavailable`、`504 Gateway timeout`，
  其余为 `HTTP <status>`）；`>=500` 为 `API_SERVER_ERROR`，其余为 `API_ERROR`；
- 网络超时 → `HTTP_TIMEOUT`；其他传输错误 → `HTTP_NETWORK_ERROR`（`HTTPStatus == 0`）；
- custody 业务码（`4xxxx`、`300004`、`120042`）映射为：
  `400103` → `CUSTODY_RESOURCE_NOT_EXISTS`，`300004` / `400440` → `CUSTODY_INSUFFICIENT_FUNDS`，
  `VALIDATION` 类 → `CUSTODY_VALIDATION_ERROR`，`STATE` 类 → `CUSTODY_STATE_ERROR`，其余 → `CUSTODY_BUSINESS_ERROR`；
  `SDKError.APIConstant` / `APIMeaning` / `Category` / `Retryable` 来自 custody 错误码表；
- 重试判断：custody 业务码优先使用码表中的 `Retryable`；否则 HTTP 状态 `>=500` 可重试，
  或在无 HTTP 状态时 `HTTP_TIMEOUT` / `HTTP_NETWORK_ERROR` / `API_RATE_LIMITED` / `API_SERVER_ERROR` 可重试。

SDK 错误码常量（`SDKErrorCode`）：`CONFIG_MISSING_BASE_URL`、`CONFIG_MISSING_APP_ID`、
`CONFIG_MISSING_APP_SECRET`、`CONFIG_INVALID_APP_ID`、`TOKEN_NOT_FOUND`、`TOKEN_EXPIRED`、
`TOKEN_REFRESH_FAILED`、`SIGNATURE_INVALID`、`SIGNATURE_TIMESTAMP_INVALID`、`SIGNATURE_NONCE_MISSING`、
`HTTP_REQUEST_FAILED`、`HTTP_TIMEOUT`、`HTTP_NETWORK_ERROR`、`API_ERROR`、`API_UNAUTHORIZED`、
`API_FORBIDDEN`、`API_NOT_FOUND`、`API_CONFLICT`、`API_RATE_LIMITED`、`API_SERVER_ERROR`、
`VALIDATION_ERROR`、`VALIDATION_MISSING_REQUIRED`、`VALIDATION_INVALID_FORMAT`、
`CUSTODY_VALIDATION_ERROR`、`CUSTODY_STATE_ERROR`、`CUSTODY_RESOURCE_NOT_EXISTS`、
`CUSTODY_INSUFFICIENT_FUNDS`、`CUSTODY_BUSINESS_ERROR`。

Go 常量为 `ErrCode*`（如 `ErrCodeCustodyStateError`），完整列表见 `AllSDKErrorCodes`，
默认文案见 `ErrorCodeMessages`。

Custody 错误码表可由 `CustodyErrorInfos[code]`、`GetCustodyErrorInfo(code)` 查询，
`CustodyErrorInfos` 条目提供 `Constant`、`Meaning`、`MeaningZh`、`Category`、`Retryable`；
`CustodyErrorsByRoute` 给出各网关路由可能返回的业务码。码值常量如 `CustodyBoardNotExist`、
`CustodyAccountBalanceNotEnough` 等。

`SDKError` 字段：`ErrorCode`、`Message`、`HTTPStatus`、`APICode`、`TraceID`、`APIConstant`、
`APIMeaning`、`Category`、`Retryable`、`Details`、`Cause`；方法：`Error()`、`Unwrap()`、
`IsRetryable()`、`Constant()`、`IsCustodyError()`、`ToJSON()`。

## 本地测试

测试完全离线（httptest 模拟网关，无外部网络依赖）：

```bash
go test ./...
go vet ./...
```

CI（`.github/workflows/ci.yml`）会在 push / PR 时运行 `go vet ./...` 与 `go test ./...`。
