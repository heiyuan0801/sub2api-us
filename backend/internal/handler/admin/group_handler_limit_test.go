package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUpdateGroupRequestLimitFieldsTriState(t *testing.T) {
	t.Run("omitted means unchanged", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{}`), &req))
		require.Nil(t, req.WindowHours)
		require.Nil(t, req.WindowLimitUSD.ToServiceInput())
		require.Nil(t, req.AllowBalanceOverflow)
		require.Nil(t, req.DailyLimitUSD.ToServiceInput())
		require.Nil(t, req.WeeklyLimitUSD.ToServiceInput())
		require.Nil(t, req.MonthlyLimitUSD.ToServiceInput())
	})

	t.Run("null means unlimited", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{"window_limit_usd":null,"daily_limit_usd":null}`), &req))
		wLimit := req.WindowLimitUSD.ToServiceInput()
		require.NotNil(t, wLimit)
		require.Negative(t, *wLimit)
		limit := req.DailyLimitUSD.ToServiceInput()
		require.NotNil(t, limit)
		require.Negative(t, *limit)
	})

	t.Run("number is preserved", func(t *testing.T) {
		var req UpdateGroupRequest
		require.NoError(t, json.Unmarshal([]byte(`{"window_hours":5,"window_limit_usd":2.5,"allow_balance_overflow":true,"weekly_limit_usd":0,"monthly_limit_usd":42.5}`), &req))
		require.NotNil(t, req.WindowHours)
		require.Equal(t, 5, *req.WindowHours)
		require.Equal(t, 2.5, *req.WindowLimitUSD.ToServiceInput())
		require.NotNil(t, req.AllowBalanceOverflow)
		require.True(t, *req.AllowBalanceOverflow)
		require.Equal(t, 0.0, *req.WeeklyLimitUSD.ToServiceInput())
		require.Equal(t, 42.5, *req.MonthlyLimitUSD.ToServiceInput())
	})
}

func TestGroupHandler_CreateAndUpdatePassRollingWindowAndOverflow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := newStubAdminService()
	h := NewGroupHandler(svc, nil, nil)
	r := gin.New()
	r.POST("/groups", h.Create)
	r.PUT("/groups/:id", h.Update)

	createBody := `{"name":"go-sub","platform":"anthropic","subscription_type":"subscription","window_hours":5,"window_limit_usd":2.0,"allow_balance_overflow":true}`
	req := httptest.NewRequest(http.MethodPost, "/groups", bytes.NewBufferString(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Len(t, svc.createdGroups, 1)
	require.Equal(t, 5, svc.createdGroups[0].WindowHours)
	require.NotNil(t, svc.createdGroups[0].WindowLimitUSD)
	require.Equal(t, 2.0, *svc.createdGroups[0].WindowLimitUSD)
	require.True(t, svc.createdGroups[0].AllowBalanceOverflow)

	updateBody := `{"window_hours":0,"window_limit_usd":null,"allow_balance_overflow":false}`
	req2 := httptest.NewRequest(http.MethodPut, "/groups/2", bytes.NewBufferString(updateBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code, w2.Body.String())
	require.Len(t, svc.updatedGroups, 1)
	require.NotNil(t, svc.updatedGroups[0].WindowHours)
	require.Equal(t, 0, *svc.updatedGroups[0].WindowHours)
	require.NotNil(t, svc.updatedGroups[0].WindowLimitUSD)
	require.Negative(t, *svc.updatedGroups[0].WindowLimitUSD)
	require.NotNil(t, svc.updatedGroups[0].AllowBalanceOverflow)
	require.False(t, *svc.updatedGroups[0].AllowBalanceOverflow)
}
