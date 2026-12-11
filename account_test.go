package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func TestAccountTwoFactorLogin(t *testing.T) {
	for _, flag := range []string{"require_2fa", "require_verification"} {
		for _, code := range []string{"123456", "backup-code"} {
			t.Run(flag+"/"+code, func(t *testing.T) {
				app := NewApp()
				const salt = "login-test"
				sum := sha256.Sum256([]byte(salt + "0"))
				attempts := 0
				app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
					switch request.URL.Path {
					case "/api/captcha/altcha/challenge":
						return testRawJSONResponse(request, fmt.Sprintf(`{"algorithm":"SHA-256","challenge":"%s","maxnumber":1,"salt":"%s","signature":"signature"}`, hex.EncodeToString(sum[:]), salt)), nil
					case "/api/user/login":
						return testDashboardResponse(request, map[string]any{flag: true, "flow_token": "pending-login", "methods": []map[string]any{{"method": "2fa", "available": true}}}), nil
					case "/api/user/login/2fa":
						var payload map[string]string
						if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
							t.Fatal(err)
						}
						if request.Method != http.MethodPost || payload["flow_token"] != "pending-login" || request.Header.Get("Authorization") != "" {
							t.Fatal("invalid verification request")
						}
						attempts++
						if attempts == 1 {
							return testRawJSONResponse(request, `{"success":false,"message":"验证码错误"}`), nil
						}
						if payload["code"] != code {
							t.Fatalf("unexpected code: %q", payload["code"])
						}
						return testDashboardResponse(request, map[string]any{"access_token": "verified-session", "access_expires_at": time.Now().Add(time.Hour).Unix(), "user": map[string]string{"username": "顶级牛马"}}), nil
					default:
						t.Fatalf("unexpected request: %s", request.URL.Path)
						return nil, nil
					}
				})}
				result, err := app.LoginAccount(AccountLoginRequest{Username: "顶级牛马", Password: "fixture-password"})
				if err != nil || !result.RequiresTwoFactor || result.SignedIn || result.FlowToken != "pending-login" || app.account.AccessToken != "" {
					t.Fatalf("challenge not recognized: %#v, %v", result, err)
				}
				if _, err := app.VerifyAccountTwoFactor(AccountTwoFactorRequest{FlowToken: result.FlowToken, Code: "invalid"}); err == nil || app.account.AccessToken != "" {
					t.Fatal("invalid code must not establish a session")
				}
				result, err = app.VerifyAccountTwoFactor(AccountTwoFactorRequest{FlowToken: result.FlowToken, Code: " " + code + " "})
				if err != nil || !result.SignedIn || result.RequiresTwoFactor || result.Username != "顶级牛马" || app.account.AccessToken != "verified-session" || result.ExpiresAt.IsZero() {
					t.Fatalf("verification failed: %#v, %v", result, err)
				}
			})
		}
	}
}

func TestAccountVerificationRejectsInvalidChallenges(t *testing.T) {
	for _, raw := range []string{
		`{"success":true,"data":{"require_verification":true}}`,
		`{"success":true,"data":{"require_2fa":true}}`,
		`{"success":true,"data":{"require_verification":true,"flow_token":"pending","methods":[{"method":"passkey","available":true}]}}`,
		`{"success":true,"data":{"require_verification":true,"flow_token":"pending","methods":[{"method":"2fa","available":false}]}}`,
	} {
		app := NewApp()
		if _, err := app.consumeLoginResponse([]byte(raw), "alice"); err == nil || app.account.AccessToken != "" {
			t.Fatalf("invalid challenge accepted: %s", raw)
		}
	}
}

func TestFilterModelsForClient(t *testing.T) {
	models := []Model{
		{ID: "gpt-5.6-sol"},
		{ID: "gpt-image-2"},
		{ID: "gpt-image-2.5-sunburst"},
		{ID: "claude-sonnet-4-5"},
		{ID: "gemini-2.5-pro"},
		{ID: "grok-4"},
		{ID: "gpt-5.6-sol"},
	}
	cases := map[string][]string{
		"claude":   {"claude-sonnet-4-5"},
		"codex":    {"gpt-5.6-sol"},
		"gemini":   {"gemini-2.5-pro"},
		"grok":     {"grok-4"},
		"opencode": {"claude-sonnet-4-5", "gemini-2.5-pro", "gpt-5.6-sol", "gpt-image-2", "gpt-image-2.5-sunburst", "grok-4"},
		"openclaw": {"claude-sonnet-4-5", "gemini-2.5-pro", "gpt-5.6-sol", "gpt-image-2", "gpt-image-2.5-sunburst", "grok-4"},
		"hermes":   {"claude-sonnet-4-5", "gemini-2.5-pro", "gpt-5.6-sol", "gpt-image-2", "gpt-image-2.5-sunburst", "grok-4"},
	}
	for clientID, expected := range cases {
		filtered := filterModelsForClient(clientID, models)
		if len(filtered) != len(expected) {
			t.Fatalf("%s: got %#v, want %#v", clientID, filtered, expected)
		}
		for index, model := range filtered {
			if model.ID != expected[index] {
				t.Fatalf("%s: model %d = %q, want %q", clientID, index, model.ID, expected[index])
			}
		}
	}
}

func TestDecodeDashboardModelsSupportsNameLists(t *testing.T) {
	models, err := decodeDashboardModels(json.RawMessage(`["gpt-5.6-sol","claude-sonnet-4-5","gpt-5.6-sol"]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0].ID != "claude-sonnet-4-5" || models[1].ID != "gpt-5.6-sol" {
		t.Fatalf("unexpected models: %#v", models)
	}
}

func TestSolveAltchaChallengeProducesExpectedPayload(t *testing.T) {
	const salt = "test-salt?expires=9999999999"
	const number = 42
	sum := sha256.Sum256([]byte(salt + "42"))
	challenge := altchaChallenge{
		Algorithm: "SHA-256",
		Challenge: hex.EncodeToString(sum[:]),
		MaxNumber: 100,
		Salt:      salt,
		Signature: "signature",
	}
	encoded, err := solveAltchaChallenge(challenge)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	payload := altchaPayload{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Number != number || payload.Salt != salt || payload.Challenge != challenge.Challenge || payload.Signature != challenge.Signature {
		t.Fatalf("unexpected payload: %#v", payload)
	}
}

func TestRefreshAccountStateLoadsUsernameAndFormatsBalance(t *testing.T) {
	app := NewApp()
	app.account = dashboardSession{
		AccessToken: "dashboard-session",
		Username:    "before-refresh",
		ExpiresAt:   time.Now().Add(time.Hour),
	}
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Header.Get("Authorization") != "Bearer dashboard-session" && request.URL.Path == "/api/user/self" {
			t.Fatalf("missing dashboard authorization: %q", request.Header.Get("Authorization"))
		}
		var body string
		switch request.URL.Path {
		case "/api/user/self":
			body = `{"success":true,"data":{"username":"alice","quota":1250000}}`
		case "/api/status":
			if request.Header.Get("Authorization") != "" {
				t.Fatalf("public status request leaked authorization: %q", request.Header.Get("Authorization"))
			}
			body = `{"success":true,"data":{"quota_per_unit":500000,"quota_display_type":"CNY","usd_exchange_rate":7.3}}`
		default:
			t.Fatalf("unexpected dashboard request: %s", request.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    request,
		}, nil
	})}

	state, err := app.RefreshAccountState()
	if err != nil {
		t.Fatal(err)
	}
	if state.Username != "alice" || state.Quota != 1250000 || state.Balance != "¥18.25" {
		t.Fatalf("unexpected account state: %#v", state)
	}
}

func TestGetAccountToolOptionsRenewsExpiredSavedSession(t *testing.T) {
	keyring.MockInit()
	app := NewApp()
	if err := app.SaveAccountLogin(SavedAccountLogin{Username: "alice", Password: "saved-password"}); err != nil {
		t.Fatal(err)
	}
	app.account = dashboardSession{AccessToken: "expired-session", ExpiresAt: time.Now().Add(-time.Minute)}
	client, loginCalls := testSavedAccountRenewalClient(t, false)
	app.client = client

	options, err := app.GetAccountToolOptions("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Groups) != 1 || options.Groups[0].Name != "gpt" {
		t.Fatalf("unexpected options: %#v", options)
	}
	if *loginCalls != 1 {
		t.Fatalf("renewal login calls = %d, want 1", *loginCalls)
	}
	state := app.GetAccountState()
	if !state.SignedIn || state.Username != "alice" {
		t.Fatalf("renewed account state = %#v", state)
	}
}

func TestGetAccountToolOptionsRenewsAfterDashboardUnauthorized(t *testing.T) {
	keyring.MockInit()
	app := NewApp()
	if err := app.SaveAccountLogin(SavedAccountLogin{Username: "alice", Password: "saved-password"}); err != nil {
		t.Fatal(err)
	}
	app.account = dashboardSession{AccessToken: "stale-session", ExpiresAt: time.Now().Add(time.Hour)}
	client, loginCalls := testSavedAccountRenewalClient(t, true)
	app.client = client

	options, err := app.GetAccountToolOptions("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Groups) != 1 || options.Groups[0].Name != "gpt" {
		t.Fatalf("unexpected options after renewal: %#v", options)
	}
	if *loginCalls != 1 {
		t.Fatalf("renewal login calls = %d, want 1", *loginCalls)
	}
}

func TestLogoutAccountDoesNotAutoRenewSavedSession(t *testing.T) {
	keyring.MockInit()
	app := NewApp()
	if err := app.SaveAccountLogin(SavedAccountLogin{Username: "alice", Password: "saved-password"}); err != nil {
		t.Fatal(err)
	}
	app.account = dashboardSession{AccessToken: "active-session", ExpiresAt: time.Now().Add(time.Hour)}
	app.LogoutAccount()

	if _, err := app.accountAccessToken(); err == nil || !strings.Contains(err.Error(), "已退出") {
		t.Fatalf("account access after logout error = %v", err)
	}
}

func testSavedAccountRenewalClient(t *testing.T, rejectFirstGroupsRequest bool) (*http.Client, *int) {
	t.Helper()
	loginCalls := 0
	groupCalls := 0
	const salt = "saved-account-renewal"
	sum := sha256.Sum256([]byte(salt + "0"))
	return &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/captcha/altcha/challenge":
			return testRawJSONResponse(request, fmt.Sprintf(`{"algorithm":"SHA-256","challenge":"%s","maxnumber":1,"salt":"%s","signature":"signature"}`, hex.EncodeToString(sum[:]), salt)), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/user/login":
			var payload map[string]string
			if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
				return nil, err
			}
			if payload["username"] != "alice" || payload["password"] != "saved-password" || payload["altcha"] == "" {
				return nil, fmt.Errorf("unexpected renewal login payload")
			}
			loginCalls++
			return testDashboardResponse(request, map[string]any{
				"access_token":      "renewed-session",
				"access_expires_at": time.Now().Add(time.Hour).Unix(),
				"user":              map[string]string{"username": "alice"},
			}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/self/groups":
			groupCalls++
			if rejectFirstGroupsRequest && groupCalls == 1 {
				if request.Header.Get("Authorization") != "Bearer stale-session" {
					return nil, fmt.Errorf("first group request used %q", request.Header.Get("Authorization"))
				}
				return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader(`{"success":false,"message":"unauthorized"}`)), Header: make(http.Header), Request: request}, nil
			}
			if request.Header.Get("Authorization") != "Bearer renewed-session" {
				return nil, fmt.Errorf("group request used %q", request.Header.Get("Authorization"))
			}
			return testDashboardResponse(request, map[string]any{"gpt": map[string]any{"desc": "GPT", "ratio": 1}}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/models":
			if request.Header.Get("Authorization") != "Bearer renewed-session" {
				return nil, fmt.Errorf("model request used %q", request.Header.Get("Authorization"))
			}
			return testDashboardResponse(request, []string{"gpt-5.6-terra"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/token/":
			if request.Header.Get("Authorization") != "Bearer renewed-session" {
				return nil, fmt.Errorf("token request used %q", request.Header.Get("Authorization"))
			}
			return testDashboardResponse(request, map[string]any{"page": 1, "page_size": 100, "total": 0, "items": []dashboardToken{}}), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.String())
		}
	})}, &loginCalls
}

func TestFormatAccountBalanceSupportsTokenDisplay(t *testing.T) {
	if got := formatAccountBalance(1250000, dashboardAccountStatus{QuotaDisplayType: "TOKENS"}); got != "1,250,000 额度" {
		t.Fatalf("balance = %q", got)
	}
}

func TestFetchAccountTokensPaginates(t *testing.T) {
	app := NewApp()
	var requestedPages []string
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/api/token/" {
			return nil, fmt.Errorf("unexpected path: %s", request.URL.Path)
		}
		page := request.URL.Query().Get("p")
		requestedPages = append(requestedPages, page)
		items := make([]dashboardToken, 0, 100)
		if page == "1" {
			for id := 1000; id > 900; id-- {
				items = append(items, dashboardToken{ID: id, Name: fmt.Sprintf("key-%d", id)})
			}
		} else if page == "2" {
			items = append(items, dashboardToken{ID: 900, Name: "key-900"})
		} else {
			return nil, fmt.Errorf("unexpected page: %s", page)
		}
		return testDashboardResponse(request, map[string]any{
			"page":      page,
			"page_size": 100,
			"total":     101,
			"items":     items,
		}), nil
	})}

	tokens, err := app.fetchAccountTokens("dashboard-session")
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 101 || tokens[len(tokens)-1].ID != 900 {
		t.Fatalf("unexpected paginated tokens: len=%d last=%#v", len(tokens), tokens[len(tokens)-1])
	}
	if strings.Join(requestedPages, ",") != "1,2" {
		t.Fatalf("requested pages = %v, want [1 2]", requestedPages)
	}
}

func TestFetchAccountTokenKeysSplitsBatches(t *testing.T) {
	app := NewApp()
	var batchSizes []int
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/api/token/batch/keys" {
			return nil, fmt.Errorf("unexpected path: %s", request.URL.Path)
		}
		var payload struct {
			IDs []int `json:"ids"`
		}
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			return nil, err
		}
		batchSizes = append(batchSizes, len(payload.IDs))
		keys := make(map[string]string, len(payload.IDs))
		for _, id := range payload.IDs {
			keys[fmt.Sprint(id)] = fmt.Sprintf("secret-%d", id)
		}
		return testDashboardResponse(request, map[string]any{"keys": keys}), nil
	})}

	ids := make([]int, 205)
	for index := range ids {
		ids[index] = index + 1
	}
	keys, err := app.fetchAccountTokenKeys("dashboard-session", ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != len(ids) || keys[1] != "secret-1" || keys[205] != "secret-205" {
		t.Fatalf("unexpected keys: len=%d first=%q last=%q", len(keys), keys[1], keys[205])
	}
	if fmt.Sprint(batchSizes) != "[100 100 5]" {
		t.Fatalf("batch sizes = %v, want [100 100 5]", batchSizes)
	}
}

func TestCreateToolKeyAcceptsSuccessfulResponseWithoutID(t *testing.T) {
	app := NewApp()
	app.account = dashboardSession{AccessToken: "dashboard-session", ExpiresAt: time.Now().Add(time.Hour)}
	var createPayload map[string]any
	var listCalls int
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/self/groups":
			return testDashboardResponse(request, map[string]any{"gpt": map[string]any{"desc": "GPT", "ratio": 1}}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/models":
			return testDashboardResponse(request, []string{"gpt-5.6-terra"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/token/":
			listCalls++
			items := []dashboardToken(nil)
			if listCalls > 1 {
				items = []dashboardToken{{ID: 321, Name: automaticToolKeyName, Status: 1, ExpiredTime: -1, UnlimitedQuota: true, CreatedTime: time.Now().Unix()}}
			}
			return testDashboardResponse(request, map[string]any{"page": 1, "page_size": 100, "total": len(items), "items": items}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/":
			if err := json.NewDecoder(request.Body).Decode(&createPayload); err != nil {
				return nil, err
			}
			return testDashboardResponse(request, nil), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/321/key":
			return testDashboardResponse(request, map[string]string{"key": "secret-created"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/v1/models":
			return testRawJSONResponse(request, `{"data":[{"id":"gpt-5.6-terra"}]}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.String())
		}
	})}

	result, err := app.CreateToolKey(ToolKeyRequest{ClientID: "codex", Group: "gpt"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != automaticToolKeyName || result.Existing || result.ProvisionID == "" {
		t.Fatalf("unexpected created result: %#v", result)
	}
	if result.GroupDescription != "GPT" {
		t.Fatalf("group description = %q, want GPT", result.GroupDescription)
	}
	if createPayload["name"] != automaticToolKeyName {
		t.Fatalf("create name = %#v, want %q", createPayload["name"], automaticToolKeyName)
	}
	if enabled, ok := createPayload["model_limits_enabled"].(bool); !ok || enabled || createPayload["model_limits"] != "" {
		t.Fatalf("create payload should leave model limits unrestricted: %#v", createPayload)
	}
	if listCalls != 2 {
		t.Fatalf("token list calls = %d, want before/after", listCalls)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "secret-created") {
		t.Fatalf("created key leaked through result: %s", encoded)
	}
	app.provisionMu.Lock()
	provision := app.provisions[result.ProvisionID]
	app.provisionMu.Unlock()
	if provision.Key != "secret-created" {
		t.Fatalf("provision did not retain key in memory")
	}
}

func TestCreateToolKeyRecoversWhenCreateResponseReportsFailureAfterCommit(t *testing.T) {
	app := NewApp()
	app.account = dashboardSession{AccessToken: "dashboard-session", ExpiresAt: time.Now().Add(time.Hour)}
	var listCalls int
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/self/groups":
			return testDashboardResponse(request, map[string]any{"gpt": map[string]any{"desc": "GPT", "ratio": 1}}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/models":
			return testDashboardResponse(request, []string{"gpt-5.6-terra"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/token/":
			listCalls++
			items := []dashboardToken(nil)
			if listCalls > 1 {
				items = []dashboardToken{{ID: 654, Name: automaticToolKeyName, Status: 1, ExpiredTime: -1, UnlimitedQuota: true, CreatedTime: time.Now().Unix()}}
			}
			return testDashboardResponse(request, map[string]any{"page": 1, "page_size": 100, "total": len(items), "items": items}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/":
			return testDashboardResponse(request, map[string]any{"message": "网关超时"}), fmt.Errorf("simulated timeout after commit")
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/654/key":
			return testDashboardResponse(request, map[string]string{"key": "secret-recovered"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/v1/models":
			return testRawJSONResponse(request, `{"data":[{"id":"gpt-5.6-terra"}]}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.String())
		}
	})}

	result, err := app.CreateToolKey(ToolKeyRequest{ClientID: "codex", Group: "gpt"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ProvisionID == "" || result.Name != automaticToolKeyName {
		t.Fatalf("unexpected recovered result: %#v", result)
	}
	app.provisionMu.Lock()
	provision := app.provisions[result.ProvisionID]
	app.provisionMu.Unlock()
	if provision.Key != "secret-recovered" {
		t.Fatalf("recovered key was not retained: %q", provision.Key)
	}
}

func TestGetAccountToolOptionsRecommendsExistingKeyWithoutLeakingIt(t *testing.T) {
	app := NewApp()
	app.account = dashboardSession{AccessToken: "dashboard-session", ExpiresAt: time.Now().Add(time.Hour)}
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/self/groups":
			return testDashboardResponse(request, map[string]any{"gpt": map[string]any{"desc": "GPT", "ratio": 1}}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/models":
			return testDashboardResponse(request, []string{"gpt-5.6-terra"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/token/":
			return testDashboardResponse(request, map[string]any{
				"page": 1, "page_size": 100, "total": 1,
				"items": []dashboardToken{{ID: 88, Name: "工作 Key", Status: 1, ExpiredTime: -1, UnlimitedQuota: true, Group: "gpt"}},
			}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/batch/keys":
			return testDashboardResponse(request, map[string]any{"keys": map[string]string{"88": "secret-existing"}}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/v1/models":
			return testRawJSONResponse(request, `{"data":[{"id":"gpt-5.6-terra"}]}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.String())
		}
	})}

	options, err := app.GetAccountToolOptions("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(options.ExistingKeys) != 1 || options.ExistingKeys[0].Name != "工作 Key" || options.ExistingKeys[0].GroupDescription != "GPT" || !options.ExistingKeys[0].Existing {
		t.Fatalf("unexpected existing key recommendation: %#v", options.ExistingKeys)
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "secret-existing") {
		t.Fatalf("existing key leaked through options: %s", encoded)
	}
}

func TestCodexOptionsHideImageGroupsAndCreateAutoKey(t *testing.T) {
	app := NewApp()
	app.account = dashboardSession{AccessToken: "dashboard-session", ExpiresAt: time.Now().Add(time.Hour)}
	var createPayload map[string]any
	app.client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/self/groups":
			return testDashboardResponse(request, map[string]any{
				"auto":            map[string]any{"desc": "自动选择可用线路", "ratio": 1},
				"aaa-gpt":         map[string]any{"desc": "GPT 对话", "ratio": 1},
				"gpt-image-2生图专用": map[string]any{"desc": "生图专用", "ratio": 0.01},
				"image-only":      map[string]any{"desc": "图片模型", "ratio": 1},
			}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/user/models":
			group := request.URL.Query().Get("group")
			if group == "gpt-image-2生图专用" {
				t.Fatal("Codex should skip the image group before fetching models")
			}
			if group == "image-only" {
				return testDashboardResponse(request, []string{"gpt-image-2"}), nil
			}
			return testDashboardResponse(request, []string{"gpt-5.6-sol", "gpt-image-2", "claude-sonnet-test"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/api/token/":
			return testDashboardResponse(request, map[string]any{
				"page": 1, "page_size": 100, "total": 2,
				"items": []dashboardToken{
					{ID: 88, Name: "工作 Key", Status: 1, ExpiredTime: -1, UnlimitedQuota: true, Group: "auto"},
					{ID: 89, Name: "生图 Key", Status: 1, ExpiredTime: -1, UnlimitedQuota: true, Group: "gpt-image-2生图专用"},
				},
			}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/batch/keys":
			var payload struct {
				IDs []int `json:"ids"`
			}
			if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			for _, id := range payload.IDs {
				if id == 89 {
					t.Fatal("image group key should not be fetched")
				}
			}
			return testDashboardResponse(request, map[string]any{"keys": map[string]string{"88": "secret-existing"}}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/":
			if err := json.NewDecoder(request.Body).Decode(&createPayload); err != nil {
				t.Fatal(err)
			}
			return testDashboardResponse(request, map[string]int{"id": 90}), nil
		case request.Method == http.MethodPost && request.URL.Path == "/api/token/90/key":
			return testDashboardResponse(request, map[string]string{"key": "secret-new"}), nil
		case request.Method == http.MethodGet && request.URL.Path == "/v1/models":
			return testRawJSONResponse(request, `{"data":[{"id":"gpt-5.6-sol"},{"id":"gpt-image-2"}]}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL)
		}
	})}
	options, err := app.GetAccountToolOptions("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(options.Groups) != 2 || options.Groups[0].Name != "auto" || len(options.Groups[0].Models) != 1 || options.Groups[0].Models[0].ID != "gpt-5.6-sol" {
		t.Fatalf("unexpected Codex groups: %#v", options.Groups)
	}
	if len(options.ExistingKeys) != 1 || options.ExistingKeys[0].Group != "auto" {
		t.Fatalf("unexpected Codex keys: %#v", options.ExistingKeys)
	}
	key, err := app.CreateToolKey(ToolKeyRequest{ClientID: "codex", Group: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if createPayload["group"] != "auto" || createPayload["model_limits_enabled"] != false || createPayload["model_limits"] != "" || key.Group != "auto" {
		t.Fatalf("auto key should have unrestricted models: payload=%#v result=%#v", createPayload, key)
	}
	if _, err := app.CreateToolKey(ToolKeyRequest{ClientID: "codex", Group: "gpt-image-2生图专用"}); err == nil {
		t.Fatal("image group accepted for Codex key creation")
	}
}

func testDashboardResponse(request *http.Request, data any) *http.Response {
	body, _ := json.Marshal(map[string]any{"success": true, "message": "", "data": data})
	return testRawJSONResponse(request, string(body))
}

func testRawJSONResponse(request *http.Request, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
		Request:    request,
	}
}
