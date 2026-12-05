//go:build unit

package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUserHandlerBillingProfileGetAndUpdate(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	repo := &userHandlerRepoStub{
		user: &service.User{
			ID:       7,
			Email:    "dev@example.com",
			Username: "devuser",
		},
	}
	userSvc := service.NewUserService(repo, nil, nil, nil)
	h := NewUserHandler(userSvc, nil, nil, nil, nil, nil)

	// GET initially returns empty fields
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 7})
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/user/billing-profile", nil)
	h.GetBillingProfile(c)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Code int                        `json:"code"`
		Data service.UserBillingProfile `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.Equal(t, "", resp.Data.BillingName)

	// PUT updates and trims whitespace
	body := `{"billing_name":"  Acme Corp  ","billing_address":" 123 Main St\nNew York ","billing_country":" US ","billing_tax_id":" VAT-123 "}`
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 7})
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/user/billing-profile", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateBillingProfile(c)
	require.Equal(t, http.StatusOK, rec.Code)

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, "Acme Corp", resp.Data.BillingName)
	require.Equal(t, "123 Main St\nNew York", resp.Data.BillingAddress)
	require.Equal(t, "US", resp.Data.BillingCountry)
	require.Equal(t, "VAT-123", resp.Data.BillingTaxID)

	// Verify persisted on repo
	require.Equal(t, "Acme Corp", repo.user.BillingName)
	require.Equal(t, "VAT-123", repo.user.BillingTaxID)

	// Rejects oversized billing_name
	tooLong, _ := json.Marshal(map[string]string{
		"billing_name": strings.Repeat("a", 201),
	})
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 7})
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/user/billing-profile", bytes.NewReader(tooLong))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateBillingProfile(c)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
