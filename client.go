package openplatform

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config configures the SDK client.
type Config struct {
	// BaseURL is the gateway base URL (required), e.g. https://api.cregis.com.
	BaseURL string
	// AppID is the application identifier; must be a valid UUID (required).
	AppID string
	// AppSecret is the application secret (required).
	AppSecret string
	// Timeout is the per-request timeout. Zero (or negative) defaults to 30s.
	Timeout time.Duration
	// Debug enables request/response and callback logging via the standard log package.
	Debug bool
	// CallbackTimestampTolerance is the max allowed clock skew for the callback
	// X-Timestamp header. Zero defaults to 5 minutes; a negative value disables
	// the replay window check.
	CallbackTimestampTolerance time.Duration
	// HTTPClient optionally injects a custom *http.Client (e.g. one with a
	// custom Transport or proxy). When nil, a default client is created.
	HTTPClient *http.Client
}

// PublicConfig is a redacted view of the client configuration (no AppSecret).
type PublicConfig struct {
	BaseURL string
	AppID   string
	Timeout time.Duration
	Debug   bool
}

// CregisCdkClient is the Cregis OpenPlatform SDK client.
//
// All network methods take a context.Context as their first argument; pass
// context.Background() or a request-scoped context. A nil context is treated
// as context.Background().
type CregisCdkClient struct {
	cfg               Config
	baseURL           string
	appID             string
	appSecret         string
	timeout           time.Duration
	debug             bool
	callbackTolerance time.Duration
	httpClient        *http.Client
	callbackService   *CallbackService
}

// NewCregisCdkClient validates cfg and creates a CregisCdkClient.
func NewCregisCdkClient(cfg Config) (*CregisCdkClient, error) {
	if cfg.BaseURL == "" {
		return nil, NewConfigError(ErrCodeConfigMissingBaseURL, "baseUrl is required")
	}
	if cfg.AppID == "" {
		return nil, NewConfigError(ErrCodeConfigMissingAppID, "appId is required")
	}
	if !IsValidUUID(cfg.AppID) {
		return nil, NewConfigError(ErrCodeConfigInvalidAppID, "appId must be a valid UUID")
	}
	if cfg.AppSecret == "" {
		return nil, NewConfigError(ErrCodeConfigMissingAppSecret, "appSecret is required")
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	tolerance := cfg.CallbackTimestampTolerance
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	if tolerance < 0 {
		tolerance = 0
	}

	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}

	return &CregisCdkClient{
		cfg:               cfg,
		baseURL:           strings.TrimRight(cfg.BaseURL, "/"),
		appID:             cfg.AppID,
		appSecret:         cfg.AppSecret,
		timeout:           timeout,
		debug:             cfg.Debug,
		callbackTolerance: tolerance,
		httpClient:        hc,
		callbackService:   NewCallbackService(),
	}, nil
}

// Client is a deprecated alias for CregisCdkClient.
// Deprecated: use CregisCdkClient instead.
type Client = CregisCdkClient

// NewClient is a deprecated alias for NewCregisCdkClient.
// Deprecated: use NewCregisCdkClient instead.
func NewClient(cfg Config) (*CregisCdkClient, error) {
	return NewCregisCdkClient(cfg)
}

// Config returns a redacted view of the client configuration.
func (c *CregisCdkClient) Config() PublicConfig {
	return PublicConfig{
		BaseURL: c.cfg.BaseURL,
		AppID:   c.cfg.AppID,
		Timeout: c.timeout,
		Debug:   c.debug,
	}
}

// Callback returns the callback signature service.
func (c *CregisCdkClient) Callback() *CallbackService {
	return c.callbackService
}

func (c *CregisCdkClient) endpoint(path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return c.baseURL + path
}

// basicRequest builds a request envelope signed with the Basic signature.
func (c *CregisCdkClient) basicRequest(business any) requestBody {
	timestamp := GetTimestamp()
	nonce := GenerateNonce()
	return requestBody{
		Basic:    BuildBasicInfo(c.appID, c.appSecret, timestamp, nonce, business),
		Business: business,
	}
}

// resourceRequest builds a request envelope signed with the Resource signature.
func (c *CregisCdkClient) resourceRequest(authorizationID string, business any) requestBody {
	timestamp := GetTimestamp()
	nonce := GenerateNonce()
	return requestBody{
		Basic:    BuildBasicInfoWithAuthorization(c.appID, c.appSecret, authorizationID, timestamp, nonce, business),
		Business: business,
	}
}

// ============ OAuth / Authorization Methods ============

// GetAuthorizationURL returns the authorization URL for the OAuth flow.
// POST /api/thirdparty/oauth/authorizeUrl (Basic signature).
func (c *CregisCdkClient) GetAuthorizationURL(ctx context.Context, req GetAuthorizationURLRequest) (GetAuthorizationURLResult, error) {
	business := map[string]any{}
	if req.Permissions != nil {
		business["permissions"] = req.Permissions
	}
	if req.State != "" {
		business["state"] = req.State
	}
	// The gateway only accepts permissions/state/callback/token; the callback URL
	// travels in `callback`, never in `redirectUri`.
	if req.Callback != "" {
		business["callback"] = req.Callback
	}
	if req.Token != "" {
		business["token"] = req.Token
	}
	return postData[GetAuthorizationURLResult](ctx, c, "/api/thirdparty/oauth/authorizeUrl", c.basicRequest(business))
}

// ============ Treasury Unit Methods ============

// CreateTreasuryUnit creates a new treasury unit.
// POST /api/thirdparty/treasury/create (Resource signature).
func (c *CregisCdkClient) CreateTreasuryUnit(ctx context.Context, authorizationID string, req CreateTreasuryUnitRequest) (CreateTreasuryUnitResponse, error) {
	return postData[CreateTreasuryUnitResponse](ctx, c, "/api/thirdparty/treasury/create", c.resourceRequest(authorizationID, req))
}

// CreateCustomUnit creates a custom treasury unit.
// POST /api/thirdparty/treasury/create-custom (Resource signature).
func (c *CregisCdkClient) CreateCustomUnit(ctx context.Context, authorizationID string, req CreateCustomUnitRequest) (TreasuryUnit, error) {
	return postData[TreasuryUnit](ctx, c, "/api/thirdparty/treasury/create-custom", c.resourceRequest(authorizationID, req))
}

// ListTreasuryUnits lists treasury units.
// POST /api/thirdparty/treasury/list (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListTreasuryUnits(ctx context.Context, authorizationID string, opts *ListTreasuryUnitsOptions) ([]TreasuryUnit, error) {
	business := map[string]any{}
	if opts != nil {
		if opts.PageSize != 0 {
			business["pageSize"] = opts.PageSize
		}
		if opts.PageNum != 0 {
			business["pageNum"] = opts.PageNum
		}
		if opts.SortFields != "" {
			business["sortFields"] = opts.SortFields
		}
	}
	return postData[[]TreasuryUnit](ctx, c, "/api/thirdparty/treasury/list", c.resourceRequest(authorizationID, business))
}

// GetTreasuryUnitAddress queries treasury unit addresses.
// POST /api/thirdparty/treasury/address (Resource signature).
func (c *CregisCdkClient) GetTreasuryUnitAddress(ctx context.Context, authorizationID string, req GetUnitAddressRequest) (PaginatedResponse[ProjectUnitAccountAddress], error) {
	return postData[PaginatedResponse[ProjectUnitAccountAddress]](ctx, c, "/api/thirdparty/treasury/address", c.resourceRequest(authorizationID, req))
}

// GetUnitAddressByAccount queries addresses of an account (with on-chain balance).
// POST /api/thirdparty/treasury/address-by-account/{cusAccountId} (Resource signature).
// req may be nil.
func (c *CregisCdkClient) GetUnitAddressByAccount(ctx context.Context, authorizationID string, cusAccountID int64, req *GetUnitAddressRequest) (PaginatedResponse[ProjectUnitAccountAddress], error) {
	business := GetUnitAddressRequest{}
	if req != nil {
		business = *req
	}
	path := "/api/thirdparty/treasury/address-by-account/" + strconv.FormatInt(cusAccountID, 10)
	return postData[PaginatedResponse[ProjectUnitAccountAddress]](ctx, c, path, c.resourceRequest(authorizationID, business))
}

// Pooling sweeps funds to the primary account.
// POST /api/thirdparty/treasury/pooling (Resource signature).
func (c *CregisCdkClient) Pooling(ctx context.Context, authorizationID string, req PoolingRequest) (ProjectUnitTransferOutOrder, error) {
	return postData[ProjectUnitTransferOutOrder](ctx, c, "/api/thirdparty/treasury/pooling", c.resourceRequest(authorizationID, req))
}

// ListUnitAccount lists the accounts of a treasury unit.
// POST /api/thirdparty/treasury/list-unit-account/{unitId} (Resource signature).
func (c *CregisCdkClient) ListUnitAccount(ctx context.Context, authorizationID string, unitID int64) ([]UnitAccount, error) {
	path := "/api/thirdparty/treasury/list-unit-account/" + strconv.FormatInt(unitID, 10)
	return postData[[]UnitAccount](ctx, c, path, c.resourceRequest(authorizationID, map[string]any{}))
}

// CreateUnitAddress creates addresses by unit account type.
// POST /api/thirdparty/treasury/create-unit-address/{unitId}/{accountType}/{network}/{coinId}/{number}
// (Resource signature).
func (c *CregisCdkClient) CreateUnitAddress(ctx context.Context, authorizationID string, req CreateUnitAddressRequest) ([]AccountAddressVO, error) {
	segments := []string{
		strconv.FormatInt(req.UnitID, 10),
		url.PathEscape(req.AccountType),
		url.PathEscape(req.Network),
		url.PathEscape(req.CoinID),
		strconv.Itoa(req.Number),
	}
	path := "/api/thirdparty/treasury/create-unit-address/" + strings.Join(segments, "/")
	return postData[[]AccountAddressVO](ctx, c, path, c.resourceRequest(authorizationID, map[string]any{}))
}

// CreateUnitAddressByAccount creates addresses by account id.
// POST /api/thirdparty/treasury/create-unit-address-by-account/{cusAccountId}/{number}
// (Resource signature).
func (c *CregisCdkClient) CreateUnitAddressByAccount(ctx context.Context, authorizationID string, cusAccountID int64, number int) ([]AccountAddressVO, error) {
	path := "/api/thirdparty/treasury/create-unit-address-by-account/" +
		strconv.FormatInt(cusAccountID, 10) + "/" + strconv.Itoa(number)
	return postData[[]AccountAddressVO](ctx, c, path, c.resourceRequest(authorizationID, map[string]any{}))
}

// ============ Merchant / User / Board ============

// RegisterMerchant registers a merchant enterprise using the Basic signature.
// POST /api/thirdparty/merchant/register.
func (c *CregisCdkClient) RegisterMerchant(ctx context.Context, req MerchantRegisterRequest) (MerchantRegisterResult, error) {
	return postData[MerchantRegisterResult](ctx, c, "/api/thirdparty/merchant/register", c.basicRequest(req))
}

// RegisterMerchantWithAuthorization registers a merchant enterprise bound to an
// authorization record using the Resource signature. When authorizationID is
// empty the request falls back to the Basic signature (matching the Node SDK).
// POST /api/thirdparty/merchant/register.
func (c *CregisCdkClient) RegisterMerchantWithAuthorization(ctx context.Context, authorizationID string, req MerchantRegisterRequest) (MerchantRegisterResult, error) {
	var body requestBody
	if authorizationID != "" {
		body = c.resourceRequest(authorizationID, req)
	} else {
		body = c.basicRequest(req)
	}
	return postData[MerchantRegisterResult](ctx, c, "/api/thirdparty/merchant/register", body)
}

// AddUser adds a user.
// POST /api/thirdparty/user/add (Resource signature).
func (c *CregisCdkClient) AddUser(ctx context.Context, authorizationID string, req AddUserRequest) (ConsoleUser, error) {
	return postData[ConsoleUser](ctx, c, "/api/thirdparty/user/add", c.resourceRequest(authorizationID, req))
}

// InitBoard initializes the guardian board.
// POST /api/thirdparty/board/init (Resource signature).
func (c *CregisCdkClient) InitBoard(ctx context.Context, authorizationID string, req InitBoardRequest) (MerchantBoard, error) {
	return postData[MerchantBoard](ctx, c, "/api/thirdparty/board/init", c.resourceRequest(authorizationID, req))
}

// UpdateBoard updates an existing board. The change goes through the approval
// flow, so custody returns the resulting audit task, not the board.
// POST /api/thirdparty/board/update (Resource signature).
func (c *CregisCdkClient) UpdateBoard(ctx context.Context, authorizationID string, req UpdateBoardRequest) (WCCIPCmdAuditTask, error) {
	return postData[WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/board/update", c.resourceRequest(authorizationID, req))
}

// ============ Coins / Rules ============

// AddCoins adds coins/networks to a treasury unit.
// POST /api/thirdparty/treasury/add-coins (Resource signature).
func (c *CregisCdkClient) AddCoins(ctx context.Context, authorizationID string, req AddUnitCoinsRequest) ([]WCCIPCmdAuditTask, error) {
	return postData[[]WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/treasury/add-coins", c.resourceRequest(authorizationID, req))
}

// UpdateFundControl updates fund control rules; returns the resulting audit task.
// POST /api/thirdparty/treasury/fund-control-update (Resource signature).
func (c *CregisCdkClient) UpdateFundControl(ctx context.Context, authorizationID string, req FundControlUpdateRequest) (WCCIPCmdAuditTask, error) {
	return postData[WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/treasury/fund-control-update", c.resourceRequest(authorizationID, req))
}

// UpdateWhitelist updates the whitelist; returns the resulting audit task.
// POST /api/thirdparty/treasury/whitelist-update (Resource signature).
func (c *CregisCdkClient) UpdateWhitelist(ctx context.Context, authorizationID string, req WhitelistUpdateRequest) (WCCIPCmdAuditTask, error) {
	return postData[WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/treasury/whitelist-update", c.resourceRequest(authorizationID, req))
}

// ============ Payout Methods ============

// CreatePayout creates a payout order; returns the resulting audit task.
// POST /api/thirdparty/treasury/payout (Resource signature).
func (c *CregisCdkClient) CreatePayout(ctx context.Context, authorizationID string, req CreatePayoutRequest) (WCCIPCmdAuditTask, error) {
	return postData[WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/treasury/payout", c.resourceRequest(authorizationID, req))
}

// ListTransferOutOrders lists transfer-out orders.
// POST /api/thirdparty/treasury/transfer-out-orders (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListTransferOutOrders(ctx context.Context, authorizationID string, opts *PaginationQuery) (PaginatedResponse[ProjectUnitTransferOutOrder], error) {
	business := buildPaginationBusiness(opts)
	return postData[PaginatedResponse[ProjectUnitTransferOutOrder]](ctx, c, "/api/thirdparty/treasury/transfer-out-orders", c.resourceRequest(authorizationID, business))
}

// ListTransferInOrders lists transfer-in orders.
// POST /api/thirdparty/treasury/transfer-in-orders (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListTransferInOrders(ctx context.Context, authorizationID string, opts *PaginationQuery) (PaginatedResponse[ProjectUnitTransferInOrder], error) {
	business := buildPaginationBusiness(opts)
	return postData[PaginatedResponse[ProjectUnitTransferInOrder]](ctx, c, "/api/thirdparty/treasury/transfer-in-orders", c.resourceRequest(authorizationID, business))
}

// ============ Signature Task Methods ============

// SubmitTask submits a task approval or rejection.
// POST /api/thirdparty/treasury/submit-task/{taskId} (Resource signature).
func (c *CregisCdkClient) SubmitTask(ctx context.Context, authorizationID, taskID string, req SubmitTaskRequest) error {
	path := "/api/thirdparty/treasury/submit-task/" + taskID
	_, _, err := c.do(ctx, http.MethodPost, path, c.resourceRequest(authorizationID, req))
	return err
}

// ListTasks lists audit tasks.
// POST /api/thirdparty/treasury/tasks (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListTasks(ctx context.Context, authorizationID string, opts *TaskListQuery) (PaginatedResponse[WCCIPCmdAuditTask], error) {
	business := buildTaskListBusiness(opts)
	return postData[PaginatedResponse[WCCIPCmdAuditTask]](ctx, c, "/api/thirdparty/treasury/tasks", c.resourceRequest(authorizationID, business))
}

// GetTaskDetail returns task details. Unlike ListTasks it returns a plain
// array with no pagination envelope.
// POST /api/thirdparty/task/detail (Resource signature).
func (c *CregisCdkClient) GetTaskDetail(ctx context.Context, authorizationID string, query TaskDetailQuery) ([]WCCIPCmdAuditTask, error) {
	business := map[string]any{}
	if query.BusinessID != "" {
		business["businessId"] = query.BusinessID
	}
	if query.TaskType != "" {
		business["taskType"] = query.TaskType
	}
	return postData[[]WCCIPCmdAuditTask](ctx, c, "/api/thirdparty/task/detail", c.resourceRequest(authorizationID, business))
}

// ============ Transaction Methods ============

// ListActivities lists activity records.
// POST /api/thirdparty/treasury/activities (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListActivities(ctx context.Context, authorizationID string, opts *PaginationQuery) (PaginatedResponse[ProjectUnitActivity], error) {
	business := buildPaginationBusiness(opts)
	return postData[PaginatedResponse[ProjectUnitActivity]](ctx, c, "/api/thirdparty/treasury/activities", c.resourceRequest(authorizationID, business))
}

// ListFundRecords lists account-level fund records.
// POST /api/thirdparty/treasury/fund-records (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListFundRecords(ctx context.Context, authorizationID string, opts *PaginationQuery) (PaginatedResponse[ProjectUnitFundRecord], error) {
	business := buildPaginationBusiness(opts)
	return postData[PaginatedResponse[ProjectUnitFundRecord]](ctx, c, "/api/thirdparty/treasury/fund-records", c.resourceRequest(authorizationID, business))
}

// ListUnitFundRecords lists unit-level fund records.
// POST /api/thirdparty/treasury/unit-fund-records (Resource signature).
// opts may be nil.
func (c *CregisCdkClient) ListUnitFundRecords(ctx context.Context, authorizationID string, opts *PaginationQuery) (PaginatedResponse[ProjectUnitLedgerFundRecord], error) {
	business := buildPaginationBusiness(opts)
	return postData[PaginatedResponse[ProjectUnitLedgerFundRecord]](ctx, c, "/api/thirdparty/treasury/unit-fund-records", c.resourceRequest(authorizationID, business))
}

// ============ Helpers ============

// buildPaginationBusiness mirrors the Node SDK's buildQueryOptions: pageIndex
// is included whenever set (including 0), pageSize/sortFields when truthy, and
// queryList whenever provided.
func buildPaginationBusiness(opts *PaginationQuery) map[string]any {
	business := map[string]any{}
	if opts == nil {
		return business
	}
	if opts.PageIndex != nil {
		business["pageIndex"] = *opts.PageIndex
	}
	if opts.PageSize != nil && *opts.PageSize != 0 {
		business["pageSize"] = *opts.PageSize
	}
	if opts.SortFields != "" {
		business["sortFields"] = opts.SortFields
	}
	if opts.QueryList != nil {
		business["queryList"] = opts.QueryList
	}
	return business
}

// buildTaskListBusiness includes every task filter that was explicitly set.
func buildTaskListBusiness(opts *TaskListQuery) map[string]any {
	business := map[string]any{}
	if opts == nil {
		return business
	}
	if opts.PageNum != nil {
		business["pageNum"] = *opts.PageNum
	}
	if opts.PageSize != nil {
		business["pageSize"] = *opts.PageSize
	}
	if opts.BusinessID != "" {
		business["businessId"] = opts.BusinessID
	}
	if opts.TaskType != "" {
		business["taskType"] = opts.TaskType
	}
	if opts.TaskID != "" {
		business["taskId"] = opts.TaskID
	}
	if opts.State != "" {
		business["state"] = opts.State
	}
	return business
}

// Ptr returns a pointer to v (convenience for optional query fields such as
// PaginationQuery.PageIndex and TaskListQuery.PageNum).
func Ptr[T any](v T) *T {
	return &v
}
