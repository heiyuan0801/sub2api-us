package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type MobileAuthHandler struct {
	store *mobileauth.Store
	users *service.UserService
	usage *service.UsageService
	cfg   *config.Config
	gdpr  *service.GDPRService
	totp  *service.TotpService
	apple *service.MobileApple
}

func (h *Handlers) MobileAuth(store *mobileauth.Store) *MobileAuthHandler {
	mobile := &MobileAuthHandler{store: store, users: h.Auth.userService, cfg: h.Auth.cfg}
	mobile.totp = h.Auth.totpService
	mobile.apple = service.NewMobileApple(h.Auth.cfg, h.Auth.totpService)
	if h.GDPR != nil {
		mobile.gdpr = h.GDPR.gdprService
	}
	if h.Usage != nil {
		mobile.usage = h.Usage.usageService
	} else if h.Gateway != nil {
		mobile.usage = h.Gateway.usageService
	}
	return mobile
}

type mobileUserPayload struct {
	ID            string  `json:"id"`
	Sub           string  `json:"sub"`
	Username      string  `json:"username"`
	Email         *string `json:"email"`
	Balance       float64 `json:"balance"`
	Currency      string  `json:"currency"`
	AccountStatus string  `json:"account_status"`
}

func buildMobileUser(u *service.User) (mobileUserPayload, error) {
	if u == nil || u.ID <= 0 || !u.IsActive() {
		return mobileUserPayload{}, mobileauth.ErrUnauthorized
	}
	username := strings.TrimSpace(u.Username)
	email := strings.TrimSpace(u.Email)
	if username == "" && email == "" {
		return mobileUserPayload{}, mobileauth.ErrUnauthorized
	}
	var emailPtr *string
	if email != "" {
		emailPtr = &email
	}
	idStr := strconv.FormatInt(u.ID, 10)
	return mobileUserPayload{
		ID:            idStr,
		Sub:           idStr,
		Username:      username,
		Email:         emailPtr,
		Balance:       u.Balance,
		Currency:      "USD",
		AccountStatus: "active",
	}, nil
}

func oauthError(c *gin.Context, status int, code, description string) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(status, gin.H{
		"error":             code,
		"error_description": description,
	})
}

func mobileAPIError(c *gin.Context, status int, code, message string) {
	c.Header("Cache-Control", "no-store")
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}

func (h *MobileAuthHandler) Decision(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Sign in to authorize OpenMo Mobile")
		return
	}
	var input struct {
		ResponseType        string `json:"response_type" binding:"required"`
		ClientID            string `json:"client_id" binding:"required"`
		RedirectURI         string `json:"redirect_uri" binding:"required"`
		State               string `json:"state" binding:"required"`
		CodeChallenge       string `json:"code_challenge" binding:"required"`
		CodeChallengeMethod string `json:"code_challenge_method" binding:"required"`
		Scope               string `json:"scope"`
		Approve             *bool  `json:"approve" binding:"required"`
	}
	if c.ShouldBindJSON(&input) != nil || input.Approve == nil {
		response.BadRequest(c, "Invalid mobile authorization request")
		return
	}
	if input.ResponseType != "code" ||
		input.CodeChallengeMethod != "S256" ||
		!mobileauth.ValidClient(input.ClientID) ||
		!mobileauth.ValidRedirectURI(input.RedirectURI) ||
		!mobileauth.ValidState(input.State) ||
		!mobileauth.ValidChallenge(input.CodeChallenge) {
		response.BadRequest(c, "Invalid mobile authorization parameters")
		return
	}
	scope, err := mobileauth.NormalizeScope(input.Scope)
	if err != nil {
		response.BadRequest(c, "Invalid mobile authorization scope")
		return
	}

	redirect := url.Values{}
	redirect.Set("state", input.State)
	if !*input.Approve {
		redirect.Set("error", "access_denied")
		response.Success(c, gin.H{
			"status":       "denied",
			"redirect_url": mobileauth.RedirectURI + "?" + redirect.Encode(),
		})
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Unauthorized(c, "Account not found")
			return
		}
		response.Error(c, http.StatusServiceUnavailable, "Mobile authorization temporarily unavailable")
		return
	}
	if _, err := buildMobileUser(user); err != nil {
		response.Unauthorized(c, "Account is not active")
		return
	}

	code, err := h.store.IssueCode(
		c.Request.Context(),
		input.ClientID,
		input.RedirectURI,
		input.CodeChallenge,
		scope,
		user.ID,
		user.TokenVersion,
	)
	if err != nil {
		if errors.Is(err, mobileauth.ErrInvalid) || errors.Is(err, mobileauth.ErrInvalidClient) {
			response.BadRequest(c, "Invalid mobile authorization parameters")
			return
		}
		response.Error(c, http.StatusServiceUnavailable, "Mobile authorization temporarily unavailable")
		return
	}

	redirect.Set("code", code)
	response.Success(c, gin.H{
		"status":       "approved",
		"redirect_url": mobileauth.RedirectURI + "?" + redirect.Encode(),
	})
}

func (h *MobileAuthHandler) verifyActiveUser(c *gin.Context, userID, tokenVersion int64) (mobileUserPayload, error) {
	u, err := h.users.GetByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return mobileUserPayload{}, mobileauth.ErrUnauthorized
		}
		return mobileUserPayload{}, mobileauth.ErrUnavailable
	}
	if u.TokenVersion != tokenVersion {
		return mobileUserPayload{}, mobileauth.ErrUnauthorized
	}
	return buildMobileUser(u)
}

func (h *MobileAuthHandler) Token(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")

	if err := c.Request.ParseForm(); err != nil {
		oauthError(c, http.StatusBadRequest, "invalid_request", "Malformed form body")
		return
	}
	grantType := c.PostForm("grant_type")
	clientID := c.PostForm("client_id")
	deviceID := c.PostForm("device_id")

	if !mobileauth.ValidClient(clientID) {
		oauthError(c, http.StatusBadRequest, "invalid_client", "Unknown mobile OAuth client")
		return
	}

	var (
		pair    mobileauth.TokenPair
		profile mobileUserPayload
		err     error
	)

	switch grantType {
	case "authorization_code":
		code := c.PostForm("code")
		verifier := c.PostForm("code_verifier")
		redirectURI := c.PostForm("redirect_uri")
		pair, err = h.store.ExchangeCode(
			c.Request.Context(),
			clientID,
			redirectURI,
			code,
			verifier,
			deviceID,
			func(userID, tokenVersion int64) error {
				var verifyErr error
				profile, verifyErr = h.verifyActiveUser(c, userID, tokenVersion)
				return verifyErr
			},
		)
	case "refresh_token":
		refreshToken := c.PostForm("refresh_token")
		pair, err = h.store.Refresh(
			c.Request.Context(),
			clientID,
			refreshToken,
			deviceID,
			func(userID, tokenVersion int64) error {
				var verifyErr error
				profile, verifyErr = h.verifyActiveUser(c, userID, tokenVersion)
				return verifyErr
			},
		)
	default:
		oauthError(c, http.StatusBadRequest, "unsupported_grant_type", "Unsupported grant_type")
		return
	}

	if err != nil {
		switch {
		case errors.Is(err, mobileauth.ErrInvalidClient):
			oauthError(c, http.StatusBadRequest, "invalid_client", "Unknown mobile OAuth client")
		case errors.Is(err, mobileauth.ErrInvalid):
			oauthError(c, http.StatusBadRequest, "invalid_request", "Invalid OAuth token parameters")
		case errors.Is(err, mobileauth.ErrUnauthorized):
			oauthError(c, http.StatusBadRequest, "invalid_grant", "Authorization grant is invalid, expired, or revoked")
		default:
			oauthError(c, http.StatusServiceUnavailable, "server_error", "OAuth service temporarily unavailable")
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token_type":         "Bearer",
		"access_token":       pair.AccessToken,
		"expires_in":         pair.ExpiresIn,
		"refresh_token":      pair.RefreshToken,
		"refresh_expires_in": pair.RefreshExpiresIn,
		"scope":              pair.Scope,
		"session_id":         pair.SessionID,
		"user":               profile,
	})
}

func (h *MobileAuthHandler) Revoke(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")

	if err := c.Request.ParseForm(); err != nil {
		oauthError(c, http.StatusBadRequest, "invalid_request", "Malformed form body")
		return
	}
	clientID := c.PostForm("client_id")
	if !mobileauth.ValidClient(clientID) {
		oauthError(c, http.StatusBadRequest, "invalid_client", "Unknown mobile OAuth client")
		return
	}
	token := c.PostForm("token")
	if err := h.store.Revoke(c.Request.Context(), clientID, token); err != nil {
		if errors.Is(err, mobileauth.ErrInvalidClient) {
			oauthError(c, http.StatusBadRequest, "invalid_client", "Unknown mobile OAuth client")
			return
		}
		oauthError(c, http.StatusServiceUnavailable, "server_error", "OAuth service temporarily unavailable")
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": true})
}

func (h *MobileAuthHandler) authenticateAccess(c *gin.Context, requiredScope string) (mobileauth.Session, mobileUserPayload, bool) {
	c.Header("Cache-Control", "no-store")
	token := desktopBearer(c)
	session, err := h.store.AccessSession(c.Request.Context(), token)
	if err != nil {
		if errors.Is(err, mobileauth.ErrUnauthorized) {
			mobileAPIError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired mobile access token")
			return mobileauth.Session{}, mobileUserPayload{}, false
		}
		mobileAPIError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Mobile authentication temporarily unavailable")
		return mobileauth.Session{}, mobileUserPayload{}, false
	}
	if requiredScope != "" && !mobileauth.HasScope(session.Scope, requiredScope) {
		mobileAPIError(c, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Missing required scope: "+requiredScope)
		return mobileauth.Session{}, mobileUserPayload{}, false
	}
	profile, err := h.verifyActiveUser(c, session.UserID, session.TokenVersion)
	if err != nil {
		if errors.Is(err, mobileauth.ErrUnauthorized) {
			_ = h.store.Revoke(c.Request.Context(), session.ClientID, token)
			mobileAPIError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Account session is no longer valid")
			return mobileauth.Session{}, mobileUserPayload{}, false
		}
		mobileAPIError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Mobile authentication temporarily unavailable")
		return mobileauth.Session{}, mobileUserPayload{}, false
	}
	return session, profile, true
}

func (h *MobileAuthHandler) Me(c *gin.Context) {
	_, profile, ok := h.authenticateAccess(c, "profile")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": profile})
}

func (h *MobileAuthHandler) BillingSummary(c *gin.Context) {
	_, profile, ok := h.authenticateAccess(c, "billing:read")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"balance":    profile.Balance,
		"currency":   profile.Currency,
		"unit":       "usd",
		"precision":  4,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
	})
}
