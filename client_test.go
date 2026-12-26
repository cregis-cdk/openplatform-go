package openplatform

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordedRequest struct {
	Method   string
	Path     string
	Body     []byte
	Headers  http.Header
	Basic    map[string]any
	Business json.RawMessage
}

func (r recordedRequest) hasAuthorization() bool {
	if r.Basic == nil {
		return false
	}
	_, ok := r.Basic["authorizationId"]
	return ok
}

type testGateway struct {
	t         *testing.T
	server    *httptest.Server
	mu        sync.Mutex
	requests  []recordedRequest
	respondFn func(recordedRequest) (int, string)
}

func newTestGateway(t *testing.T, respond func(recordedRequest) (int, string)) *testGateway {
	t.Helper()
	if respond == nil {
		respond = func(recordedRequest) (int, string) {
			return http.StatusOK, `{"code":0,"message":"ok","data":{}}`
		}
	}
	g := &testGateway{t: t, respondFn: respond}
	g.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		wantHeaders := map[string]string{
			"User-Agent":     UserAgent,
			"X-SDK-Name":     SDKName,
			"X-SDK-Version":  SDKVersion,
			"X-SDK-Language": SDKLanguage,
			"Content-Type":   "application/json",
		}
		for name, want := range wantHeaders {
			if got := r.Header.Get(name); got != want {
				t.Errorf("header %s = %q, want %q", name, got, want)
			}
		}

		var env struct {
			Basic    map[string]any  `json:"basic"`
			Business json.RawMessage `json:"business"`
		}
		if err := json.Unmarshal(body, &env); err != nil {
			t.Errorf("request body is not a {basic,business} envelope: %v (%s)", err, body)
		} else {
			verifyGatewaySignature(t, env.Basic, env.Business)
		}

		rec := recordedRequest{
			Method:   r.Method,
			Path:     strings.TrimPrefix(r.URL.EscapedPath(), "/openplatform"),
			Body:     body,
			Headers:  r.Header.Clone(),
			Basic:    env.Basic,
			Business: env.Business,
		}
		g.mu.Lock()
		g.requests = append(g.requests, rec)
		respondFn := g.respondFn
		g.mu.Unlock()

		status, respBody := respondFn(rec)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, respBody)
	}))
	t.Cleanup(g.server.Close)
	return g
}

func verifyGatewaySignature(t *testing.T, basic map[string]any, business json.RawMessage) {
	t.Helper()
	if basic == nil {
		t.Errorf("missing basic block")
		return
	}
	if appID, _ := basic["appId"].(string); appID != testAppID {
		t.Errorf("basic.appId = %v, want %s", basic["appId"], testAppID)
	}
	sig, _ := basic["signature"].(string)
	nonce, _ := basic["nonce"].(string)
	if len(nonce) != 32 {
		t.Errorf("basic.nonce length = %d, want 32", len(nonce))
	}
	tsFloat, ok := basic["timestamp"].(float64)
	if !ok {
		t.Errorf("basic.timestamp missing or not a number: %v", basic["timestamp"])
		return
	}
	ts := int64(tsFloat)
	if diff := time.Now().Unix() - ts; diff < -60 || diff > 60 {
		t.Errorf("basic.timestamp %d is not current Unix seconds", ts)
	}
	if auth, hasAuth := basic["authorizationId"].(string); hasAuth {
		want := CalculateResourceSignature(testAppID, testAppSecret, auth, ts, nonce, business)
		if sig != want {
			t.Errorf("resource signature mismatch: got %s want %s (business=%s)", sig, want, business)
		}
	} else {
		want := CalculateBasicSignature(testAppID, testAppSecret, ts, nonce, business)
		if sig != want {
			t.Errorf("basic signature mismatch: got %s want %s (business=%s)", sig, want, business)
		}
	}
}

func (g *testGateway) newClient(t *testing.T, mutate ...func(*Config)) *CregisCdkClient {
	t.Helper()
	cfg := Config{
		BaseURL:   g.server.URL + "/openplatform/",
		AppID:     testAppID,
		AppSecret: testAppSecret,
	}
	for _, fn := range mutate {
		fn(&cfg)
	}
	client, err := NewCregisCdkClient(cfg)
	if err != nil {
		t.Fatalf("NewCregisCdkClient() error = %v", err)
	}
	return client
}

func (g *testGateway) lastRequest(t *testing.T) recordedRequest {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.requests) == 0 {
		t.Fatal("no request recorded")
	}
	return g.requests[len(g.requests)-1]
}

func (g *testGateway) requestCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.requests)
}

func jsonEqual(t *testing.T, got json.RawMessage, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("unmarshal got %s: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("unmarshal want %s: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("business JSON = %s, want %s", got, want)
	}
}

func okEnvelope(data string) string {
	return `{"code":0,"message":"ok","data":` + data + `}`
}

func okEnvelope200(data string) string {
	return `{"code":200,"message":"ok","data":` + data + `}`
}

const emptyPage = `{"records":[],"total":0,"current":1,"size":10}`

func TestNewClientValidation(t *testing.T) {
	valid := Config{BaseURL: "https://api.example.com", AppID: testAppID, AppSecret: testAppSecret}

	t.Run("valid", func(t *testing.T) {
		c, err := NewCregisCdkClient(valid)
		if err != nil {
			t.Fatalf("NewCregisCdkClient() error = %v", err)
		}
		if c == nil {
			t.Fatal("nil client")
		}
	})

	cases := []struct {
		name   string
		modify func(*Config)
		code   SDKErrorCode
	}{
		{"missing baseUrl", func(c *Config) { c.BaseURL = "" }, ErrCodeConfigMissingBaseURL},
		{"missing appId", func(c *Config) { c.AppID = "" }, ErrCodeConfigMissingAppID},
		{"invalid appId", func(c *Config) { c.AppID = "not-a-uuid" }, ErrCodeConfigInvalidAppID},
		{"missing appSecret", func(c *Config) { c.AppSecret = "" }, ErrCodeConfigMissingAppSecret},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.modify(&cfg)
			_, err := NewCregisCdkClient(cfg)
			sdkErr := assertSDKError(t, err, tc.code)
			if sdkErr.Retryable {
				t.Fatal("config errors should not be retryable")
			}
		})
	}
}

func TestClientDefaultsAndConfig(t *testing.T) {
	c := newTestClient(t, Config{})
	if c.timeout != 30*time.Second {
		t.Fatalf("default timeout = %v, want 30s", c.timeout)
	}
	if c.callbackTolerance != 5*time.Minute {
		t.Fatalf("default callback tolerance = %v, want 5m", c.callbackTolerance)
	}
	if c.baseURL != "http://127.0.0.1:1" {
		t.Fatalf("baseURL = %q", c.baseURL)
	}

	c2, err := NewCregisCdkClient(Config{
		BaseURL:                    "https://api.example.com/",
		AppID:                      testAppID,
		AppSecret:                  testAppSecret,
		Timeout:                    5 * time.Second,
		Debug:                      false,
		CallbackTimestampTolerance: 15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewCregisCdkClient() error = %v", err)
	}
	pub := c2.Config()
	if pub.BaseURL != "https://api.example.com/" || pub.AppID != testAppID || pub.Timeout != 5*time.Second || pub.Debug {
		t.Fatalf("Config() = %+v", pub)
	}
	if strings.Contains(fmt.Sprintf("%+v", pub), testAppSecret) {
		t.Fatal("PublicConfig must not expose the appSecret")
	}
	if c2.callbackTolerance != 15*time.Minute {
		t.Fatalf("callback tolerance = %v", c2.callbackTolerance)
	}
	if c2.endpoint("/api/x") != "https://api.example.com/api/x" {
		t.Fatalf("endpoint() = %q", c2.endpoint("/api/x"))
	}

	// Negative callback tolerance disables the replay window.
	c3, err := NewCregisCdkClient(Config{
		BaseURL:                    "https://api.example.com",
		AppID:                      testAppID,
		AppSecret:                  testAppSecret,
		CallbackTimestampTolerance: -1,
	})
	if err != nil {
		t.Fatalf("NewCregisCdkClient() error = %v", err)
	}
	if c3.callbackTolerance != 0 {
		t.Fatalf("disabled callback tolerance = %v, want 0", c3.callbackTolerance)
	}

	// HTTPClient injection is respected.
	custom := &http.Client{Timeout: 12 * time.Second}
	c4, err := NewCregisCdkClient(Config{
		BaseURL:    "https://api.example.com",
		AppID:      testAppID,
		AppSecret:  testAppSecret,
		HTTPClient: custom,
	})
	if err != nil {
		t.Fatalf("NewCregisCdkClient() error = %v", err)
	}
	if c4.httpClient != custom {
		t.Fatal("injected HTTPClient was not used")
	}
}

func TestAllEndpoints(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	paginated := emptyPage

	tests := []struct {
		name         string
		call         func(ctx context.Context, c *CregisCdkClient) error
		path         string
		wantAuth     bool
		responseData string // data field; empty means {}
		wantBusiness string
		noData       bool
	}{
		{
			name: "GetAuthorizationURL",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.GetAuthorizationURL(ctx, GetAuthorizationURLRequest{
					Permissions: []string{"read"}, State: "s", Callback: "cb", Token: "tk",
				})
				return err
			},
			path:         "/api/thirdparty/oauth/authorizeUrl",
			wantAuth:     false,
			responseData: `{"authorizeUrl":"https://auth","expiresIn":7200}`,
			wantBusiness: `{"permissions":["read"],"state":"s","callback":"cb","token":"tk"}`,
		},
		{
			name: "CreateTreasuryUnit",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.CreateTreasuryUnit(ctx, auth, CreateTreasuryUnitRequest{
					UnitName:       "U",
					BusinessScope:  BusinessScopeDedicatedAccount,
					Topology:       TopologyOrbit,
					CoinIDs:        []CoinInfo{{CoinID: "USDT", Network: "TRC20"}},
					PrimaryManager: []FundControl{{CoinID: "USDT"}},
					PayoutManager:  []FundControl{{CoinID: "USDT"}},
				})
				return err
			},
			path:         "/api/thirdparty/treasury/create",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"unitName":"U","businessScope":"DEDICATED_ACCOUNT","topology":"ORBIT","coinIds":[{"coinId":"USDT","network":"TRC20"}],"primaryManager":[{"coinId":"USDT"}],"payoutManager":[{"coinId":"USDT"}]}`,
		},
		{
			name: "CreateCustomUnit",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.CreateCustomUnit(ctx, auth, CreateCustomUnitRequest{
					UnitName: "C",
					CoinIDs:  []CoinInfo{{CoinID: "USDT", Network: "TRC20"}},
					FundControls: [][]FundControl{
						{{CoinID: "USDT"}},
					},
				})
				return err
			},
			path:         "/api/thirdparty/treasury/create-custom",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"unitName":"C","coinIds":[{"coinId":"USDT","network":"TRC20"}],"fundControls":[[{"coinId":"USDT"}]]}`,
		},
		{
			name: "ListTreasuryUnits",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListTreasuryUnits(ctx, auth, &ListTreasuryUnitsOptions{PageSize: 10, PageNum: 1, SortFields: "createTime_d"})
				return err
			},
			path:         "/api/thirdparty/treasury/list",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{"pageSize":10,"pageNum":1,"sortFields":"createTime_d"}`,
		},
		{
			name: "GetTreasuryUnitAddress",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.GetTreasuryUnitAddress(ctx, auth, GetUnitAddressRequest{UnitID: 1, AccountType: AccountTypePrimary})
				return err
			},
			path:         "/api/thirdparty/treasury/address",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{"unitId":1,"accountType":"PRIMARY"}`,
		},
		{
			name: "GetUnitAddressByAccount",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.GetUnitAddressByAccount(ctx, auth, 42, &GetUnitAddressRequest{AccountType: AccountTypePayout})
				return err
			},
			path:         "/api/thirdparty/treasury/address-by-account/42",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{"accountType":"PAYOUT"}`,
		},
		{
			name: "Pooling",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.Pooling(ctx, auth, PoolingRequest{
					UnitID: 1, FromAccountID: 2, Address: "0xabc", Amount: 100, CoinID: "USDT", Network: "TRC20",
				})
				return err
			},
			path:         "/api/thirdparty/treasury/pooling",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"unitId":1,"fromAccountId":2,"address":"0xabc","amount":100,"coinId":"USDT","network":"TRC20"}`,
		},
		{
			name: "ListUnitAccount",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListUnitAccount(ctx, auth, 7)
				return err
			},
			path:         "/api/thirdparty/treasury/list-unit-account/7",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{}`,
		},
		{
			name: "CreateUnitAddress",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.CreateUnitAddress(ctx, auth, CreateUnitAddressRequest{
					UnitID: 1, AccountType: AccountTypePayout, Network: "TRC20", CoinID: "USDT", Number: 3,
				})
				return err
			},
			path:         "/api/thirdparty/treasury/create-unit-address/1/PAYOUT/TRC20/USDT/3",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{}`,
		},
		{
			name: "CreateUnitAddressByAccount",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.CreateUnitAddressByAccount(ctx, auth, 5, 2)
				return err
			},
			path:         "/api/thirdparty/treasury/create-unit-address-by-account/5/2",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{}`,
		},
		{
			name: "RegisterMerchant",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.RegisterMerchant(ctx, MerchantRegisterRequest{LegalName: "Acme", AppID: testAppID})
				return err
			},
			path:         "/api/thirdparty/merchant/register",
			wantAuth:     false,
			responseData: `{}`,
			wantBusiness: `{"legalName":"Acme","appId":"` + testAppID + `"}`,
		},
		{
			name: "RegisterMerchantWithAuthorization",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.RegisterMerchantWithAuthorization(ctx, auth, MerchantRegisterRequest{LegalName: "Acme", AppID: testAppID})
				return err
			},
			path:         "/api/thirdparty/merchant/register",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"legalName":"Acme","appId":"` + testAppID + `"}`,
		},
		{
			name: "AddUser",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.AddUser(ctx, auth, AddUserRequest{Email: "u@b.com", Password: "pw"})
				return err
			},
			path:         "/api/thirdparty/user/add",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"email":"u@b.com","password":"pw"}`,
		},
		{
			name: "InitBoard",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.InitBoard(ctx, auth, InitBoardRequest{Guardians: []string{"g1"}, Threshold: 1})
				return err
			},
			path:         "/api/thirdparty/board/init",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"guardians":["g1"],"threshold":1}`,
		},
		{
			name: "UpdateBoard",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.UpdateBoard(ctx, auth, UpdateBoardRequest{Threshold: 2, BusinessID: "B-1", ValidUntilTime: 1440})
				return err
			},
			path:         "/api/thirdparty/board/update",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"threshold":2,"businessId":"B-1","validUntilTime":1440}`,
		},
		{
			name: "AddCoins",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.AddCoins(ctx, auth, AddUnitCoinsRequest{
					TreasuryUnitID: 1,
					CoinIDs:        []CoinInfo{{CoinID: "USDT", Network: "TRC20"}},
				})
				return err
			},
			path:         "/api/thirdparty/treasury/add-coins",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{"treasuryUnitId":1,"coinIds":[{"coinId":"USDT","network":"TRC20"}]}`,
		},
		{
			name: "UpdateFundControl",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.UpdateFundControl(ctx, auth, FundControlUpdateRequest{
					CusAccountID: 2, TreasuryUnitID: 1, BusinessID: "B-1",
					FundControls: []FundControl{{CoinID: "USDT"}},
				})
				return err
			},
			path:         "/api/thirdparty/treasury/fund-control-update",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"cusAccountId":2,"treasuryUnitId":1,"businessId":"B-1","fundControls":[{"coinId":"USDT"}]}`,
		},
		{
			name: "UpdateWhitelist",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.UpdateWhitelist(ctx, auth, WhitelistUpdateRequest{
					TreasuryUnitID: 1, CusAccountID: 2, BusinessID: "B-1",
				})
				return err
			},
			path:         "/api/thirdparty/treasury/whitelist-update",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"treasuryUnitId":1,"cusAccountId":2,"businessId":"B-1"}`,
		},
		{
			name: "CreatePayout",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.CreatePayout(ctx, auth, CreatePayoutRequest{
					PayTo:         []PayTo{{To: "0xabc", Amount: 100}},
					FromAccountID: 2,
					UnitID:        1,
					CoinID:        "USDT",
					Network:       "TRC20",
					FromAddress:   "0xsrc",
					OrderID:       "ORD-1",
					Operation:     PayoutOperationPayout,
					MerchantType:  MerchantTypeNonFinancialCorporate,
				})
				return err
			},
			path:         "/api/thirdparty/treasury/payout",
			wantAuth:     true,
			responseData: `{}`,
			wantBusiness: `{"payTo":[{"to":"0xabc","amount":100}],"fromAccountId":2,"unitId":1,"coinId":"USDT","network":"TRC20","fromAddress":"0xsrc","orderId":"ORD-1","operation":"payout","merchantType":"NON_FINANCIAL_CORPORATE"}`,
		},
		{
			name: "ListTransferOutOrders",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListTransferOutOrders(ctx, auth, &PaginationQuery{PageIndex: Ptr(0), PageSize: Ptr(10)})
				return err
			},
			path:         "/api/thirdparty/treasury/transfer-out-orders",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{"pageIndex":0,"pageSize":10}`,
		},
		{
			name: "ListTransferInOrders",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListTransferInOrders(ctx, auth, nil)
				return err
			},
			path:         "/api/thirdparty/treasury/transfer-in-orders",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{}`,
		},
		{
			name: "SubmitTask",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				return c.SubmitTask(ctx, auth, "task-1", SubmitTaskRequest{Confirmed: true})
			},
			path:         "/api/thirdparty/treasury/submit-task/task-1",
			wantAuth:     true,
			noData:       true,
			wantBusiness: `{"confirmed":true}`,
		},
		{
			name: "ListTasks",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListTasks(ctx, auth, &TaskListQuery{
					PageNum: Ptr(1), PageSize: Ptr(10), BusinessID: "B-1",
					TaskType: "orders", TaskID: "T-1", State: "AUDITING",
				})
				return err
			},
			path:         "/api/thirdparty/treasury/tasks",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{"pageNum":1,"pageSize":10,"businessId":"B-1","taskType":"orders","taskId":"T-1","state":"AUDITING"}`,
		},
		{
			name: "GetTaskDetail",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.GetTaskDetail(ctx, auth, TaskDetailQuery{BusinessID: "B-1", TaskType: "issues"})
				return err
			},
			path:         "/api/thirdparty/task/detail",
			wantAuth:     true,
			responseData: `[]`,
			wantBusiness: `{"businessId":"B-1","taskType":"issues"}`,
		},
		{
			name: "ListActivities",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListActivities(ctx, auth, nil)
				return err
			},
			path:         "/api/thirdparty/treasury/activities",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{}`,
		},
		{
			name: "ListFundRecords",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListFundRecords(ctx, auth, nil)
				return err
			},
			path:         "/api/thirdparty/treasury/fund-records",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{}`,
		},
		{
			name: "ListUnitFundRecords",
			call: func(ctx context.Context, c *CregisCdkClient) error {
				_, err := c.ListUnitFundRecords(ctx, auth, nil)
				return err
			},
			path:         "/api/thirdparty/treasury/unit-fund-records",
			wantAuth:     true,
			responseData: paginated,
			wantBusiness: `{}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := `{"code":0,"message":"ok"}`
			if !tc.noData {
				data := tc.responseData
				if data == "" {
					data = `{}`
				}
				resp = okEnvelope(data)
			}
			g := newTestGateway(t, func(recordedRequest) (int, string) {
				return http.StatusOK, resp
			})
			client := g.newClient(t)
			if err := tc.call(ctx, client); err != nil {
				t.Fatalf("%s() error = %v", tc.name, err)
			}
			rec := g.lastRequest(t)
			if rec.Path != tc.path {
				t.Fatalf("path = %q, want %q", rec.Path, tc.path)
			}
			if rec.hasAuthorization() != tc.wantAuth {
				t.Fatalf("authorizationId present = %v, want %v (basic=%v)", rec.hasAuthorization(), tc.wantAuth, rec.Basic)
			}
			if tc.wantAuth {
				if got := rec.Basic["authorizationId"]; got != auth {
					t.Fatalf("authorizationId = %v, want %s", got, auth)
				}
			}
			if tc.wantBusiness != "" {
				jsonEqual(t, rec.Business, tc.wantBusiness)
			}
			if g.requestCount() != 1 {
				t.Fatalf("request count = %d, want 1", g.requestCount())
			}
		})
	}
}

func TestRequestShapes(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	t.Run("getAuthorizationUrl omits redirectUri and unset fields", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(`{"authorizeUrl":"x","expiresIn":1}`)
		})
		c := g.newClient(t)
		_, err := c.GetAuthorizationURL(ctx, GetAuthorizationURLRequest{
			Permissions: []string{"read"},
			State:       "s",
			RedirectURI: "https://example.com/cb",
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		jsonEqual(t, g.lastRequest(t).Business, `{"permissions":["read"],"state":"s"}`)
	})

	t.Run("listTreasuryUnits nil options sends empty business", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(`[]`)
		})
		c := g.newClient(t)
		if _, err := c.ListTreasuryUnits(ctx, auth, nil); err != nil {
			t.Fatalf("error = %v", err)
		}
		jsonEqual(t, g.lastRequest(t).Business, `{}`)
	})

	t.Run("pagination query shape", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(emptyPage)
		})
		c := g.newClient(t)
		_, err := c.ListActivities(ctx, auth, &PaginationQuery{
			PageIndex:  Ptr(0),
			PageSize:   Ptr(20),
			SortFields: "createTime_d",
			QueryList:  []QueryCondition{{Key: "coinId", Value: "USDT", Oper: "=", Join: "and"}},
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		jsonEqual(t, g.lastRequest(t).Business,
			`{"pageIndex":0,"pageSize":20,"sortFields":"createTime_d","queryList":[{"key":"coinId","value":"USDT","oper":"=","join":"and"}]}`)
	})

	t.Run("listTasks nil options sends empty business", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(emptyPage)
		})
		c := g.newClient(t)
		if _, err := c.ListTasks(ctx, auth, nil); err != nil {
			t.Fatalf("error = %v", err)
		}
		jsonEqual(t, g.lastRequest(t).Business, `{}`)
	})

	t.Run("getUnitAddressByAccount nil request sends empty business", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(emptyPage)
		})
		c := g.newClient(t)
		if _, err := c.GetUnitAddressByAccount(ctx, auth, 42, nil); err != nil {
			t.Fatalf("error = %v", err)
		}
		rec := g.lastRequest(t)
		if rec.Path != "/api/thirdparty/treasury/address-by-account/42" {
			t.Fatalf("path = %q", rec.Path)
		}
		jsonEqual(t, rec.Business, `{}`)
	})

	t.Run("getUnitAddress includes balanceGt", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(emptyPage)
		})
		c := g.newClient(t)
		if _, err := c.GetTreasuryUnitAddress(ctx, auth, GetUnitAddressRequest{UnitID: 1, BalanceGt: "5000000000"}); err != nil {
			t.Fatalf("error = %v", err)
		}
		jsonEqual(t, g.lastRequest(t).Business, `{"unitId":1,"balanceGt":"5000000000"}`)
	})

	t.Run("createUnitAddress escapes path segments", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(`[]`)
		})
		c := g.newClient(t)
		_, err := c.CreateUnitAddress(ctx, auth, CreateUnitAddressRequest{
			UnitID: 1, AccountType: "PAYOUT", Network: "TRC 20", CoinID: "A/B", Number: 2,
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		rec := g.lastRequest(t)
		want := "/api/thirdparty/treasury/create-unit-address/1/PAYOUT/TRC%2020/A%2FB/2"
		if rec.Path != want {
			t.Fatalf("path = %q, want %q", rec.Path, want)
		}
	})

	t.Run("registerMerchantWithAuthorization empty authorization falls back to basic", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(`{}`)
		})
		c := g.newClient(t)
		if _, err := c.RegisterMerchantWithAuthorization(ctx, "", MerchantRegisterRequest{LegalName: "Acme", AppID: testAppID}); err != nil {
			t.Fatalf("error = %v", err)
		}
		if g.lastRequest(t).hasAuthorization() {
			t.Fatal("empty authorizationId should fall back to the Basic signature")
		}
	})
}

func TestResponseDecoding(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	g := newTestGateway(t, func(rec recordedRequest) (int, string) {
		switch rec.Path {
		case "/api/thirdparty/oauth/authorizeUrl":
			return 200, okEnvelope200(`{"authorizeUrl":"https://auth.example/x","expiresIn":7200}`)
		case "/api/thirdparty/treasury/list":
			return 200, okEnvelope(`[{"id":123,"ecode":"E1","projectId":9,"name":"U","coinIds":[{"coinId":"USDT","network":"TRC20"}],"accounts":[{"account_name":"PRIMARY","account_type":"PRIMARY"}],"status":"ACTIVATED","creationType":"THIRD_PARTY","developerId":"dev","remark":"r","createTime":"2026-01-01","updateTime":"2026-01-02"}]`)
		case "/api/thirdparty/treasury/address-by-account/42":
			return 200, okEnvelope(`{"records":[{"id":1,"ecode":"E1","vaultCode":"V","projectId":9,"address":"0xabc","vaultAccountId":"va","cusAccountId":42,"treasuryUnitId":7,"coinId":"USDT","network":"TRC20","series":"EVM","addressIndex":0,"isSmart":0,"isContract":1,"status":3,"accountType":"PAYOUT","available":1,"holdAmount":5,"holdFrozen":0,"riskLevel":"LOW","balance":"100","createTime":"t1","updateTime":"t2"}],"total":1,"current":1,"size":10,"pages":1}`)
		case "/api/thirdparty/treasury/payout":
			return 200, okEnvelope(`{"id":5,"taskId":"task-9","state":"AUDITING","businessId":"ORD-1","signers":["a","b"],"threshold":2,"total":2,"cmdBasic":{"x":1},"taskOperation":"PAYOUT","sponsored":true}`)
		default:
			return 200, `{"code":0,"message":"ok","data":{}}`
		}
	})
	client := g.newClient(t)

	urlRes, err := client.GetAuthorizationURL(ctx, GetAuthorizationURLRequest{Permissions: []string{"read"}, State: "s", Token: "t"})
	if err != nil {
		t.Fatalf("GetAuthorizationURL error = %v", err)
	}
	if urlRes.AuthorizeURL != "https://auth.example/x" || urlRes.ExpiresIn != 7200 {
		t.Fatalf("authorize url result = %+v", urlRes)
	}

	units, err := client.ListTreasuryUnits(ctx, auth, nil)
	if err != nil {
		t.Fatalf("ListTreasuryUnits error = %v", err)
	}
	if len(units) != 1 || units[0].ID != 123 || units[0].Name != "U" || units[0].ProjectID != 9 {
		t.Fatalf("units = %+v", units)
	}
	if len(units[0].CoinIDs) != 1 || units[0].CoinIDs[0].CoinID != "USDT" {
		t.Fatalf("coinIds = %+v", units[0].CoinIDs)
	}
	if len(units[0].Accounts) != 1 || units[0].Accounts[0].AccountName != "PRIMARY" || units[0].Accounts[0].AccountType != "PRIMARY" {
		t.Fatalf("accounts = %+v", units[0].Accounts)
	}

	page, err := client.GetUnitAddressByAccount(ctx, auth, 42, nil)
	if err != nil {
		t.Fatalf("GetUnitAddressByAccount error = %v", err)
	}
	if page.Total != 1 || page.Current != 1 || page.Size != 10 || page.Pages != 1 {
		t.Fatalf("page meta = %+v", page)
	}
	if len(page.Records) != 1 {
		t.Fatalf("records = %+v", page.Records)
	}
	addr := page.Records[0]
	if addr.Address != "0xabc" || addr.VaultAccountID != "va" || addr.HoldAmount != 5 || addr.Status != 3 || addr.Balance != "100" || addr.Series != "EVM" {
		t.Fatalf("address = %+v", addr)
	}

	task, err := client.CreatePayout(ctx, auth, CreatePayoutRequest{
		PayTo: []PayTo{{To: "0xabc", Amount: 1}}, FromAccountID: 2, UnitID: 1,
		CoinID: "USDT", Network: "TRC20", FromAddress: "0xsrc", OrderID: "ORD-1",
		MerchantType: MerchantTypeNonFinancialCorporate,
	})
	if err != nil {
		t.Fatalf("CreatePayout error = %v", err)
	}
	if task.ID != 5 || task.TaskID != "task-9" || task.State != "AUDITING" || task.Threshold != 2 || len(task.Signers) != 2 {
		t.Fatalf("task = %+v", task)
	}
	if !task.Sponsored {
		t.Fatal("sponsored = false")
	}
	cmdBasic, ok := task.CmdBasic.(map[string]any)
	if !ok || cmdBasic["x"] != float64(1) {
		t.Fatalf("cmdBasic = %#v", task.CmdBasic)
	}
}

func TestResponseErrors(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	type apiErrCase struct {
		name        string
		status      int
		body        string
		wantCode    SDKErrorCode
		wantMessage string
		wantAPI     int
		wantTrace   string
		wantHTTP    int
		retryable   bool
	}
	cases := []apiErrCase{
		{
			name: "HTTP 400 with API code", status: 400,
			body:     `{"code":40001,"message":"missing unitId","traceId":"trace-9"}`,
			wantCode: ErrCodeValidationMissingRequired, wantMessage: "Missing required parameter: missing unitId",
			wantAPI: 40001, wantTrace: "trace-9", wantHTTP: 400, retryable: false,
		},
		{
			name: "HTTP 200 with custody error", status: 200,
			body:     `{"code":400030,"message":"BOARD_NOT_EXIST","traceId":"trace-c"}`,
			wantCode: ErrCodeCustodyStateError, wantMessage: "Custody error [400030] BOARD_NOT_EXIST",
			wantAPI: 400030, wantTrace: "trace-c", wantHTTP: 200, retryable: false,
		},
		{
			name: "HTTP 500 plain text", status: 500,
			body:     `Internal Server Error`,
			wantCode: ErrCodeAPIServerError, wantMessage: "Internal server error",
			wantHTTP: 500, retryable: true,
		},
		{
			name: "HTTP 503 JSON without code", status: 503,
			body:     `{"error":"down"}`,
			wantCode: ErrCodeAPIServerError, wantMessage: "Service unavailable",
			wantHTTP: 503, retryable: true,
		},
		{
			name: "HTTP 404 JSON without code", status: 404,
			body:     `{"error":"nope"}`,
			wantCode: ErrCodeAPIError, wantMessage: "Not found",
			wantHTTP: 404, retryable: false,
		},
		{
			name: "HTTP 429 without code mirrors Node retryable=false", status: 429,
			body:     `{"error":"slow down"}`,
			wantCode: ErrCodeAPIError, wantMessage: "Rate limit exceeded",
			wantHTTP: 429, retryable: false,
		},
		{
			name: "HTTP 502 with gateway body code", status: 502,
			body:     `{"code":50001,"message":"boom","traceId":"t"}`,
			wantCode: ErrCodeAPIServerError, wantMessage: "Server error: boom",
			wantAPI: 50001, wantTrace: "t", wantHTTP: 502, retryable: true,
		},
		{
			name: "HTTP 500 with custody infra code (custody retryable flag wins)", status: 500,
			body:     `{"code":400441,"message":"ADDRESS_BALANCE_CHECK_FAILED"}`,
			wantCode: ErrCodeCustodyBusinessError, wantMessage: "Custody error [400441] ADDRESS_BALANCE_CHECK_FAILED",
			wantAPI: 400441, wantHTTP: 500, retryable: true,
		},
		{
			name: "HTTP 400 with 40002", status: 400,
			body:     `{"code":40002,"message":"bad format"}`,
			wantCode: ErrCodeValidationInvalidFormat, wantMessage: "Invalid parameter format: bad format",
			wantAPI: 40002, wantHTTP: 400, retryable: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestGateway(t, func(recordedRequest) (int, string) {
				return tc.status, tc.body
			})
			client := g.newClient(t)
			_, err := client.ListTreasuryUnits(ctx, auth, nil)
			sdkErr := assertSDKError(t, err, tc.wantCode)
			if sdkErr.Message != tc.wantMessage && !strings.Contains(sdkErr.Message, tc.wantMessage) {
				t.Fatalf("Message = %q, want %q", sdkErr.Message, tc.wantMessage)
			}
			if sdkErr.APICode != tc.wantAPI {
				t.Fatalf("APICode = %d, want %d", sdkErr.APICode, tc.wantAPI)
			}
			if sdkErr.TraceID != tc.wantTrace {
				t.Fatalf("TraceID = %q, want %q", sdkErr.TraceID, tc.wantTrace)
			}
			if sdkErr.HTTPStatus != tc.wantHTTP {
				t.Fatalf("HTTPStatus = %d, want %d", sdkErr.HTTPStatus, tc.wantHTTP)
			}
			if sdkErr.Retryable != tc.retryable {
				t.Fatalf("Retryable = %v, want %v", sdkErr.Retryable, tc.retryable)
			}
		})
	}
}

func TestResponseInvalidPayloads(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	t.Run("malformed JSON on 200", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, `not-json`
		})
		client := g.newClient(t)
		_, err := client.ListTreasuryUnits(ctx, auth, nil)
		assertSDKError(t, err, ErrCodeAPIError)
	})

	t.Run("missing code on 200", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, `{"message":"ok","data":{}}`
		})
		client := g.newClient(t)
		_, err := client.ListTreasuryUnits(ctx, auth, nil)
		sdkErr := assertSDKError(t, err, ErrCodeAPIError)
		if !strings.Contains(sdkErr.Message, "missing code") {
			t.Fatalf("Message = %q", sdkErr.Message)
		}
	})

	t.Run("data decode error", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			return 200, okEnvelope(`"not-an-array"`)
		})
		client := g.newClient(t)
		_, err := client.ListTreasuryUnits(ctx, auth, nil)
		sdkErr := assertSDKError(t, err, ErrCodeAPIError)
		if !strings.Contains(sdkErr.Message, "Failed to decode API response") {
			t.Fatalf("Message = %q", sdkErr.Message)
		}
	})
}

func TestNetworkErrors(t *testing.T) {
	ctx := context.Background()
	auth := testAuthID

	t.Run("connection refused", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		url := ts.URL
		ts.Close()
		client, err := NewCregisCdkClient(Config{BaseURL: url, AppID: testAppID, AppSecret: testAppSecret})
		if err != nil {
			t.Fatalf("NewCregisCdkClient() error = %v", err)
		}
		_, err = client.ListTreasuryUnits(ctx, auth, nil)
		sdkErr := assertSDKError(t, err, ErrCodeHTTPNetworkError)
		if sdkErr.HTTPStatus != 0 {
			t.Fatalf("HTTPStatus = %d, want 0", sdkErr.HTTPStatus)
		}
		if !sdkErr.Retryable {
			t.Fatal("network error should be retryable")
		}
		if !strings.HasPrefix(sdkErr.Message, "Network error") {
			t.Fatalf("Message = %q", sdkErr.Message)
		}
		if sdkErr.Cause == nil {
			t.Fatal("Cause should be set")
		}
	})

	t.Run("request timeout", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			time.Sleep(150 * time.Millisecond)
			return 200, okEnvelope(`[]`)
		})
		client := g.newClient(t, func(cfg *Config) {
			cfg.Timeout = 40 * time.Millisecond
		})
		_, err := client.ListTreasuryUnits(ctx, auth, nil)
		sdkErr := assertSDKError(t, err, ErrCodeHTTPTimeout)
		if sdkErr.Message != "Request timeout" {
			t.Fatalf("Message = %q", sdkErr.Message)
		}
		if sdkErr.HTTPStatus != 0 {
			t.Fatalf("HTTPStatus = %d, want 0", sdkErr.HTTPStatus)
		}
		if !sdkErr.Retryable {
			t.Fatal("timeout should be retryable")
		}
	})

	t.Run("context cancellation is not a timeout", func(t *testing.T) {
		g := newTestGateway(t, func(recordedRequest) (int, string) {
			time.Sleep(150 * time.Millisecond)
			return 200, okEnvelope(`[]`)
		})
		client := g.newClient(t)
		cctx, cancel := context.WithCancel(ctx)
		cancel()
		_, err := client.ListTreasuryUnits(cctx, auth, nil)
		sdkErr := assertSDKError(t, err, ErrCodeHTTPNetworkError)
		if sdkErr.HTTPStatus != 0 {
			t.Fatalf("HTTPStatus = %d", sdkErr.HTTPStatus)
		}
	})
}

func TestDecodePartialPageAndUnwrap200(t *testing.T) {
	// code 200 is also a success code (mirroring the Node SDK).
	ctx := context.Background()
	g := newTestGateway(t, func(recordedRequest) (int, string) {
		return 200, okEnvelope200(`{"records":[],"total":0,"current":1,"size":10}`)
	})
	client := g.newClient(t)
	page, err := client.ListFundRecords(ctx, testAuthID, &PaginationQuery{PageIndex: Ptr(0)})
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if page.Total != 0 || page.Current != 1 {
		t.Fatalf("page = %+v", page)
	}
}
