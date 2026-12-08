package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/web"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type balanceRouteAPIKeyRepo struct {
	service.APIKeyRepository
	apiKey *service.APIKey
}

func (r *balanceRouteAPIKeyRepo) GetByKeyForAuth(_ context.Context, key string) (*service.APIKey, error) {
	if key != r.apiKey.Key {
		return nil, service.ErrAPIKeyNotFound
	}
	clone := *r.apiKey
	return &clone, nil
}

func (r *balanceRouteAPIKeyRepo) UpdateLastUsed(context.Context, int64, time.Time) error {
	return nil
}

type balanceRouteUserRepo struct {
	service.UserRepository
	user         *service.User
	requestedIDs []int64
}

func (r *balanceRouteUserRepo) GetByID(_ context.Context, id int64) (*service.User, error) {
	r.requestedIDs = append(r.requestedIDs, id)
	clone := *r.user
	return &clone, nil
}

func (r *balanceRouteUserRepo) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type balanceRouteBillingCase struct {
	name        string
	status      string
	quota       float64
	quotaUsed   float64
	expiresAt   *time.Time
	wantBalance float64
}

type balanceRouteAuthCase struct {
	name       string
	credential string
	status     string
	wantCode   string
}

func newBalanceRouteAPIKey() *service.APIKey {
	group := &service.Group{
		ID:               42,
		Status:           service.StatusActive,
		Hydrated:         true,
		Platform:         service.PlatformOpenAI,
		SubscriptionType: service.SubscriptionTypeStandard,
	}
	return &service.APIKey{
		ID:      100,
		UserID:  7,
		Key:     "balance-route-test-key",
		Status:  service.StatusActive,
		User:    &service.User{ID: 7, Role: service.RoleUser, Status: service.StatusActive, Balance: 99},
		GroupID: &group.ID,
		Group:   group,
	}
}

func newBalanceRouteTestRouter(runMode string, apiKey *service.APIKey, latestBalance float64) (*gin.Engine, *balanceRouteUserRepo) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{RunMode: runMode}
	userRepo := &balanceRouteUserRepo{
		user: &service.User{ID: apiKey.UserID, Role: service.RoleUser, Status: service.StatusActive, Balance: latestBalance},
	}
	apiKeyService := service.NewAPIKeyService(
		&balanceRouteAPIKeyRepo{apiKey: apiKey}, nil, nil, nil, nil, nil, cfg,
	)
	userService := service.NewUserService(userRepo, nil, nil, nil)
	gatewayHandler := handler.NewGatewayHandler(
		nil, nil, nil, nil, userService, nil, nil, nil,
		apiKeyService, nil, nil, nil, nil, cfg, nil,
	)
	router := gin.New()
	if web.HasEmbeddedFrontend() {
		router.Use(web.ServeEmbeddedFrontend())
	}
	RegisterGatewayRoutes(
		router,
		&handler.Handlers{Gateway: gatewayHandler, OpenAIGateway: &handler.OpenAIGatewayHandler{}},
		servermiddleware.NewAPIKeyAuthMiddleware(apiKeyService, nil, cfg),
		apiKeyService, nil, nil, nil, nil, cfg,
	)
	return router, userRepo
}

func requestBalanceRoute(t *testing.T, router *gin.Engine, path, credential string, wantStatus int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if credential != "" {
		req.Header.Set("Authorization", "Bearer "+credential)
	}
	req.Header.Set("User-Agent", "cc-switch/1.0")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, wantStatus, w.Code, "path=%s body=%s", path, w.Body.String())
	require.Contains(t, w.Header().Get("Content-Type"), "application/json")
	require.NotContains(t, strings.ToLower(w.Body.String()), "<!doctype html>")
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func TestGatewayRoutesBalanceUsesLatestWalletBalance(t *testing.T) {
	for _, runMode := range []string{config.RunModeStandard, config.RunModeSimple} {
		t.Run(runMode, func(t *testing.T) {
			apiKey := newBalanceRouteAPIKey()
			router, userRepo := newBalanceRouteTestRouter(runMode, apiKey, 12.34)

			// 鉴权快照保留旧余额，连续请求应读取用户仓储中的最新余额。
			for _, latestBalance := range []float64{12.34, 4.56} {
				userRepo.user.Balance = latestBalance
				balance := requestBalanceRoute(t, router, "/user/balance", apiKey.Key, http.StatusOK)
				usage := requestBalanceRoute(t, router, "/v1/usage", apiKey.Key, http.StatusOK)
				require.Equal(t, usage, balance)
				require.Equal(t, "unrestricted", balance["mode"])
				require.Equal(t, latestBalance, balance["balance"])
				require.Equal(t, latestBalance, balance["remaining"])
				require.Equal(t, "USD", balance["unit"])
				require.Equal(t, true, balance["is_active"])
				require.Equal(t, balance["isValid"], balance["is_active"])
			}
			require.Equal(t, []int64{apiKey.UserID, apiKey.UserID, apiKey.UserID, apiKey.UserID}, userRepo.requestedIDs)
		})
	}
}

func TestGatewayRoutesBalanceSkipsBillingEnforcement(t *testing.T) {
	expiredAt := time.Now().Add(-24 * time.Hour)
	testCases := []balanceRouteBillingCase{
		{name: "钱包余额耗尽", status: service.StatusActive},
		{name: "额度耗尽状态", status: service.StatusAPIKeyQuotaExhausted, quota: 25, quotaUsed: 25},
		{name: "活动状态但额度已用完", status: service.StatusActive, quota: 25, quotaUsed: 30},
		{name: "已过期状态", status: service.StatusAPIKeyExpired, quota: 25, quotaUsed: 5, expiresAt: &expiredAt, wantBalance: 20},
		{name: "活动状态但时间已过期", status: service.StatusActive, quota: 25, quotaUsed: 5, expiresAt: &expiredAt, wantBalance: 20},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			apiKey := newBalanceRouteAPIKey()
			apiKey.Status = testCase.status
			apiKey.Quota = testCase.quota
			apiKey.QuotaUsed = testCase.quotaUsed
			apiKey.ExpiresAt = testCase.expiresAt
			apiKey.User.Balance = 0
			router, _ := newBalanceRouteTestRouter(config.RunModeStandard, apiKey, 0)

			balance := requestBalanceRoute(t, router, "/user/balance", apiKey.Key, http.StatusOK)
			usage := requestBalanceRoute(t, router, "/v1/usage", apiKey.Key, http.StatusOK)
			require.Equal(t, usage, balance)
			require.Equal(t, testCase.wantBalance, balance["balance"])
			require.Equal(t, testCase.wantBalance, balance["remaining"])
			require.Equal(t, true, balance["is_active"])
			require.Equal(t, balance["isValid"], balance["is_active"])
		})
	}
}

func TestGatewayRoutesBalanceRequiresAuthentication(t *testing.T) {
	testCases := []balanceRouteAuthCase{
		{name: "未提供凭证", status: service.StatusActive, wantCode: "API_KEY_REQUIRED"},
		{name: "错误的凭证", credential: "invalid-balance-route-key", status: service.StatusActive, wantCode: "INVALID_API_KEY"},
		{name: "已停用的凭证", credential: "balance-route-test-key", status: service.StatusAPIKeyDisabled, wantCode: "API_KEY_DISABLED"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			apiKey := newBalanceRouteAPIKey()
			apiKey.Status = testCase.status
			router, userRepo := newBalanceRouteTestRouter(config.RunModeStandard, apiKey, 12.34)

			balance := requestBalanceRoute(t, router, "/user/balance", testCase.credential, http.StatusUnauthorized)
			usage := requestBalanceRoute(t, router, "/v1/usage", testCase.credential, http.StatusUnauthorized)
			require.Equal(t, usage, balance)
			require.Equal(t, testCase.wantCode, balance["code"])
			require.NotContains(t, balance, "balance")
			require.Empty(t, userRepo.requestedIDs)
		})
	}
}
