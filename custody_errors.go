package openplatform

import "strconv"

// Custody error codes thrown by the custody backend behind the gateway.
//
// The table below mirrors the Node SDK's custody-errors.ts (which is generated
// from docs/third-party-api-error-codes.md). Most custody business errors are
// sticky — the same request yields the same error — and only INFRA codes are
// flagged retryable.
const (
	// CustodyOnlyAcquiringAccountAllowed 120042: only platform-created acquiring accounts can be used as the pooling source.
	CustodyOnlyAcquiringAccountAllowed = 120042
	// CustodyAccountBalanceNotEnough 300004: payout account balance is insufficient.
	CustodyAccountBalanceNotEnough = 300004
	// CustodyTaskNotFound 400001: taskId is empty, does not exist, or belongs to another resource key.
	CustodyTaskNotFound = 400001
	// CustodyInitBoardFailed 400005: board threshold invalid or TrustVault initBoard failed.
	CustodyInitBoardFailed = 400005
	// CustodyAccountNotExist 400006: account does not exist or does not belong to this company.
	CustodyAccountNotExist = 400006
	// CustodyBoardExist 400008: the company already has an AVAILABLE or PENDING board.
	CustodyBoardExist = 400008
	// CustodyOperationNotSupport 400011: unsupported operation (accountType/operation/ecode mismatch).
	CustodyOperationNotSupport = 400011
	// CustodyCreateAddressFailed 400012: TrustVault getAddress failed.
	CustodyCreateAddressFailed = 400012
	// CustodyUpdateAccountFailed 400013: unexpected error creating a payout or submitting a task.
	CustodyUpdateAccountFailed = 400013
	// CustodyMerchantAccountNotExist 400026: account does not belong to the current ecode/unit when updating the whitelist.
	CustodyMerchantAccountNotExist = 400026
	// CustodyWhitelistUpdateInProgress 400027: a whitelist change for this account is already PENDING.
	CustodyWhitelistUpdateInProgress = 400027
	// CustodyBoardNotExist 400030: the company has no AVAILABLE board.
	CustodyBoardNotExist = 400030
	// CustodyCreateVaultFailed 400036: project creation returned null or vault initialization failed.
	CustodyCreateVaultFailed = 400036
	// CustodyAccountUnitNotExist 400042: treasury unit does not exist or is not owned by this company/developer.
	CustodyAccountUnitNotExist = 400042
	// CustodyAccountGroupNotActivated 400048: payout account is not activated (status = 0).
	CustodyAccountGroupNotActivated = 400048
	// CustodyContractFactoryDeployFailed 400056: contract factory deployment failed for the new network.
	CustodyContractFactoryDeployFailed = 400056
	// CustodyAccountUnitNameExist 400062: a custom treasury unit with this name already exists.
	CustodyAccountUnitNameExist = 400062
	// CustodyPublicKeyExist 400067: public key is already used by another user.
	CustodyPublicKeyExist = 400067
	// CustodySignerNotExistOrNotEnough 400070: no signers available.
	CustodySignerNotExistOrNotEnough = 400070
	// CustodyAccountPooling 400083: this account is already being pooled.
	CustodyAccountPooling = 400083
	// CustodyPasswordFormatError 400099: password format error.
	CustodyPasswordFormatError = 400099
	// CustodyInvalidPayoutAmount 400101: aggregated payout amount is <= 0.
	CustodyInvalidPayoutAmount = 400101
	// CustodyEnergyPeriodNotStart 400102: TRON energy rental failed during pooling.
	CustodyEnergyPeriodNotStart = 400102
	// CustodyThirdPartyResourceKeyNotExists 400103: resourceAccessKey is empty, missing or not ACTIVE.
	CustodyThirdPartyResourceKeyNotExists = 400103
	// CustodyMerchantNotExist 400109: merchant ecode is empty or the merchant does not exist.
	CustodyMerchantNotExist = 400109
	// CustodyInitTreasuryUnitFailed 400112: TrustVault treasury unit initialization failed.
	CustodyInitTreasuryUnitFailed = 400112
	// CustodyBoardUpdateInProgress 400119: a board change is already PENDING.
	CustodyBoardUpdateInProgress = 400119
	// CustodyFundflowUpdateInProgress 400120: a fund-flow change for this vault account is already PENDING.
	CustodyFundflowUpdateInProgress = 400120
	// CustodyMerchantProjectNotExist 400127: no project found for the merchant/treasury unit.
	CustodyMerchantProjectNotExist = 400127
	// CustodyPayToAddressExceedLimit 400214: too many payTo addresses.
	CustodyPayToAddressExceedLimit = 400214
	// CustodyCoinAccountAlreadyExists 400215: this coin + network already exists on the unit.
	CustodyCoinAccountAlreadyExists = 400215
	// CustodyNetworkNotSupport 400216: the new network is not supported by the project.
	CustodyNetworkNotSupport = 400216
	// CustodyCreateMerchantFailed 400438: merchant persistence returned null during registration.
	CustodyCreateMerchantFailed = 400438
	// CustodyAddressBalanceNotEnough 400440: source address balance cannot cover this payout.
	CustodyAddressBalanceNotEnough = 400440
	// CustodyAddressBalanceCheckFailed 400441: could not acquire the payout address lock.
	CustodyAddressBalanceCheckFailed = 400441
)

// CustodyErrorCategory classifies custody business errors.
type CustodyErrorCategory string

const (
	CustodyCategoryValidation CustodyErrorCategory = "VALIDATION"
	CustodyCategoryAuth       CustodyErrorCategory = "AUTH"
	CustodyCategoryState      CustodyErrorCategory = "STATE"
	CustodyCategoryCapacity   CustodyErrorCategory = "CAPACITY"
	CustodyCategoryInfra      CustodyErrorCategory = "INFRA"
)

// CustodyErrorInfo describes one custody business error code.
type CustodyErrorInfo struct {
	// Constant is the symbolic name returned in the message (e.g. BOARD_NOT_EXIST).
	Constant string
	// Meaning explains what the code means / when it is raised (English).
	Meaning string
	// MeaningZh is the Chinese wording from docs/third-party-api-error-codes.md.
	MeaningZh string
	// Category classifies the error.
	Category CustodyErrorCategory
	// Retryable reports whether a plain retry can help. Most custody business
	// errors are sticky; only infra/transient ones are flagged.
	Retryable bool
}

// CustodyErrorInfos maps every custody business error code to its metadata.
var CustodyErrorInfos = map[int]CustodyErrorInfo{
	CustodyOnlyAcquiringAccountAllowed: {
		Constant:  "ONLY_ACQUIRING_ACCOUNT_ALLOWED",
		Meaning:   "Only platform-created acquiring accounts can be used as the pooling source",
		MeaningZh: "归集来源账户不是 platform 创建的 acquiring 账户",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyAccountBalanceNotEnough: {
		Constant:  "ACCOUNT_BALANCE_NOT_ENOUGH",
		Meaning:   "Payout account balance is insufficient (or the freeze-row update matched 0 rows; pooling found no usable address / estimated amount below the requested amount)",
		MeaningZh: "出金账户余额不足；账户冻结行更新影响行数为 0；归集时无可用地址或预估金额不足",
		Category:  CustodyCategoryCapacity,
		Retryable: false,
	},
	CustodyTaskNotFound: {
		Constant:  "TASK_NOT_FOUND",
		Meaning:   "taskId is empty, the task does not exist, or the task does not belong to this resource key",
		MeaningZh: "`taskId` 为空、按 taskId / 主键都查不到、或任务 ecode 与当前 key 不一致",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyInitBoardFailed: {
		Constant:  "INIT_BOARD_FAILED",
		Meaning:   "Board threshold is invalid (<= 0 or greater than the guardian count), or the TrustVault initBoard call failed",
		MeaningZh: "初始化 Board 时门限非法（≤0 或 > 守护人数），或 TrustVault `initBoard` 非 200",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyAccountNotExist: {
		Constant:  "ACCOUNT_NOT_EXIST",
		Meaning:   "Account does not exist or does not belong to this company",
		MeaningZh: "账户不存在或不属于当前企业：加币种引用外部账户、创建地址、出金、归集、修改资金流、修改白名单",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyBoardExist: {
		Constant:  "BOARD_EXIST",
		Meaning:   "The company already has an AVAILABLE or PENDING board; duplicate initialization is not allowed",
		MeaningZh: "企业已有 `AVAILABLE` 或 `PENDING` 的 Board，不允许重复初始化",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyOperationNotSupport: {
		Constant:  "OPERATION_NOT_SUPPORT",
		Meaning:   "Unsupported operation (accountType not PAYIN/PAYOUT/PRIMARY, payout operation not payout/withdraw/allocate, or ecode mismatch when adding a user)",
		MeaningZh: "添加用户时 ecode 与 key 所属企业不一致；地址查询的 accountType 非 PAYIN/PAYOUT/PRIMARY；出金 operation 非 payout/withdraw/allocate",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyCreateAddressFailed: {
		Constant:  "CREATE_ADDRESS_FAILED",
		Meaning:   "TrustVault getAddress failed while adding a network or creating an address",
		MeaningZh: "加币种新增网络、或按账户创建地址时，TrustVault `getAddress` 非 200",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyUpdateAccountFailed: {
		Constant:  "UPDATE_ACCOUNT_FAILED",
		Meaning:   "Unexpected error while creating a payout or submitting a task (catch-all)",
		MeaningZh: "出金、提交任务的兜底 catch：任何非 `SparkException` 的异常",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyMerchantAccountNotExist: {
		Constant:  "MERCHANT_ACCOUNT_NOT_EXIST",
		Meaning:   "Account does not belong to the current ecode / unit when updating the whitelist",
		MeaningZh: "CRM 错误码：白名单变更时账户不属于当前 ecode / unit",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyWhitelistUpdateInProgress: {
		Constant:  "WHITELIST_UPDATE_IN_PROGRESS",
		Meaning:   "A whitelist change for this account is already PENDING",
		MeaningZh: "同账户已有 `PENDING` 的白名单变更",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyBoardNotExist: {
		Constant:  "BOARD_NOT_EXIST",
		Meaning:   "The company has no AVAILABLE board (required for board update, fund control and whitelist changes)",
		MeaningZh: "修改 Board、资金流、白名单时企业没有 `AVAILABLE` 的 Board",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyCreateVaultFailed: {
		Constant:  "CREATE_VAULT_FAILED",
		Meaning:   "Project creation returned null or vault initialization failed during merchant registration",
		MeaningZh: "三方注册企业时建项目返回 null，或 `ProjectInitHandler` 创建金库失败",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyAccountUnitNotExist: {
		Constant:  "ACCOUNT_UNIT_NOT_EXIST",
		Meaning:   "Treasury unit does not exist, does not belong to this company, or was not created by this developer",
		MeaningZh: "unit 不存在、不属于当前企业，或不是当前开发者创建的",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyAccountGroupNotActivated: {
		Constant:  "ACCOUNT_GROUP_NOT_ACTIVATED",
		Meaning:   "Payout account is not activated (status = 0)",
		MeaningZh: "出金账户 `status = 0`（未激活）",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyContractFactoryDeployFailed: {
		Constant:  "CONTRACT_FACTORY_DEPLOY_FAILED",
		Meaning:   "Contract factory deployment failed for the new network",
		MeaningZh: "创建 unit、加币种时新网络的合约工厂部署失败",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyAccountUnitNameExist: {
		Constant:  "ACCOUNT_UNIT_NAME_EXIST",
		Meaning:   "A custom treasury unit with this name already exists in the company",
		MeaningZh: "自定义 unit 名称在企业内已存在",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyPublicKeyExist: {
		Constant:  "PUBLIC_KEY_EXIST",
		Meaning:   "Public key is already used by another user, or the same email tried to change its public key",
		MeaningZh: "公钥已被其他用户占用；或同一邮箱试图更换公钥",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodySignerNotExistOrNotEnough: {
		Constant:  "SIGNER_NOT_EXIST_OR_NOT_ENOUGH",
		Meaning:   "No signers available (guardians list empty, or the users have no public key bound)",
		MeaningZh: "初始化 Board 时 guardians 为空；加币种下发资金流任务时 TrustVault 未返回签名人",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyAccountPooling: {
		Constant:  "ACCOUNT_POOLING",
		Meaning:   "This account is already being pooled (Redis pooling lock is held)",
		MeaningZh: "该账户正在归集中（Redis 归集锁被占用）",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyPasswordFormatError: {
		Constant:  "PASSWORD_FORMAT_ERROR",
		Meaning:   "Password is empty, shorter than 8 characters, or lacks 3 of upper / lower / digit / special",
		MeaningZh: "密码为空、长度不足 8 位，或大小写/数字/特殊字符不足 3 类",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyInvalidPayoutAmount: {
		Constant:  "INVALID_PAYOUT_AMOUNT",
		Meaning:   "Aggregated payout amount is <= 0",
		MeaningZh: "出金 payTo 按地址聚合后总金额 ≤ 0",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyEnergyPeriodNotStart: {
		Constant:  "ENERGY_PERIOD_NOT_START",
		Meaning:   "TRON energy rental failed during pooling",
		MeaningZh: "归集时 TRON 能量租赁失败",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyThirdPartyResourceKeyNotExists: {
		Constant:  "THIRD_PARTY_RESOURCE_KEY_NOT_EXISTS",
		Meaning:   "resourceAccessKey is empty, does not exist, or is not ACTIVE",
		MeaningZh: "`resourceAccessKey` 为空、不存在或状态非 `ACTIVE`（除注册企业外所有接口）",
		Category:  CustodyCategoryAuth,
		Retryable: false,
	},
	CustodyMerchantNotExist: {
		Constant:  "MERCHANT_NOT_EXIST",
		Meaning:   "Merchant ecode is empty or the merchant does not exist",
		MeaningZh: "企业 ecode 为空或企业不存在（注册企业的入驻编排链路）",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyInitTreasuryUnitFailed: {
		Constant:  "INIT_TREASURY_UNIT_FAILED",
		Meaning:   "TrustVault treasury unit initialization failed or returned a different account count",
		MeaningZh: "TrustVault 初始化 unit 非 200，或返回账户数与请求不一致",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyBoardUpdateInProgress: {
		Constant:  "BOARD_UPDATE_IN_PROGRESS",
		Meaning:   "A board change is already PENDING",
		MeaningZh: "已有 `PENDING` 的 Board 变更",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyFundflowUpdateInProgress: {
		Constant:  "FUNDFLOW_UPDATE_IN_PROGRESS",
		Meaning:   "A fund-flow change for this vault account is already PENDING",
		MeaningZh: "同金库账户已有 `PENDING` 的资金流变更",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyMerchantProjectNotExist: {
		Constant:  "MERCHANT_PROJECT_NOT_EXIST",
		Meaning:   "No project found for the merchant / treasury unit",
		MeaningZh: "按 key 的企业找不到项目；出金时按 unit 找不到项目",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyPayToAddressExceedLimit: {
		Constant:  "PAY_TO_ADDRESS_EXCEED_LIMIT",
		Meaning:   "Too many payTo addresses (network limit, default 150); one-to-many payouts are not allowed when Travel Rule is enabled",
		MeaningZh: "出金付款地址数超过网络上限（默认 150）；Travel Rule 开启时一对多付款",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyCoinAccountAlreadyExists: {
		Constant:  "COIN_ACCOUNT_ALREADY_EXISTS",
		Meaning:   "This coin + network already exists on the unit",
		MeaningZh: "加币种时该币种 + 网络已存在",
		Category:  CustodyCategoryState,
		Retryable: false,
	},
	CustodyNetworkNotSupport: {
		Constant:  "NETWORK_NOT_SUPPORT",
		Meaning:   "The new network is not supported by the project",
		MeaningZh: "加币种的新网络不在项目支持网络内",
		Category:  CustodyCategoryValidation,
		Retryable: false,
	},
	CustodyCreateMerchantFailed: {
		Constant:  "CREATE_MERCHANT_FAILED",
		Meaning:   "Merchant persistence returned null during merchant registration",
		MeaningZh: "三方注册企业时企业落库返回 null",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
	CustodyAddressBalanceNotEnough: {
		Constant:  "ADDRESS_BALANCE_NOT_ENOUGH",
		Meaning:   "Source address is empty, or its available amount (excluding held funds and in-flight payouts) cannot cover this payout",
		MeaningZh: "出金来源地址为空；或地址可用额（扣除隔离资金与其他在途出金）不足以覆盖本单",
		Category:  CustodyCategoryCapacity,
		Retryable: false,
	},
	CustodyAddressBalanceCheckFailed: {
		Constant:  "ADDRESS_BALANCE_CHECK_FAILED",
		Meaning:   "Could not acquire the payout address lock (held by another request, or Redis is unavailable)",
		MeaningZh: "出金地址锁获取失败、被其他请求持有，或 Redis 不可用（fail-closed）",
		Category:  CustodyCategoryInfra,
		Retryable: true,
	},
}

// CustodyErrorsByRoute maps gateway routeId values to the custody error codes
// that route can return (docs/third-party-api-error-codes.md §2).
var CustodyErrorsByRoute = map[string][]int{
	"treasury-list":                           {CustodyThirdPartyResourceKeyNotExists},
	"treasury-list-unit-account":              {CustodyThirdPartyResourceKeyNotExists},
	"treasury-address-by-account":             {CustodyAccountUnitNotExist, CustodyThirdPartyResourceKeyNotExists},
	"treasury-address":                        {CustodyOperationNotSupport, CustodyThirdPartyResourceKeyNotExists},
	"treasury-activities":                     {CustodyThirdPartyResourceKeyNotExists},
	"treasury-transfer-out":                   {CustodyThirdPartyResourceKeyNotExists},
	"treasury-transfer-in":                    {CustodyThirdPartyResourceKeyNotExists},
	"treasury-fund-records":                   {CustodyThirdPartyResourceKeyNotExists},
	"treasury-unit-fund-records":              {CustodyThirdPartyResourceKeyNotExists},
	"treasury-create-unit-address-by-account": {CustodyCreateAddressFailed, CustodyThirdPartyResourceKeyNotExists},
	"treasury-create-unit-address":            {CustodyAccountNotExist, CustodyCreateAddressFailed, CustodyThirdPartyResourceKeyNotExists},
	"treasury-create":                         {CustodyContractFactoryDeployFailed, CustodyThirdPartyResourceKeyNotExists, CustodyInitTreasuryUnitFailed, CustodyMerchantProjectNotExist},
	"treasury-create-custom":                  {CustodyContractFactoryDeployFailed, CustodyAccountUnitNameExist, CustodyThirdPartyResourceKeyNotExists, CustodyInitTreasuryUnitFailed, CustodyMerchantProjectNotExist},
	"merchant-register":                       {CustodyCreateVaultFailed, CustodyPublicKeyExist, CustodyPasswordFormatError, CustodyThirdPartyResourceKeyNotExists, CustodyMerchantNotExist, CustodyCreateMerchantFailed},
	"user-add":                                {CustodyOperationNotSupport, CustodyPublicKeyExist, CustodyPasswordFormatError, CustodyThirdPartyResourceKeyNotExists},
	"board-init":                              {CustodyInitBoardFailed, CustodyBoardExist, CustodySignerNotExistOrNotEnough, CustodyThirdPartyResourceKeyNotExists, CustodyMerchantProjectNotExist},
	"board-update":                            {CustodyBoardNotExist, CustodyThirdPartyResourceKeyNotExists, CustodyBoardUpdateInProgress, CustodyMerchantProjectNotExist},
	"treasury-add-coins":                      {CustodyAccountNotExist, CustodyCreateAddressFailed, CustodyAccountUnitNotExist, CustodyContractFactoryDeployFailed, CustodySignerNotExistOrNotEnough, CustodyThirdPartyResourceKeyNotExists, CustodyMerchantProjectNotExist, CustodyCoinAccountAlreadyExists, CustodyNetworkNotSupport},
	"treasury-payout":                         {CustodyAccountBalanceNotEnough, CustodyAccountNotExist, CustodyOperationNotSupport, CustodyUpdateAccountFailed, CustodyAccountUnitNotExist, CustodyAccountGroupNotActivated, CustodyInvalidPayoutAmount, CustodyThirdPartyResourceKeyNotExists, CustodyMerchantProjectNotExist, CustodyPayToAddressExceedLimit, CustodyAddressBalanceNotEnough, CustodyAddressBalanceCheckFailed},
	"treasury-pooling":                        {CustodyAccountBalanceNotEnough, CustodyAccountNotExist, CustodyAccountUnitNotExist, CustodyAccountPooling, CustodyEnergyPeriodNotStart, CustodyThirdPartyResourceKeyNotExists},
	"treasury-submit-task":                    {CustodyTaskNotFound, CustodyUpdateAccountFailed, CustodyThirdPartyResourceKeyNotExists},
	"treasury-fund-control-update":            {CustodyAccountNotExist, CustodyBoardNotExist, CustodyThirdPartyResourceKeyNotExists, CustodyFundflowUpdateInProgress},
	"treasury-whiltlist-update":               {CustodyMerchantAccountNotExist, CustodyWhitelistUpdateInProgress, CustodyBoardNotExist, CustodyThirdPartyResourceKeyNotExists},
}

// GetCustodyErrorInfo returns the registry entry for a custody error code.
func GetCustodyErrorInfo(code int) (CustodyErrorInfo, bool) {
	info, ok := CustodyErrorInfos[code]
	return info, ok
}

// custodyErrorText builds the human-readable text for a custody error code,
// mirroring mapApiError in the Node SDK.
func custodyErrorText(code int, info CustodyErrorInfo, message string) string {
	prefix := "Custody error [" + strconv.Itoa(code) + "] " + info.Constant
	if message != "" && message != info.Constant {
		return prefix + ": " + message
	}
	return prefix + ": " + info.Meaning
}
