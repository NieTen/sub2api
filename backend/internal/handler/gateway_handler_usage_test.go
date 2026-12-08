package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUsageUnrestrictedIncludesWeeklyWindowStart(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/usage", nil)

	weeklyWindowStart := time.Date(2026, time.July, 13, 0, 30, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	c.Set(string(middleware.ContextKeySubscription), &service.UserSubscription{
		WeeklyWindowStart: &weeklyWindowStart,
	})

	handler := &GatewayHandler{}
	handler.usageUnrestricted(
		c,
		context.Background(),
		&service.APIKey{Group: &service.Group{
			Name:             "Weekly plan",
			SubscriptionType: service.SubscriptionTypeSubscription,
		}},
		middleware.AuthSubject{},
		nil,
		nil,
		nil,
	)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Subscription struct {
			WeeklyWindowStart *time.Time `json:"weekly_window_start"`
		} `json:"subscription"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.NotNil(t, response.Subscription.WeeklyWindowStart)
	require.True(t, weeklyWindowStart.Equal(*response.Subscription.WeeklyWindowStart))
}

type usageBalanceCompatibilityCase struct {
	name         string
	apiKey       service.APIKey
	subscription *service.UserSubscription
	wantBalance  any
}

type usageBalanceRateRepo struct {
	service.APIKeyRepository
	data *service.APIKeyRateLimitData
}

func (r *usageBalanceRateRepo) GetRateLimitData(context.Context, int64) (*service.APIKeyRateLimitData, error) {
	return r.data, nil
}

func TestUsageBalanceRateLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now()
	expired := now.Add(-8 * 24 * time.Hour)
	cases := []usageBalanceCompatibilityCase{
		{
			name:        "周期限额取最小剩余",
			apiKey:      service.APIKey{RateLimit5h: 10, RateLimit1d: 20, RateLimit7d: 30},
			wantBalance: 2.0,
		},
		{
			name:        "窗口过期忽略旧用量",
			apiKey:      service.APIKey{RateLimit7d: 30},
			wantBalance: 30.0,
		},
		{
			name:        "限额耗尽返回零",
			apiKey:      service.APIKey{RateLimit5h: 5},
			wantBalance: 0.0,
		},
		{
			name:        "总额度保持原有优先级",
			apiKey:      service.APIKey{Quota: 100, QuotaUsed: 10, RateLimit5h: 10},
			wantBalance: 90.0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &usageBalanceRateRepo{data: &service.APIKeyRateLimitData{
				Usage5h: 8, Usage1d: 12, Usage7d: 29,
				Window5hStart: &now, Window1dStart: &now, Window7dStart: &expired,
			}}
			h := &GatewayHandler{apiKeyService: service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, &config.Config{})}
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodGet, "/user/balance", nil)
			tc.apiKey.Status = service.StatusAPIKeyActive
			c.Set(string(middleware.ContextKeyAPIKey), &tc.apiKey)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})

			h.Usage(c)

			require.Equal(t, http.StatusOK, recorder.Code)
			var body map[string]any
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
			require.Equal(t, tc.wantBalance, body["balance"])
			require.Equal(t, true, body["is_active"])
			require.Contains(t, body, "rate_limits")
		})
	}
}

func TestUsageBalanceCompatibility(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dailyLimit, weeklyLimit := 10.0, 30.0
	subscriptionGroup := &service.Group{
		Name:             "订阅套餐",
		SubscriptionType: service.SubscriptionTypeSubscription,
		DailyLimitUSD:    &dailyLimit,
		WeeklyLimitUSD:   &weeklyLimit,
	}
	cases := []usageBalanceCompatibilityCase{
		{
			name:        "总额度剩余",
			apiKey:      service.APIKey{Status: service.StatusAPIKeyActive, Quota: 100, QuotaUsed: 12.5},
			wantBalance: 87.5,
		},
		{
			name:        "总额度耗尽",
			apiKey:      service.APIKey{Status: service.StatusAPIKeyQuotaExhausted, Quota: 100, QuotaUsed: 101},
			wantBalance: 0.0,
		},
		{
			name:         "订阅取最小剩余额度",
			apiKey:       service.APIKey{Status: service.StatusAPIKeyActive, Group: subscriptionGroup},
			subscription: &service.UserSubscription{DailyUsageUSD: 2, WeeklyUsageUSD: 25},
			wantBalance:  5.0,
		},
		{
			name:         "订阅额度耗尽",
			apiKey:       service.APIKey{Status: service.StatusAPIKeyActive, Group: subscriptionGroup},
			subscription: &service.UserSubscription{DailyUsageUSD: 11},
			wantBalance:  0.0,
		},
		{
			name: "无限额订阅",
			apiKey: service.APIKey{Status: service.StatusAPIKeyActive, Group: &service.Group{
				SubscriptionType: service.SubscriptionTypeSubscription,
			}},
			subscription: &service.UserSubscription{},
			wantBalance:  -1.0,
		},
		{
			name:   "未获取到订阅数据",
			apiKey: service.APIKey{Status: service.StatusAPIKeyActive, Group: subscriptionGroup},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, path := range []string{"/v1/usage", "/user/balance"} {
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodGet, path, nil)
				c.Set(string(middleware.ContextKeyAPIKey), &tc.apiKey)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
				if tc.subscription != nil {
					c.Set(string(middleware.ContextKeySubscription), tc.subscription)
				}

				h := &GatewayHandler{}
				h.Usage(c)

				require.Equal(t, http.StatusOK, recorder.Code, path)
				var body map[string]any
				require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
				require.Contains(t, body, "balance")
				require.Equal(t, tc.wantBalance, body["balance"])
				require.Equal(t, body["remaining"], body["balance"])
				require.Equal(t, true, body["is_active"])
				require.Equal(t, body["isValid"], body["is_active"])
				require.Equal(t, "USD", body["unit"])
			}
		})
	}
}
