package openplatform

// ============ Core / Common Types ============

// OrderItem is a sort order descriptor used in paginated responses.
type OrderItem struct {
	Column string `json:"column"`
	Asc    bool   `json:"asc"`
}

// PaginatedResponse is the unified paginated response envelope used by list
// endpoints.
type PaginatedResponse[T any] struct {
	Records []T         `json:"records"`
	Total   int64       `json:"total"`
	Current int64       `json:"current"`
	Size    int64       `json:"size"`
	Pages   int64       `json:"pages,omitempty"`
	Orders  []OrderItem `json:"orders,omitempty"`
}

// ============ OAuth Types ============

// OAuthToken is an OAuth token pair (kept for completeness with the other SDKs).
type OAuthToken struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
	TokenType    string `json:"tokenType"`
}

// AuthorizationResult is the result of an authorization flow.
type AuthorizationResult struct {
	AuthorizationID string `json:"authorizeId"` // 网关原始字段名 authorizeId，SDK 字段统一为 AuthorizationID
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	ExpiresIn    int64  `json:"expiresIn,omitempty"`
}

// GetAuthorizationURLRequest is the request for GetAuthorizationURL.
type GetAuthorizationURLRequest struct {
	// Permissions is the requested permission list (may be omitted; the
	// authorization page defaults to ["read"]).
	Permissions []string `json:"permissions,omitempty"`
	// State is the CSRF state value passed through to the authorization URL.
	State string `json:"state,omitempty"`
	// Callback is the server callback URL notified after authorization.
	Callback string `json:"callback,omitempty"`
	// Token is the developer-generated opaque string echoed in the callback
	// as oauthToken for identity mapping.
	Token string `json:"token,omitempty"`

	// Deprecated: RedirectURI is never sent to the gateway; use Callback.
	RedirectURI string `json:"-"`
}

// GetAuthorizationURLResult is the result of GetAuthorizationURL.
type GetAuthorizationURLResult struct {
	AuthorizeURL string `json:"authorizeUrl"`
	ExpiresIn    int64  `json:"expiresIn"`
	// AuthorizationID is returned by some backend versions.
	AuthorizationID string `json:"authorizeId,omitempty"` // 网关原始字段名 authorizeId
}

// ============ Treasury Unit Types ============

// CoinInfo identifies a coin on a network.
type CoinInfo struct {
	CoinID  string `json:"coinId"`
	Network string `json:"network"`
}

// FundControlRule is a fund control rule (threshold and limits).
type FundControlRule struct {
	Guardians          []string `json:"guardians,omitempty"`
	Threshold          string   `json:"threshold"`
	PerTransferLimit   string   `json:"perTransferLimit"`
	DailyTransferLimit string   `json:"dailyTransferLimit"`
}

// FundControl is the fund control configuration for one coin.
type FundControl struct {
	CoinID           string            `json:"coinId"`
	FundControlRules []FundControlRule `json:"fundControlRules,omitempty"`
}

// WhiteListCreateRequest is a whitelist entry.
type WhiteListCreateRequest struct {
	Network string `json:"network"`
	Address string `json:"address"`
	Alias   string `json:"alias,omitempty"`
}

// AnyCallRule is a generic call control rule.
type AnyCallRule struct {
	Guardians       []string `json:"guardians,omitempty"`
	Threshold       string   `json:"threshold"`
	AllowedCommands []string `json:"allowedCommands,omitempty"`
}

// WhitelistRule is a whitelist rule group.
type WhitelistRule struct {
	Accounts  []string                 `json:"accounts,omitempty"`
	Addresses []WhiteListCreateRequest `json:"addresses,omitempty"`
}

// AccountFundControl is an account-level fund control configuration.
type AccountFundControl struct {
	AccountID    int64         `json:"accountId"`
	FundControls []FundControl `json:"fundControls,omitempty"`
}

// CustomUnitDTO describes a custom unit account.
type CustomUnitDTO struct {
	AccountName string `json:"accountName"`
	AccountType string `json:"accountType"`
}

// CreateTreasuryUnitRequest is the request for CreateTreasuryUnit.
type CreateTreasuryUnitRequest struct {
	UnitName            string                   `json:"unitName"`
	BusinessScope       string                   `json:"businessScope"`
	BusinessPurpose     string                   `json:"businessPurpose,omitempty"`
	Topology            string                   `json:"topology"`
	CoinIDs             []CoinInfo               `json:"coinIds,omitempty"`
	AutoSignURL         string                   `json:"autoSignUrl,omitempty"`
	PrimaryManager      []FundControl            `json:"primaryManager,omitempty"`
	PrimaryWhiteList    []WhiteListCreateRequest `json:"primaryWhiteList,omitempty"`
	PrimaryAnycallRules []AnyCallRule            `json:"primaryAnycallRules,omitempty"`
	ThirdPartyEcode     string                   `json:"thirdPartyEcode,omitempty"`
	Remark              string                   `json:"remark,omitempty"`
	PayoutManager       []FundControl            `json:"payoutManager,omitempty"`
	PayinAnycallRules   []AnyCallRule            `json:"payinAnycallRules,omitempty"`
	PayoutAnycallRules  []AnyCallRule            `json:"payoutAnycallRules,omitempty"`
}

// CreateCustomUnitRequest is the request for CreateCustomUnit.
type CreateCustomUnitRequest struct {
	UnitName        string          `json:"unitName"`
	Topology        string          `json:"topology,omitempty"`
	BusinessScope   string          `json:"businessScope,omitempty"`
	IsSmart         *bool           `json:"isSmart,omitempty"`
	BusinessPurpose string          `json:"businessPurpose,omitempty"`
	CoinIDs         []CoinInfo      `json:"coinIds,omitempty"`
	CustomUnitDTOs  []CustomUnitDTO `json:"customUnitDTOs,omitempty"`
	WhitelistRules  []WhitelistRule `json:"whitelistRules,omitempty"`
	FundControls    [][]FundControl `json:"fundControls,omitempty"`
	ThirdPartyEcode string          `json:"thirdPartyEcode,omitempty"`
	Remark          string          `json:"remark,omitempty"`
}

// TreasuryUnitAccount is an account entry embedded in a TreasuryUnit.
type TreasuryUnitAccount struct {
	AccountName string `json:"account_name"`
	AccountType string `json:"account_type"`
}

// TreasuryUnit is a treasury unit (ProjectUnit). It is returned by create,
// create-custom and list.
type TreasuryUnit struct {
	ID                 int64                 `json:"id"`
	Ecode              string                `json:"ecode"`
	ProjectID          int64                 `json:"projectId"`
	Name               string                `json:"name"`
	UBO                string                `json:"ubo,omitempty"`
	CustodyServiceMode string                `json:"custodyServiceMode,omitempty"`
	Topology           string                `json:"topology,omitempty"`
	CoinIDs            []CoinInfo            `json:"coinIds"`
	Accounts           []TreasuryUnitAccount `json:"accounts"`
	BusinessPurpose    string                `json:"businessPurpose,omitempty"`
	Status             string                `json:"status"`
	Sort               int64                 `json:"sort,omitempty"`
	CreationType       string                `json:"creationType"`
	DeveloperID        string                `json:"developerId"`
	CreatorID          int64                 `json:"creatorId,omitempty"`
	Remark             string                `json:"remark"`
	CreateTime         string                `json:"createTime"`
	UpdateTime         string                `json:"updateTime"`
}

// CreateTreasuryUnitResponse is an alias of TreasuryUnit (the custody API
// returns the same ProjectUnit object for create and create-custom).
type CreateTreasuryUnitResponse = TreasuryUnit

// GetUnitAddressRequest is the query body for address queries.
type GetUnitAddressRequest struct {
	UnitID      int64  `json:"unitId,omitempty"`
	AccountType string `json:"accountType,omitempty"`
	PageSize    int    `json:"pageSize,omitempty"`
	PageNum     int    `json:"pageNum,omitempty"`
	CoinID      string `json:"coinId,omitempty"`
	Network     string `json:"network,omitempty"`
	// BalanceGt filters addresses whose on-chain balance is strictly greater
	// than this decimal string (smallest unit).
	BalanceGt string `json:"balanceGt,omitempty"`
}

// CreateUnitAddressRequest is the request for CreateUnitAddress.
type CreateUnitAddressRequest struct {
	UnitID      int64  `json:"unitId"`
	AccountType string `json:"accountType"`
	Network     string `json:"network"`
	CoinID      string `json:"coinId"`
	Number      int    `json:"number"`
}

// ProjectUnitAccountAddress is an address returned by the address list
// queries (OpenAPI ProjectUnitAccountAddress).
type ProjectUnitAccountAddress struct {
	ID             int64  `json:"id"`
	Ecode          string `json:"ecode"`
	VaultCode      string `json:"vaultCode"`
	ProjectID      int64  `json:"projectId"`
	Address        string `json:"address"`
	VaultAccountID string `json:"vaultAccountId"`
	CusAccountID   int64  `json:"cusAccountId"`
	TreasuryUnitID int64  `json:"treasuryUnitId"`
	CoinID         string `json:"coinId"`
	Network        string `json:"network"`
	Series         string `json:"series,omitempty"`
	AddressIndex   int    `json:"addressIndex"`
	Alias          string `json:"alias,omitempty"`
	IsSmart        int    `json:"isSmart"`
	IsContract     int    `json:"isContract"`
	Status         int    `json:"status"`
	AccountType    string `json:"accountType"`
	Available      int    `json:"available"`
	HoldAmount     int64  `json:"holdAmount"`
	HoldFrozen     int    `json:"holdFrozen"`
	RiskLevel      string `json:"riskLevel,omitempty"`
	RiskScore      string `json:"riskScore,omitempty"`
	RiskCheckTime  string `json:"riskCheckTime,omitempty"`
	ExpireTime     int64  `json:"expireTime,omitempty"`
	UserID         string `json:"userId,omitempty"`
	LastUsedTime   string `json:"lastUsedTime,omitempty"`
	CoolingEndTime string `json:"coolingEndTime,omitempty"`
	// Balance is the on-chain balance (smallest unit, decimal string) returned
	// by address-by-account queries.
	Balance    string `json:"balance,omitempty"`
	CreateTime string `json:"createTime"`
	UpdateTime string `json:"updateTime"`
}

// UnitAddress is an alias of ProjectUnitAccountAddress kept for compatibility
// with the Node SDK's older name.
type UnitAddress = ProjectUnitAccountAddress

// AccountAddressVO is an address returned by the create-address APIs
// (OpenAPI AccountAddressVO).
type AccountAddressVO struct {
	ID             int64  `json:"id"`
	Ecode          string `json:"ecode"`
	VaultCode      string `json:"vaultCode"`
	ProjectID      int64  `json:"projectId"`
	Address        string `json:"address"`
	Alias          string `json:"alias,omitempty"`
	AccountID      string `json:"accountId,omitempty"`
	CusAccountID   int64  `json:"cusAccountId"`
	TreasuryUnitID int64  `json:"treasuryUnitId"`
	CoinID         string `json:"coinId"`
	Network        string `json:"network"`
	IsSmart        int    `json:"isSmart"`
	IsContract     int    `json:"isContract"`
	Status         int    `json:"status"`
	HoldAmount     int64  `json:"holdAmount"`
	RiskLevel      string `json:"riskLevel,omitempty"`
	RiskScore      string `json:"riskScore,omitempty"`
	AccountType    string `json:"accountType"`
	CreateTime     string `json:"createTime"`
	UpdateTime     string `json:"updateTime"`
	Balance        string `json:"balance"`
}

// UnitAccount is a treasury unit account (OpenAPI ProjectUnitAccount).
type UnitAccount struct {
	ID             int64  `json:"id"`
	Ecode          string `json:"ecode"`
	VaultCode      string `json:"vaultCode"`
	VaultAccountID string `json:"vaultAccountId"`
	ProjectID      int64  `json:"projectId"`
	TreasuryUnitID int64  `json:"treasuryUnitId"`
	AccountName    string `json:"accountName"`
	FundFlowCode   string `json:"fundFlowCode,omitempty"`
	AnycallCode    string `json:"anycallCode"`
	AutoSignURL    string `json:"autoSignUrl,omitempty"`
	Balance        int64  `json:"balance"`
	FreezeBalance  int64  `json:"freezeBalance"`
	HoldBalance    int64  `json:"holdBalance"`
	CoinID         string `json:"coinId"`
	Network        string `json:"network"`
	Type           string `json:"type"`
	AccountType    string `json:"accountType,omitempty"`
	Status         int    `json:"status"`
	Income         int64  `json:"income"`
	Outcome        int64  `json:"outcome"`
	IsSmart        bool   `json:"isSmart"`
	Remark         string `json:"remark,omitempty"`
	CreateTime     string `json:"createTime"`
	UpdateTime     string `json:"updateTime"`
}

// ============ Pooling / Payout Types ============

// PoolingRequest is the request for Pooling.
type PoolingRequest struct {
	UnitID        int64    `json:"unitId"`
	FromAccountID int64    `json:"fromAccountId"`
	Address       string   `json:"address"`
	Amount        int64    `json:"amount"`
	CoinID        string   `json:"coinId"`
	Network       string   `json:"network"`
	Lang          string   `json:"lang,omitempty"`
	Note          string   `json:"note,omitempty"`
	Includes      []string `json:"includes,omitempty"`
	Excludes      []string `json:"excludes,omitempty"`
}

// PayTo is one payout target.
type PayTo struct {
	To           string   `json:"to"`
	Amount       int64    `json:"amount"`
	KyaRiskScore *float64 `json:"kyaRiskScore,omitempty"`
	RuleNames    []string `json:"ruleNames,omitempty"`
}

// TravelRulePayload is the Travel Rule beneficiary payload.
type TravelRulePayload struct {
	BeneficiaryType                string `json:"beneficiaryType,omitempty"`
	BeneficiaryName                string `json:"beneficiaryName,omitempty"`
	BeneficiaryDob                 string `json:"beneficiaryDob,omitempty"`
	BeneficiaryIDNumber            string `json:"beneficiaryIdNumber,omitempty"`
	BeneficiaryIDType              string `json:"beneficiaryIdType,omitempty"`
	BeneficiaryNationality         string `json:"beneficiaryNationality,omitempty"`
	BeneficiaryLegalName           string `json:"beneficiaryLegalName,omitempty"`
	BeneficiaryLegalRegistrationNo string `json:"beneficiaryLegalRegistrationNo,omitempty"`
	BeneficiaryLegalCountry        string `json:"beneficiaryLegalCountry,omitempty"`
	BeneficiaryVaspDid             string `json:"beneficiaryVaspDid,omitempty"`
	BeneficiaryVaspName            string `json:"beneficiaryVaspName,omitempty"`
}

// TravelRuleRequest is the Travel Rule section of a payout request.
type TravelRuleRequest struct {
	ReferenceID string             `json:"referenceId,omitempty"`
	Payload     *TravelRulePayload `json:"payload,omitempty"`
}

// CreatePayoutRequest is the request for CreatePayout.
type CreatePayoutRequest struct {
	PayTo          []PayTo            `json:"payTo,omitempty"`
	FromAccountID  int64              `json:"fromAccountId"`
	UnitID         int64              `json:"unitId"`
	CoinID         string             `json:"coinId"`
	Network        string             `json:"network"`
	FromAddress    string             `json:"fromAddress"`
	OrderID        string             `json:"orderId"`
	Operation      string             `json:"operation,omitempty"`
	ToCusAccountID int64              `json:"toCusAccountId,omitempty"`
	Username       string             `json:"username,omitempty"`
	UserID         string             `json:"userId,omitempty"`
	Note           string             `json:"note,omitempty"`
	Lang           string             `json:"lang,omitempty"`
	Initiator      string             `json:"initiator,omitempty"`
	MerchantType   string             `json:"merchantType"`
	TravelRule     *TravelRuleRequest `json:"travelRule,omitempty"`
}

// ============ Task Types ============

// SubmitTaskRequest is the request for SubmitTask.
type SubmitTaskRequest struct {
	Signatures map[string][]string `json:"signatures,omitempty"`
	Confirmed  bool                `json:"confirmed"`
}

// TaskListQuery filters the task list.
type TaskListQuery struct {
	PageNum    *int   `json:"pageNum,omitempty"`
	PageSize   *int   `json:"pageSize,omitempty"`
	BusinessID string `json:"businessId,omitempty"`
	TaskType   string `json:"taskType,omitempty"`
	TaskID     string `json:"taskId,omitempty"`
	State      string `json:"state,omitempty"`
}

// TaskDetailQuery filters task detail (both fields are required).
type TaskDetailQuery struct {
	BusinessID string `json:"businessId,omitempty"`
	TaskType   string `json:"taskType,omitempty"`
}

// WCCIPCmdAuditTask is an approval audit task (OpenAPI WCCIPCmdAuditTask).
type WCCIPCmdAuditTask struct {
	ID                    int64    `json:"id"`
	TaskID                string   `json:"taskId"`
	VaultCode             string   `json:"vaultCode"`
	ProjectID             int64    `json:"projectId"`
	AccountID             string   `json:"accountId"`
	AccountType           string   `json:"accountType"`
	Submitter             string   `json:"submitter"`
	Ecode                 string   `json:"ecode"`
	CmdType               string   `json:"cmdType"`
	CmdBasic              any      `json:"cmdBasic,omitempty"`
	CmdForm               any      `json:"cmdForm,omitempty"`
	BusinessID            string   `json:"businessId"`
	State                 string   `json:"state"`
	BusinessType          string   `json:"businessType"`
	TaskType              string   `json:"taskType"`
	CreateTime            string   `json:"createTime"`
	UpdateTime            string   `json:"updateTime"`
	SignContent           string   `json:"signContent"`
	SignContentKeyMapping string   `json:"signContentKeyMapping"`
	Total                 int      `json:"total"`
	Threshold             int      `json:"threshold"`
	Signers               []string `json:"signers"`
	AlgoType              string   `json:"algoType"`
	Initiator             string   `json:"initiator"`
	TaskOperation         string   `json:"taskOperation"`
	SignersLevel          int      `json:"signersLevel"`
	CoinID                string   `json:"coinId"`
	UnitName              string   `json:"unitName"`
	AccountName           string   `json:"accountName"`
	Includes              []string `json:"includes"`
	Sponsored             bool     `json:"sponsored"`
	Remark                string   `json:"remark"`
}

// AuditTask is an alias of WCCIPCmdAuditTask (payout results are audit tasks).
type AuditTask = WCCIPCmdAuditTask

// ============ Query Types ============

// QueryCondition is a single query filter condition.
type QueryCondition struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
	Oper  string `json:"oper,omitempty"`
	Join  string `json:"join,omitempty"`
}

// PaginationQuery is the common paginated query body.
type PaginationQuery struct {
	PageIndex  *int             `json:"pageIndex,omitempty"`
	PageSize   *int             `json:"pageSize,omitempty"`
	SortFields string           `json:"sortFields,omitempty"`
	QueryList  []QueryCondition `json:"queryList,omitempty"`
}

// PageRequest is a simple page request (kept for parity with the Node types).
type PageRequest struct {
	PageSize   int    `json:"pageSize,omitempty"`
	PageNum    int    `json:"pageNum,omitempty"`
	SortFields string `json:"sortFields,omitempty"`
}

// ListTreasuryUnitsOptions are the optional filters for ListTreasuryUnits.
type ListTreasuryUnitsOptions struct {
	PageSize   int    `json:"pageSize,omitempty"`
	PageNum    int    `json:"pageNum,omitempty"`
	SortFields string `json:"sortFields,omitempty"`
}

// ============ Activity / Order / Record Types ============

// ProjectUnitActivity is an activity record (OpenAPI ProjectUnitActivity).
type ProjectUnitActivity struct {
	ID               int64  `json:"id"`
	Ecode            string `json:"ecode"`
	ProjectID        int64  `json:"projectId"`
	TreasuryUnitID   int64  `json:"treasuryUnitId"`
	LedgerID         int64  `json:"ledgerId,omitempty"`
	CusAccountID     int64  `json:"cusAccountId"`
	AccountType      string `json:"accountType"`
	CpAccountID      int64  `json:"cpAccountId,omitempty"`
	CoinID           string `json:"coinId"`
	Network          string `json:"network"`
	Type             string `json:"type"`
	Amount           int64  `json:"amount"`
	Direction        string `json:"direction"`
	OrderID          string `json:"orderId"`
	BusinessID       string `json:"businessId,omitempty"`
	Status           string `json:"status"`
	TravelRuleStatus string `json:"travelRuleStatus"`
	KytStatus        string `json:"kytStatus"`
	KyaStatus        string `json:"kyaStatus,omitempty"`
	CreateTime       string `json:"createTime"`
	UpdateTime       string `json:"updateTime"`
}

// ProjectUnitTransferOutOrder is a transfer-out order
// (OpenAPI ProjectUnitTransferOutOrder).
type ProjectUnitTransferOutOrder struct {
	ID                     int64   `json:"id"`
	Ecode                  string  `json:"ecode"`
	VaultCode              string  `json:"vaultCode"`
	ProjectID              int64   `json:"projectId"`
	TreasuryUnitID         int64   `json:"treasuryUnitId"`
	LedgerID               int64   `json:"ledgerId,omitempty"`
	CusAccountID           int64   `json:"cusAccountId"`
	Address                string  `json:"address,omitempty"`
	CoinID                 string  `json:"coinId"`
	Network                string  `json:"network"`
	BusinessScope          string  `json:"businessScope,omitempty"`
	TravelRuleReferenceID  string  `json:"travelRuleReferenceId,omitempty"`
	TravelRulePayload      string  `json:"travelRulePayload,omitempty"`
	TravelRuleStatus       string  `json:"travelRuleStatus,omitempty"`
	TravelRuleCheckStatus  string  `json:"travelRuleCheckStatus,omitempty"`
	TravelRuleCheckPayload string  `json:"travelRuleCheckPayload,omitempty"`
	KytStatus              string  `json:"kytStatus,omitempty"`
	KytRiskScore           float64 `json:"kytRiskScore,omitempty"`
	KytPayload             string  `json:"kytPayload,omitempty"`
	KyaRiskScore           float64 `json:"kyaRiskScore,omitempty"`
	ComplianceProvider     string  `json:"complianceProvider,omitempty"`
	OrderID                string  `json:"orderId"`
	TxID                   string  `json:"txId,omitempty"`
	Fee                    string  `json:"fee,omitempty"`
	CallbackStatus         string  `json:"callbackStatus,omitempty"`
	CreateTime             string  `json:"createTime"`
	UpdateTime             string  `json:"updateTime"`
	TaskID                 string  `json:"taskId,omitempty"`
	InputAmount            string  `json:"inputAmount"`
	TotalAmount            int64   `json:"totalAmount"`
	FundFlowCode           string  `json:"fundFlowCode,omitempty"`
	OrderState             string  `json:"orderState"`
	PayToList              []PayTo `json:"payToList"`
	Note                   string  `json:"note,omitempty"`
	BusinessID             string  `json:"businessId,omitempty"`
	TxCount                int     `json:"txCount,omitempty"`
	FailReason             string  `json:"failReason,omitempty"`
	TaskInitiator          string  `json:"taskInitiator,omitempty"`
	Source                 string  `json:"source,omitempty"`
	TaskOperation          string  `json:"taskOperation,omitempty"`
	VaspDid                string  `json:"vaspDid,omitempty"`
	VaspName               string  `json:"vaspName,omitempty"`
	VaspReviewStatus       string  `json:"vaspReviewStatus,omitempty"`
	VaspReviewedBy         string  `json:"vaspReviewedBy,omitempty"`
	VaspReviewedAt         string  `json:"vaspReviewedAt,omitempty"`
}

// ProjectUnitTransferInOrder is a transfer-in order
// (OpenAPI ProjectUnitTransferInOrder).
type ProjectUnitTransferInOrder struct {
	ID                     int64   `json:"id"`
	Ecode                  string  `json:"ecode"`
	VaultCode              string  `json:"vaultCode"`
	ProjectID              int64   `json:"projectId"`
	TreasuryUnitID         int64   `json:"treasuryUnitId,omitempty"`
	LedgerID               int64   `json:"ledgerId,omitempty"`
	CusAccountID           int64   `json:"cusAccountId"`
	Address                string  `json:"address"`
	CoinID                 string  `json:"coinId"`
	Network                string  `json:"network"`
	BusinessScope          string  `json:"businessScope,omitempty"`
	TravelRuleReferenceID  string  `json:"travelRuleReferenceId,omitempty"`
	TravelRulePayload      string  `json:"travelRulePayload,omitempty"`
	TravelRuleStatus       string  `json:"travelRuleStatus,omitempty"`
	TravelRuleCheckStatus  string  `json:"travelRuleCheckStatus,omitempty"`
	TravelRuleCheckPayload string  `json:"travelRuleCheckPayload,omitempty"`
	KytStatus              string  `json:"kytStatus,omitempty"`
	KytRiskScore           float64 `json:"kytRiskScore,omitempty"`
	KytPayload             string  `json:"kytPayload,omitempty"`
	KyaRiskScore           float64 `json:"kyaRiskScore,omitempty"`
	ComplianceProvider     string  `json:"complianceProvider,omitempty"`
	OrderID                string  `json:"orderId"`
	TxID                   string  `json:"txId"`
	Fee                    string  `json:"fee,omitempty"`
	CallbackStatus         string  `json:"callbackStatus,omitempty"`
	CreateTime             string  `json:"createTime"`
	UpdateTime             string  `json:"updateTime"`
	CpAddress              string  `json:"cpAddress"`
	Amount                 int64   `json:"amount"`
	OrderState             string  `json:"orderState"`
	Type                   int     `json:"type"`
	Note                   string  `json:"note,omitempty"`
	Initiator              int     `json:"initiator"`
}

// ProjectUnitFundRecord is an account-level fund record
// (OpenAPI ProjectUnitFundRecord).
type ProjectUnitFundRecord struct {
	ID             int64  `json:"id"`
	Ecode          string `json:"ecode"`
	ProjectID      int64  `json:"projectId"`
	TreasuryUnitID int64  `json:"treasuryUnitId"`
	CusAccountID   int64  `json:"cusAccountId"`
	TxID           string `json:"txId"`
	OrderID        string `json:"orderId"`
	CoinID         string `json:"coinId"`
	Network        string `json:"network"`
	FromAddr       string `json:"fromAddr"`
	ToAddr         string `json:"toAddr"`
	Direction      string `json:"direction"`
	Amount         int64  `json:"amount"`
	PreBalance     int64  `json:"preBalance"`
	PostBalance    int64  `json:"postBalance"`
	Fee            string `json:"fee"`
	TxType         string `json:"txType"`
	CreateTime     string `json:"createTime"`
}

// ProjectUnitLedgerFundRecord is a unit-level fund record
// (OpenAPI ProjectUnitLedgerFundRecord).
type ProjectUnitLedgerFundRecord struct {
	ID             int64  `json:"id"`
	Ecode          string `json:"ecode"`
	ProjectID      int64  `json:"projectId"`
	TreasuryUnitID int64  `json:"treasuryUnitId"`
	LedgerID       int64  `json:"ledgerId"`
	TxID           string `json:"txId"`
	OrderID        string `json:"orderId"`
	CoinID         string `json:"coinId"`
	Network        string `json:"network"`
	Amount         int64  `json:"amount"`
	PreBalance     int64  `json:"preBalance"`
	PostBalance    int64  `json:"postBalance"`
	Fee            string `json:"fee"`
	TxType         string `json:"txType"`
	CreateTime     string `json:"createTime"`
}

// ============ Merchant & User Types ============

// OwnerUser is the merchant owner user in a registration request.
type OwnerUser struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	PublicKey string `json:"publicKey,omitempty"`
}

// MerchantRegisterRequest is the request for RegisterMerchant.
type MerchantRegisterRequest struct {
	LegalName           string     `json:"legalName"`
	AppID               string     `json:"appId"`
	Alias               string     `json:"alias,omitempty"`
	Email               string     `json:"email,omitempty"`
	DBAName             string     `json:"dbaName,omitempty"`
	Jurisdiction        string     `json:"jurisdiction,omitempty"`
	RegistrationNumber  string     `json:"registrationNumber,omitempty"`
	DateOfIncorporation string     `json:"dateOfIncorporation,omitempty"`
	TaxID               string     `json:"taxId,omitempty"`
	EntityType          string     `json:"entityType,omitempty"`
	Networks            []string   `json:"networks,omitempty"`
	Owner               *OwnerUser `json:"owner,omitempty"`
}

// Merchant is a merchant enterprise.
type Merchant struct {
	ID                  int64  `json:"id"`
	Code                string `json:"code"`
	MerchantName        string `json:"merchantName"`
	Source              string `json:"source"`
	Alias               string `json:"alias"`
	Status              string `json:"status"`
	KybStatus           string `json:"kybStatus"`
	Email               string `json:"email"`
	SumsubApplicantID   string `json:"sumsubApplicantId"`
	Jurisdiction        string `json:"jurisdiction"`
	RegistrationNumber  string `json:"registrationNumber"`
	DateOfIncorporation string `json:"dateOfIncorporation"`
	TaxID               string `json:"taxId"`
	EntityType          string `json:"entityType"`
	DBAName             string `json:"dbaName"`
	CreatorID           int64  `json:"creatorId"`
	CreateTime          string `json:"createTime"`
	UpdateTime          string `json:"updateTime"`
}

// MerchantRegisterResult is the result of RegisterMerchant.
type MerchantRegisterResult struct {
	Ecode             string   `json:"ecode"`
	VaultCode         string   `json:"vaultCode"`
	AuthorizedID      string   `json:"authorizedId,omitempty"`
	ResourceAccessKey string   `json:"resourceAccessKey,omitempty"`
	AlreadyExists     bool     `json:"alreadyExists"`
	Merchant          Merchant `json:"merchant"`
}

// AddUserRequest is the request for AddUser.
type AddUserRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	PublicKey string `json:"publicKey,omitempty"`
	Ecode     string `json:"ecode,omitempty"`
	Role      string `json:"role,omitempty"`
}

// ConsoleUser is a user created by AddUser (OpenAPI ConsoleUser).
type ConsoleUser struct {
	ID            int64  `json:"id"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Pk            string `json:"pk"`
	State         string `json:"state"`
	APIFlag       bool   `json:"apiFlag"`
	Ecode         string `json:"ecode"`
	IsSetPassword bool   `json:"isSetPassword"`
	LoginTime     string `json:"loginTime"`
	LogoutTime    string `json:"logoutTime"`
	CreateTime    string `json:"createTime"`
	UpdateTime    string `json:"updateTime"`
}

// ============ Board Types ============

// StaffDTO is a board staff member (OpenAPI StaffDTO).
type StaffDTO struct {
	UserID    int64  `json:"userId"`
	UserName  string `json:"userName"`
	UserEmail string `json:"userEmail"`
	PublicKey string `json:"publicKey"`
}

// MerchantBoard is a guardian board (OpenAPI MerchantBoard).
type MerchantBoard struct {
	ID            int64      `json:"id"`
	Ecode         string     `json:"ecode"`
	ProjectID     int64      `json:"projectId"`
	UserInfos     []StaffDTO `json:"userInfos"`
	Threshold     int        `json:"threshold"`
	Status        string     `json:"status"`
	CreatorUserID int64      `json:"creatorUserId"`
	CreateTime    string     `json:"createTime"`
	UpdateTime    string     `json:"updateTime"`
}

// InitBoardRequest is the request for InitBoard.
type InitBoardRequest struct {
	Guardians []string `json:"guardians,omitempty"`
	Threshold int      `json:"threshold"`
	Lang      string   `json:"lang,omitempty"`
	Note      string   `json:"note,omitempty"`
}

// UpdateBoardRequest is the request for UpdateBoard. All fields are optional.
type UpdateBoardRequest struct {
	Guardians  []string `json:"guardians,omitempty"`
	Threshold  int      `json:"threshold,omitempty"`
	BusinessID string   `json:"businessId,omitempty"`
	Lang       string   `json:"lang,omitempty"`
	Note       string   `json:"note,omitempty"`
	// ValidUntilTime is the signature window in minutes (custody default 1440).
	ValidUntilTime int `json:"validUntilTime,omitempty"`
}

// ============ Add Coins / Fund Control / Whitelist ============

// AddUnitCoinsRequest is the request for AddCoins.
type AddUnitCoinsRequest struct {
	TreasuryUnitID      int64                `json:"treasuryUnitId"`
	CoinIDs             []CoinInfo           `json:"coinIds,omitempty"`
	AccountFundControls []AccountFundControl `json:"accountFundControls,omitempty"`
	Note                string               `json:"note,omitempty"`
}

// FundControlUpdateRequest is the request for UpdateFundControl.
type FundControlUpdateRequest struct {
	CusAccountID   int64         `json:"cusAccountId"`
	TreasuryUnitID int64         `json:"treasuryUnitId"`
	BusinessID     string        `json:"businessId,omitempty"`
	FundControls   []FundControl `json:"fundControls,omitempty"`
	Note           string        `json:"note,omitempty"`
}

// WhitelistUpdateRequest is the request for UpdateWhitelist.
type WhitelistUpdateRequest struct {
	AddItems         []WhiteListCreateRequest `json:"addItems,omitempty"`
	RemoveItems      []WhiteListCreateRequest `json:"removeItems,omitempty"`
	TreasuryUnitID   int64                    `json:"treasuryUnitId"`
	CusAccountID     int64                    `json:"cusAccountId"`
	AllowListEnabled string                   `json:"allowListEnabled,omitempty"`
	BusinessID       string                   `json:"businessId,omitempty"`
	Lang             string                   `json:"lang,omitempty"`
	Note             string                   `json:"note,omitempty"`
}

// ============ Callback Event Constants ============

// Callback event names pushed by the platform.
const (
	CallbackEventAuthorizationCreated = "authorization.created"
	CallbackEventAuthorizationRevoked = "authorization.revoked"
	CallbackEventAuthorizationExpired = "authorization.expired"
	CallbackEventTransactionCompleted = "transaction.completed"
	CallbackEventTransactionFailed    = "transaction.failed"
)

// ============ Common Value Constants ============

// BusinessScope values.
const (
	BusinessScopeDedicatedAccount = "DEDICATED_ACCOUNT"
	BusinessScopeOmnibusAccount   = "OMNIBUS_ACCOUNT"
	BusinessScopeOpenAPIProxy     = "OPEN_API_PROXY"
)

// Topology values.
const (
	TopologyOrbit              = "ORBIT"
	TopologySingleGeneral      = "SINGLE_GENERAL"
	TopologyQuadSmartIsolation = "QUAD_SMART_ISOLATION"
)

// AccountType values.
const (
	AccountTypeFreeze     = "FREEZE"
	AccountTypeDeposit    = "DEPOSIT"
	AccountTypePrimary    = "PRIMARY"
	AccountTypeReceivable = "RECEIVABLE"
	AccountTypePayout     = "PAYOUT"
	AccountTypePayin      = "PAYIN"
	AccountTypeGeneralGas = "GENERAL_GAS"
	AccountTypeQuarantine = "QUARANTINE"
	AccountTypeDirty      = "DIRTY"
)

// Payout operation values.
const (
	PayoutOperationWithdraw = "withdraw"
	PayoutOperationAllocate = "allocate"
	PayoutOperationPayout   = "payout"
)

// MerchantType values.
const (
	MerchantTypeNonFinancialCorporate = "NON_FINANCIAL_CORPORATE"
	MerchantTypeRegulatedVASP         = "REGULATED_VASP"
	MerchantTypeInternalSystem        = "INTERNAL_SYSTEM"
)
