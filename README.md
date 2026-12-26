<p align="center"><a href="./README.en.md">English</a> | 简体中文</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/cregis-cdk/.github/main/assets/logo-horizontal-white.svg">
    <img src="https://raw.githubusercontent.com/cregis-cdk/.github/main/assets/logo-horizontal.svg" width="320" alt="Cregis CDK">
  </picture>
</p>

<p align="center">
  <a href="https://cregis-cdk.github.io">官网</a> ·
  <a href="https://github.com/cregis-cdk">GitHub 组织</a> ·
  <a href="https://github.com/cregis-cdk/openplatform-go">Go SDK</a>
</p>

<p align="center">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/go-1.21%2B-00ADD8.svg" alt="Go 1.21+"></a>
  <a href="https://pkg.go.dev/github.com/cregis-cdk/openplatform-go"><img src="https://img.shields.io/badge/module-github.com%2Fcregis--cdk%2Fopenplatform--go-blue.svg" alt="module github.com/cregis-cdk/openplatform-go"></a>
</p>

# Cregis OpenPlatform Go SDK

## 简介

Cregis Custody OpenPlatform 的官方 Go SDK，包名 `openplatform`，当前版本 `0.1.0`。与 Node SDK、Java SDK 保持同一套协议实现，仅依赖 Go 标准库。

- **自动签名**：Basic（OAuth / 商户注册）与 Resource（业务接口，携带 `authorizationId`）两类 MD5 签名；请求体固定为 `{ "basic": {...}, "business": {...} }`
- **规范化一致**：嵌套对象 / 数组内的 key 递归排序、`null` 处理与数字格式均与 Node SDK 完全一致
- **统一错误模型**：`*openplatform.SDKError`，保留网关业务码 `apiCode` 与 `traceId`，内置 Custody 业务错误码表（`4xxxx` / `300004` / `120042`）与重试判断
- **回调验签**：HMAC-SHA256 验签、时间戳防重放、`X-App-Id` 校验，可直接接入 `net/http`
- **完整接口**：覆盖 OAuth 授权、商户 / 用户 / Board、财务单元、地址、币种 / 资金控制 / 白名单、出金 / 归集、审批任务、交易记录查询等全部业务接口
- **零第三方依赖**：仅使用 Go 标准库

## 接入模式与金库环境

开放平台支持三种接入模式。**金库运行环境（TEE）随创建方式与授权主体确定**：

| 接入模式 | 身份关系 | 授权与调用 | 金库环境由谁决定 |
| --- | --- | --- | --- |
| 1. 目标企业授权开发者代操作 | 开发者无 Custody 企业身份，目标企业有 | 目标企业完成授权页授权，开发者用 `authorizationId` 代目标企业创建财务单元、发起出金等 | 目标企业（其在 Custody 的企业环境） |
| 2. 开发者自有企业，创建财务单元供目标客户使用 | 开发者有 Custody 企业身份，目标客户无需有 | 开发者企业授权自己的应用，再创建财务单元直接给目标客户使用 | 开发者企业（DEDICATED 企业使用独立 TEE） |
| 3. 开发者自有企业，代目标客户创建企业 | 开发者有 Custody 企业身份，客户企业由平台代建 | 宿主企业（开发者自己的企业）先完成授权，再调用 `registerMerchant` 代建客户企业、金库与项目 | 宿主企业授权决定共享范围（见下） |

**金库运行环境（TEE）说明**

- 通过 **Custody 平台直接创建**的企业是 **DEDICATED 企业**，拥有独立 TEE 环境。
- 通过**三方平台接口**（`merchant/register`）创建的企业都是 **SHARED 共享 TEE 类型**，分两种共享模式：
  - **公共安全域**：没有独立的 DEDICATED 企业提供 TEE 环境时，企业共享平台公共 TEE 安全环境。
  - **私有安全域**：业务服务商（开发者）在 Custody 注册了 DEDICATED 企业时，其为商户代建的企业共享该独立 TEE（私有安全域）。
- 模式 3 代建企业的环境归属由宿主企业授权自动确定，无需自行传入环境参数。
- 本 SDK 对应方法：授权 `GetAuthorizationURL(...)`；模式 3 代建企业 `RegisterMerchantWithAuthorization(ctx, authorizationID, request)`。

---

## 目录

- [接入模式与金库环境](#接入模式与金库环境)
- [环境要求](#环境要求)
- [安装](#安装)
- [快速开始](#快速开始)
  - [完整流程示例](#完整流程示例)
- [配置](#配置)
- [认证与签名](#认证与签名)
  - [两类签名](#两类签名)
  - [business 规范化](#business-规范化)
  - [请求头与版本](#请求头与版本)
  - [签名工具](#签名工具)
- [API Reference](#api-reference)
  - [约定](#约定)
  - [OAuth 授权](#oauth-授权)
  - [商户 / 用户 / Board](#商户--用户--board)
  - [财务单元 Treasury Unit](#财务单元-treasury-unit)
  - [地址](#地址)
  - [币种 / 资金控制 / 白名单](#币种--资金控制--白名单)
  - [出金与归集](#出金与归集)
  - [任务审批](#任务审批)
  - [交易记录](#交易记录)
- [回调验签](#回调验签)
  - [HTTP 处理函数示例](#http-处理函数示例)
  - [手动构造请求](#手动构造请求)
  - [直接使用 CallbackService](#直接使用-callbackservice)
- [错误处理](#错误处理)
  - [错误码映射](#错误码映射)
  - [Custody 业务码](#custody-业务码)
  - [SDK 错误码常量](#sdk-错误码常量)
- [环境地址](#环境地址)
- [相关链接](#相关链接)
- [License](#license)

---

## 环境要求

- Go 1.21+（`go.mod` 中声明 `go 1.21`）
- 无第三方依赖

---

## 安装

```bash
go get github.com/cregis-cdk/openplatform-go
```

模块路径：`github.com/cregis-cdk/openplatform-go`，包名：`openplatform`。

---

## 快速开始

所有网络方法都以 `ctx context.Context` 作为第一个参数；传入 `nil` 时按 `context.Background()` 处理。每次请求都会应用 `Config.Timeout`。

### 完整流程示例

客户端初始化 → 获取授权 URL → 查询财务单元 → 发起出金 → 提交审批：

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
		BaseURL:   "https://custody-sit.cregis.ae/openplatform", // 不要带尾斜杠（带了会自动归一化）
		AppID:     "550e8400-e29b-41d4-a716-446655440000",      // 必须是 UUID
		AppSecret: "your-app-secret",
		Timeout:   30 * time.Second, // 默认 30s
	})
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// 1. 获取授权 URL（Basic 签名），交给前端打开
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

	// 2. 用户在授权页确认后，前端把授权记录 ID（authorizationId）回传后端
	//    后续业务接口统一使用该 ID 作为 authorizationId（Resource 签名）
	authorizationID := "your-authorization-id"

	// 3. 查询财务单元（Resource 签名）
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

	// 4. 发起出金：返回审批任务，task.TaskID 用于后续提交审批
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

	// 5. 提交审批（confirmed=true 同意，false 拒绝）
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

## 配置

```go
type Config struct {
	BaseURL                    string        // 网关地址（必填）
	AppID                      string        // 应用 ID，必须是 UUID（必填）
	AppSecret                  string        // 应用密钥（必填）
	Timeout                    time.Duration // 单次请求超时；0 或负数使用默认 30s
	Debug                      bool          // 通过标准 log 输出请求 / 回调调试日志
	CallbackTimestampTolerance time.Duration // 回调 X-Timestamp 容差；0 默认 5 分钟；负数关闭防重放窗口
	HTTPClient                 *http.Client  // 可注入自定义 HTTP 客户端（自定义 Transport / 代理）
}
```

`NewCregisCdkClient(cfg)` 校验配置（规则与 Node SDK 一致）：

| 条件 | 错误码 |
| --- | --- |
| `BaseURL` 缺失 | `CONFIG_MISSING_BASE_URL` |
| `AppID` 缺失 | `CONFIG_MISSING_APP_ID` |
| `AppID` 非 UUID | `CONFIG_INVALID_APP_ID` |
| `AppSecret` 缺失 | `CONFIG_MISSING_APP_SECRET` |

- `BaseURL` 末尾的 `/` 会自动去除。
- `Timeout` 通过 `context.WithTimeout` 作用于每次请求；注入的 `HTTPClient` 会直接使用，SDK 不会覆盖其设置。
- `client.Config()` 返回脱敏后的 `PublicConfig`（`BaseURL` / `AppID` / `Timeout` / `Debug`，不含 `AppSecret`）。
- `client.Callback()` 返回内置的 `*CallbackService`。

---

## 认证与签名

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
| `nonce` | 32 位随机字母数字（`crypto/rand` 无偏采样） |
| `signature` | 32 位小写十六进制 MD5 |
| `authorizationId` | 仅 Resource 签名存在（授权记录 ID） |

### 两类签名

```text
Basic:    MD5(appSecret + appId + timestamp + nonce + MD5(sortedBusinessJSON))
Resource: MD5(appSecret + appId + authorizationId + timestamp + nonce + MD5(sortedBusinessJSON))
```

- **Basic**：不关联授权记录，用于 `GetAuthorizationURL`、`RegisterMerchant`。
- **Resource**：在 `basic.authorizationId` 中携带授权记录 ID，用于其余业务接口；`RegisterMerchantWithAuthorization` 在 `authorizationID` 为空时回退 Basic。

### business 规范化

`SerializeWithSortedKeys` 的规则（与 Node SDK 一致）：

1. 所有层级的对象 key 递归排序（UTF-16 code unit 顺序，与 JS 默认排序一致）；
2. 数组元素保持原顺序，数组内的对象 / 嵌套数组同样递归排序；
3. 对象中值为 `null` 的字段被丢弃；
4. 数组中的 `null` 元素、顶层 `nil` / `null` 归一化为空对象 `{}`；
5. JSON 紧凑无空格；字符串按 `JSON.stringify` 规则编码（不转义 `<>&`、非 ASCII 字符）；
6. 数字按 JS `JSON.stringify` 规则格式化（如 `1e-7`、`1e+21`）。

发送的请求体与参与签名的 `business` 是同一份数据。请求结构体已对可选字段使用 `omitempty`，请勿传入显式 `null` 字段。

### 请求头与版本

SDK 自动附带以下请求头：

| Header | 值 |
| --- | --- |
| `User-Agent` | `github.com/cregis-cdk/openplatform-go/0.1.0 (go)` |
| `X-SDK-Name` | `github.com/cregis-cdk/openplatform-go` |
| `X-SDK-Version` | `0.1.0` |
| `X-SDK-Language` | `go` |
| `Content-Type` | `application/json` |
| `Accept` | `application/json` |

对应导出常量：`SDKName`、`Version`、`SDKVersion`、`SDKLanguage`、`UserAgent`。

### 签名工具

`openplatform` 导出的签名辅助函数与常量：

- 计算摘要 / 随机数 / 时间：`MD5`、`GenerateNonce`、`GenerateNonceWithLength`、`GetTimestamp`
- 校验：`IsValidUUID`、`IsTimestampValid`
- 序列化与签名：`SerializeWithSortedKeys`、`CalculateBasicSignature`、`CalculateResourceSignature`
- 构建 `basic` 块：`BuildBasicInfo`、`BuildBasicInfoWithAuthorization`
- 签名类型常量：`SignatureTypeBasic`、`SignatureTypeResource`

---

## API Reference

### 约定

- 所有接口均为 `POST`，路径以 `/api/thirdparty/` 开头；`BaseURL` 由 SDK 自动拼接。
- 所有网络方法第一个参数为 `ctx context.Context`（`nil` 按 `context.Background()` 处理）。
- Resource 接口第二个参数为 `authorizationID`（授权记录 ID）；路径参数会做 URL 转义。
- 可选参数可传 `nil`：`*ListTreasuryUnitsOptions`、`*PaginationQuery`、`*TaskListQuery`、`*GetUnitAddressRequest`。
- `PaginationQuery.PageIndex` 为 `*int`（`0` 是有效页码，用 `openplatform.Ptr(0)` 显式传入）；`TaskListQuery` 的 `PageNum` / `PageSize` 同为 `*int`，可用 `openplatform.Ptr(1)`。
- 返回值为网关响应信封中解包后的 `data`；响应结构体字段与接口 JSON 一致，定义见 `types.go`。

### OAuth 授权

> 授权页语言由返回的 `authorizeUrl` 携带：网关按 `oauth/authorizeUrl` 请求头中的语言（`Accept-Language`，支持 `zh` / `en`）在授权地址上写入 `language` 参数，授权页自动按该语言展示与调用接口，无需额外传参。

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `GetAuthorizationURL(ctx, GetAuthorizationURLRequest)` | `/api/thirdparty/oauth/authorizeUrl` | Basic | `GetAuthorizationURLResult` |

- `GetAuthorizationURLRequest`：`State`（防 CSRF 状态值）、`Callback`（授权完成后的回调通知地址）、`Token`（业务身份映射，回调时原样带回）、`Permissions`（当前实现下建议省略：网关写入 URL、授权页按逗号拆分，非空数组可能导致授权页初始化失败）。
- `RedirectURI` 已废弃且永不发送（`json:"-"`），回调地址请使用 `Callback`。
- 返回 `AuthorizeURL` / `ExpiresIn`（秒）交给前端打开。`oauth/verify` 属于 Custody 内部接口，SDK 不提供。
- 授权完成后前端拿到 `authorizationId`，后续业务接口将其作为 `authorizationId` 传入。

### 商户 / 用户 / Board

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `RegisterMerchant(ctx, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Basic | `MerchantRegisterResult` |
| `RegisterMerchantWithAuthorization(ctx, authorizationID, MerchantRegisterRequest)` | `/api/thirdparty/merchant/register` | Resource（`authorizationID` 为空时回退 Basic） | `MerchantRegisterResult` |
| `AddUser(ctx, authorizationID, AddUserRequest)` | `/api/thirdparty/user/add` | Resource | `ConsoleUser` |
| `InitBoard(ctx, authorizationID, InitBoardRequest)` | `/api/thirdparty/board/init` | Resource | `MerchantBoard` |
| `UpdateBoard(ctx, authorizationID, UpdateBoardRequest)` | `/api/thirdparty/board/update` | Resource | `WCCIPCmdAuditTask` |

> **`RegisterMerchantWithAuthorization` 说明**：`authorizationID` 非空时使用 Resource 签名，并在 `basic.authorizationId` 中携带（网关校验授权记录并确定归属）；为空时回退 Basic 签名，与 Node SDK 行为一致。
> 典型场景：把客户企业金库托管到该企业已开通的 DEDICATED 企业 TEE 环境时，只需传入该企业对应的 `authorizationId`。
>
> `UpdateBoard` 因走审批流，返回的是审批任务 `WCCIPCmdAuditTask`，不是更新后的 Board。

### 财务单元 Treasury Unit

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `CreateTreasuryUnit(ctx, authorizationID, CreateTreasuryUnitRequest)` | `/api/thirdparty/treasury/create` | Resource | `CreateTreasuryUnitResponse`（`= TreasuryUnit`） |
| `CreateCustomUnit(ctx, authorizationID, CreateCustomUnitRequest)` | `/api/thirdparty/treasury/create-custom` | Resource | `TreasuryUnit` |
| `ListTreasuryUnits(ctx, authorizationID, *ListTreasuryUnitsOptions)` | `/api/thirdparty/treasury/list` | Resource | `[]TreasuryUnit` |
| `ListUnitAccount(ctx, authorizationID, unitID int64)` | `/api/thirdparty/treasury/list-unit-account/{unitId}` | Resource | `[]UnitAccount` |

- `ListTreasuryUnits` 的 `opts` 为 `nil` 时发送空 `business` `{}`；`PageNum` / `PageSize` / `SortFields` 为 0 或空时不发送。
- `ListUnitAccount` 的 `unitId` 在路径中，签名 `business` 为空对象 `{}`（与 Node SDK 一致）。

### 地址

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `GetTreasuryUnitAddress(ctx, authorizationID, GetUnitAddressRequest)` | `/api/thirdparty/treasury/address` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `GetUnitAddressByAccount(ctx, authorizationID, cusAccountID int64, *GetUnitAddressRequest)` | `/api/thirdparty/treasury/address-by-account/{cusAccountId}` | Resource | `PaginatedResponse[ProjectUnitAccountAddress]` |
| `CreateUnitAddress(ctx, authorizationID, CreateUnitAddressRequest)` | `/api/thirdparty/treasury/create-unit-address/{unitId}/{accountType}/{network}/{coinId}/{number}` | Resource | `[]AccountAddressVO` |
| `CreateUnitAddressByAccount(ctx, authorizationID, cusAccountID int64, number int)` | `/api/thirdparty/treasury/create-unit-address-by-account/{cusAccountId}/{number}` | Resource | `[]AccountAddressVO` |

- `GetUnitAddressByAccount` 的 `req` 为 `nil` 时发送空 `business` `{}`。
- `CreateUnitAddress` / `CreateUnitAddressByAccount` 的参数均在路径中，签名 `business` 为 `{}`。
- `GetUnitAddressRequest` 额外支持 `balanceGt`（余额过滤）；`ProjectUnitAccountAddress` 额外包含 `balance` 字段（`address-by-account` 查询返回的链上余额）。

### 币种 / 资金控制 / 白名单

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `AddCoins(ctx, authorizationID, AddUnitCoinsRequest)` | `/api/thirdparty/treasury/add-coins` | Resource | `[]WCCIPCmdAuditTask` |
| `UpdateFundControl(ctx, authorizationID, FundControlUpdateRequest)` | `/api/thirdparty/treasury/fund-control-update` | Resource | `WCCIPCmdAuditTask` |
| `UpdateWhitelist(ctx, authorizationID, WhitelistUpdateRequest)` | `/api/thirdparty/treasury/whitelist-update` | Resource | `WCCIPCmdAuditTask` |

### 出金与归集

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `Pooling(ctx, authorizationID, PoolingRequest)` | `/api/thirdparty/treasury/pooling` | Resource | `ProjectUnitTransferOutOrder` |
| `CreatePayout(ctx, authorizationID, CreatePayoutRequest)` | `/api/thirdparty/treasury/payout` | Resource | `WCCIPCmdAuditTask` |

- `CreatePayout` 返回的 `WCCIPCmdAuditTask.taskId` 用于 `SubmitTask`。
- `Pooling` 的归集来源账户受 custody 限制（仅允许 platform 创建的 acquiring 账户），否则返回 `120042 ONLY_ACQUIRING_ACCOUNT_ALLOWED`。

### 任务审批

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `SubmitTask(ctx, authorizationID, taskID, SubmitTaskRequest)` | `/api/thirdparty/treasury/submit-task/{taskId}` | Resource | `error`（无返回数据） |
| `ListTasks(ctx, authorizationID, *TaskListQuery)` | `/api/thirdparty/treasury/tasks` | Resource | `PaginatedResponse[WCCIPCmdAuditTask]` |
| `GetTaskDetail(ctx, authorizationID, TaskDetailQuery)` | `/api/thirdparty/task/detail` | Resource | `[]WCCIPCmdAuditTask` |

- `SubmitTaskRequest`：`Confirmed`（`true` 同意，`false` 拒绝）、`Signatures`（`map[string][]string`，签名人 → 签名列表，可选）。
- `GetTaskDetail` 返回纯数组，没有 `{records,total,...}` 分页信封；`BusinessID` 与 `TaskType` 均需传入。

### 交易记录

| 方法 | 接口 | 签名 | 返回 |
| --- | --- | --- | --- |
| `ListTransferOutOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-out-orders` | Resource | `PaginatedResponse[ProjectUnitTransferOutOrder]` |
| `ListTransferInOrders(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/transfer-in-orders` | Resource | `PaginatedResponse[ProjectUnitTransferInOrder]` |
| `ListActivities(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/activities` | Resource | `PaginatedResponse[ProjectUnitActivity]` |
| `ListFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/fund-records` | Resource | `PaginatedResponse[ProjectUnitFundRecord]` |
| `ListUnitFundRecords(ctx, authorizationID, *PaginationQuery)` | `/api/thirdparty/treasury/unit-fund-records` | Resource | `PaginatedResponse[ProjectUnitLedgerFundRecord]` |

### 常用枚举常量

`BusinessScopeDedicatedAccount` / `BusinessScopeOmnibusAccount` / `BusinessScopeOpenAPIProxy`、
`TopologyOrbit` / `TopologySingleGeneral` / `TopologyQuadSmartIsolation`、
`AccountTypeFreeze` / `AccountTypeDeposit` / `AccountTypePrimary` / `AccountTypeReceivable` / `AccountTypePayout` / `AccountTypePayin` / `AccountTypeGeneralGas` / `AccountTypeQuarantine` / `AccountTypeDirty`、
`PayoutOperationWithdraw` / `PayoutOperationAllocate` / `PayoutOperationPayout`、
`MerchantTypeNonFinancialCorporate` / `MerchantTypeRegulatedVASP` / `MerchantTypeInternalSystem`，
以及回调事件常量 `CallbackEventAuthorizationCreated` / `CallbackEventAuthorizationRevoked` / `CallbackEventAuthorizationExpired` / `CallbackEventTransactionCompleted` / `CallbackEventTransactionFailed`。

枚举字段在结构体中为 `string`，可直接传字符串常量。

---

## 回调验签

平台回调头（业务数据在请求体，元数据在头部）：

| Header | 说明 |
| --- | --- |
| `X-App-Id` | 应用 ID，必须与配置的 `AppID` 一致 |
| `X-Timestamp` | Unix **毫秒**时间戳（字符串） |
| `X-Signature` | HMAC-SHA256 十六进制，可带 `sha256=` 前缀 |
| `X-Event` | 事件类型（可选；不存在时签名串不含事件段） |

签名算法：

```text
有事件：signData = appId + "." + event + "." + timestamp + "." + md5(sortedJSON(data))
无事件：signData = appId + "." + timestamp + "." + md5(sortedJSON(data))
signature = lowerHex(HMAC-SHA256(appSecret, signData))
```

其中 `sortedJSON(data)` 递归排序对象 key、数组元素保序（数组内对象同样排序）；与请求签名不同，**回调规范化保留 `null`**（与 Node SDK 一致）。

`OnCallback` 在调用处理函数前依次校验：

1. `X-App-Id`、`X-Timestamp`、`X-Signature` 均存在；
2. `X-App-Id` 与配置的 `AppID` 一致；
3. `X-Timestamp`（毫秒）在 `CallbackTimestampTolerance` 内（默认 5 分钟；负数关闭）；
4. HMAC-SHA256 签名校验通过（常数时间比较）。

请求体必须是 JSON 对象；`handler` 可传 `nil` 仅做验签。请求体以原始字节读取，不要预先解析、裁剪或改写。校验失败返回 `SIGNATURE_INVALID`。

### HTTP 处理函数示例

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
			// payload 是解析后的 JSON 对象；event 在 X-Event 缺失时为空字符串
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

### 手动构造请求

```go
err := client.OnCallback(openplatform.CallbackRequest{
	Headers: r.Header,
	Body:    rawBody, // 平台发送的原始 JSON 请求体
}, handler)
```

### 直接使用 CallbackService

```go
svc := openplatform.NewCallbackService()

timestamp := "1766620800000" // X-Timestamp，Unix 毫秒字符串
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

`BuildSignature` 的 `data` 传 `nil` 时不带 data 摘要（与“无数据”请求一致）；`client.Callback()` 返回的就是同一个服务实例。

---

## 错误处理

所有错误都实现 `error` 接口；配置、网络、API 错误统一为 `*openplatform.SDKError`。

```go
units, err := client.ListTreasuryUnits(ctx, authorizationID, nil)
if err != nil {
	var sdkErr *openplatform.SDKError
	if errors.As(err, &sdkErr) {
		fmt.Println(sdkErr.ErrorCode)   // 映射后的 SDK 错误码，如 CUSTODY_STATE_ERROR
		fmt.Println(sdkErr.APICode)     // 网关 / 业务原始码，如 400030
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
	if sdkErr, ok := openplatform.AsSDKError(err); ok {
		fmt.Println(sdkErr.ToJSON())
	}
}
```

`SDKError` 字段：`ErrorCode`、`Message`、`HTTPStatus`、`APICode`、`TraceID`、`APIConstant`、`APIMeaning`、`Category`、`Retryable`、`Details`、`Cause`；
方法：`Error()`、`Unwrap()`、`IsRetryable()`、`Constant()`、`IsCustodyError()`、`ToJSON()`。

### 错误码映射

- 响应信封 `code` 为 `0` 或 `200` 视为成功，返回 `data`（无 `data` 字段时返回零值）；
- 其余 `code` 由 `FromAPIResponse(code, message, httpStatus, traceId)` 映射为 `SDKError`；
- HTTP 状态码 `< 200` 或 `>= 300` 时：若响应体含数字 `code`，按信封错误处理；否则按 HTTP 状态映射（`400 Bad request`、`401 Unauthorized`、`403 Forbidden`、`404 Not found`、`429 Rate limit exceeded`、`500 Internal server error`、`502 Bad gateway`、`503 Service unavailable`、`504 Gateway timeout`，其余为 `HTTP <status>`）；`>= 500` 为 `API_SERVER_ERROR`，其余为 `API_ERROR`；
- 网络超时 → `HTTP_TIMEOUT`；其他传输错误 → `HTTP_NETWORK_ERROR`（两者 `HTTPStatus == 0`）；
- 网关 / 业务码映射（与 Node SDK 一致）：
  - `40001` → `VALIDATION_MISSING_REQUIRED`、`40002` → `VALIDATION_INVALID_FORMAT`
  - `40101`–`40107` → `API_UNAUTHORIZED`、`40301` → `API_FORBIDDEN`、`40401` → `API_NOT_FOUND`
  - `40901` / `40902` → `API_CONFLICT`、`42901` → `API_RATE_LIMITED`
  - `500` / `50001` / `50301` → `API_SERVER_ERROR`
- 重试判断：custody 业务码优先使用码表中的 `Retryable`；否则 HTTP 状态 `>= 500` 可重试，或在无 HTTP 状态时 `HTTP_TIMEOUT` / `HTTP_NETWORK_ERROR` / `API_RATE_LIMITED` / `API_SERVER_ERROR` 可重试。

### Custody 业务码

custody 业务码（`4xxxx`、`300004`、`120042`）映射为：

- `400103` → `CUSTODY_RESOURCE_NOT_EXISTS`（`THIRD_PARTY_RESOURCE_KEY_NOT_EXISTS`）
- `300004` / `400440` → `CUSTODY_INSUFFICIENT_FUNDS`
- `VALIDATION` 类 → `CUSTODY_VALIDATION_ERROR`，`STATE` 类 → `CUSTODY_STATE_ERROR`，其余 → `CUSTODY_BUSINESS_ERROR`

`SDKError.APIConstant` / `APIMeaning` / `Category` / `Retryable` 来自 custody 错误码表：

- `CustodyErrorInfos[code]` / `GetCustodyErrorInfo(code)`：查询 `Constant`、`Meaning`、`MeaningZh`、`Category`、`Retryable`
- `CustodyErrorsByRoute`：各网关路由可能返回的业务码
- 码值常量如 `CustodyBoardNotExist`、`CustodyAccountBalanceNotEnough` 等

### SDK 错误码常量

`SDKErrorCode` 常量（Go 名称为 `ErrCode*`，完整列表见 `AllSDKErrorCodes`，默认文案见 `ErrorCodeMessages`）：

`CONFIG_MISSING_BASE_URL`、`CONFIG_MISSING_APP_ID`、`CONFIG_MISSING_APP_SECRET`、`CONFIG_INVALID_APP_ID`、`TOKEN_NOT_FOUND`、`TOKEN_EXPIRED`、`TOKEN_REFRESH_FAILED`、`SIGNATURE_INVALID`、`SIGNATURE_TIMESTAMP_INVALID`、`SIGNATURE_NONCE_MISSING`、`HTTP_REQUEST_FAILED`、`HTTP_TIMEOUT`、`HTTP_NETWORK_ERROR`、`API_ERROR`、`API_UNAUTHORIZED`、`API_FORBIDDEN`、`API_NOT_FOUND`、`API_CONFLICT`、`API_RATE_LIMITED`、`API_SERVER_ERROR`、`VALIDATION_ERROR`、`VALIDATION_MISSING_REQUIRED`、`VALIDATION_INVALID_FORMAT`、`CUSTODY_VALIDATION_ERROR`、`CUSTODY_STATE_ERROR`、`CUSTODY_RESOURCE_NOT_EXISTS`、`CUSTODY_INSUFFICIENT_FUNDS`、`CUSTODY_BUSINESS_ERROR`。

---

## 环境地址

| 环境 | BaseURL |
| --- | --- |
| 本地 | `http://127.0.0.1:1000` |
| SIT 沙箱 | `https://custody-sit.cregis.ae/openplatform` |
| Keyfort 沙箱 | `https://custody.cregis.ae/openplatform` |
| Keyfort 生产 | `https://keyfort.cregis.com/openplatform` |

SDK 会自动拼接 `/api/thirdparty/...` 路径；`BaseURL` 末尾的 `/` 会被自动去除。跨环境混用 `authorizationId` / `AppSecret` 会得到 `40102`、`40301` 或 `400103`。

---

## 相关链接

- 官网：<https://cregis-cdk.github.io>
- GitHub 组织：<https://github.com/cregis-cdk>
- Go SDK 仓库：<https://github.com/cregis-cdk/openplatform-go>
- Go 模块文档：<https://pkg.go.dev/github.com/cregis-cdk/openplatform-go>

---

## License

MIT License，详见 [LICENSE](./LICENSE)。
