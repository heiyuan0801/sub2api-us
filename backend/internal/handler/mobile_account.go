package handler

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func accountError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAppleNotConfigured):
		mobileAPIError(c, 503, "APPLE_AUTH_NOT_CONFIGURED", "Apple authorization unavailable")
	case errors.Is(err, service.ErrAppleBound):
		mobileAPIError(c, 409, "APPLE_ALREADY_BOUND", "Apple identity already linked")
	case errors.Is(err, service.ErrLastMethod):
		mobileAPIError(c, 409, "LAST_LOGIN_METHOD", "Keep another sign-in method")
	case errors.Is(err, service.ErrAppleProof), errors.Is(err, mobileauth.ErrUnauthorized), errors.Is(err, mobileauth.ErrInvalid):
		mobileAPIError(c, 400, "INVALID_PROOF", "Authorization expired or invalid")
	default:
		switch infraerrors.Reason(err) {
		case "ADMIN_ACCOUNT_DELETE_FORBIDDEN", "TEAM_OWNERSHIP_ACTIVE":
			mobileAPIError(c, 409, infraerrors.Reason(err), "Account deletion blocked")
		default:
			mobileAPIError(c, 503, "SERVICE_UNAVAILABLE", "Account service unavailable")
		}
	}
}

func (h *MobileAuthHandler) Account(c *gin.Context) {
	session, profile, ok := h.authenticateAccess(c, "profile")
	if !ok {
		return
	}
	state, err := h.gdpr.MobileAccount(c.Request.Context(), session.UserID)
	if err != nil {
		accountError(c, err)
		return
	}
	state.Apple.Enabled = h.apple != nil && session.ClientID == mobileauth.ClientIOS
	c.JSON(http.StatusOK, gin.H{"user": profile, "identities": gin.H{"apple": state.Apple}, "deletion": gin.H{
		"available": len(state.Blockers) == 0, "blockers": state.Blockers, "retention_notice": service.MobileRetentionNotice,
	}})
}

func (h *MobileAuthHandler) appleSession(c *gin.Context) (mobileauth.Session, bool) {
	session, _, ok := h.authenticateAccess(c, "profile")
	if !ok {
		return session, false
	}
	if h.apple == nil || session.ClientID != mobileauth.ClientIOS {
		accountError(c, service.ErrAppleNotConfigured)
		return session, false
	}
	return session, true
}

func (h *MobileAuthHandler) AppleChallenge(c *gin.Context) {
	session, ok := h.appleSession(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	state, err := h.gdpr.MobileAccount(ctx, session.UserID)
	if err != nil {
		accountError(c, err)
		return
	}
	if state.Apple.Bound {
		accountError(c, service.ErrAppleBound)
		return
	}
	id, grant, err := h.store.IssueAction(ctx, mobileauth.NewAction(session, mobileauth.AppleBind))
	if err != nil {
		accountError(c, err)
		return
	}
	c.JSON(200, gin.H{"challenge_id": id, "nonce": grant.Nonce, "expires_at": time.Now().UTC().Add(mobileauth.ActionTTL)})
}

func (h *MobileAuthHandler) AppleBind(c *gin.Context) {
	session, ok := h.appleSession(c)
	if !ok {
		return
	}
	var input struct {
		Challenge string `json:"challenge_id" binding:"required"`
		Token     string `json:"identity_token" binding:"required"`
		Code      string `json:"authorization_code" binding:"required"`
	}
	if c.ShouldBindJSON(&input) != nil {
		accountError(c, mobileauth.ErrInvalid)
		return
	}
	ctx := c.Request.Context()
	challenge, err := h.store.ReadAction(ctx, mobileauth.AppleBind, input.Challenge, true)
	if err != nil {
		accountError(c, err)
		return
	}
	if !challenge.Matches(session) {
		accountError(c, mobileauth.ErrInvalid)
		return
	}
	if err := h.gdpr.BindApple(ctx, session.UserID, h.apple, input.Token, input.Code, challenge.Nonce); err != nil {
		accountError(c, err)
		return
	}
	c.JSON(200, gin.H{"bound": true})
}

func (h *MobileAuthHandler) AppleUnbind(c *gin.Context) {
	session, ok := h.appleSession(c)
	if !ok {
		return
	}
	manual, err := h.gdpr.UnbindApple(c.Request.Context(), session.UserID, h.apple)
	if err != nil {
		accountError(c, err)
		return
	}
	c.JSON(200, gin.H{"bound": false, "manual_apple_revocation_required": manual})
}

func (h *MobileAuthHandler) StartDeletion(c *gin.Context) {
	session, _, ok := h.authenticateAccess(c, "profile")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	state, err := h.gdpr.MobileAccount(ctx, session.UserID)
	if err != nil {
		accountError(c, err)
		return
	}
	if len(state.Blockers) != 0 {
		mobileAPIError(c, 409, state.Blockers[0], "Account deletion blocked")
		return
	}
	id, _, err := h.store.IssueAction(ctx, mobileauth.NewAction(session, mobileauth.DeleteStart))
	if err != nil {
		accountError(c, err)
		return
	}
	c.JSON(200, gin.H{"state": id, "client_id": session.ClientID, "expires_at": time.Now().UTC().Add(mobileauth.ActionTTL)})
}

func (h *MobileAuthHandler) DeletionReauth(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Sign in again")
		return
	}
	var body struct {
		ClientID string `json:"client_id"`
		State    string `json:"state"`
		Redirect string `json:"redirect_uri"`
		Approve  *bool  `json:"approve"`
		Password string `json:"password"`
		OTP      string `json:"totp_code"`
	}
	if c.ShouldBindJSON(&body) != nil || !mobileauth.ValidClient(body.ClientID) || !mobileauth.ValidRedirectURI(body.Redirect) {
		response.BadRequest(c, "Invalid request")
		return
	}
	ctx := c.Request.Context()
	action, err := h.store.ReadAction(ctx, mobileauth.DeleteStart, body.State, false)
	if err != nil || action.UserID != subject.UserID || action.ClientID != body.ClientID {
		response.Forbidden(c, "Use the same website account and start again")
		return
	}
	params := url.Values{"action": {"delete_reauth"}, "state": {body.State}}
	if body.Approve == nil {
		state, err := h.gdpr.MobileAccount(ctx, subject.UserID)
		if err != nil {
			response.Error(c, 503, "Account service unavailable")
			return
		}
		response.Success(c, gin.H{"password_required": state.PasswordRequired, "totp_required": state.TotpRequired})
		return
	}
	if *body.Approve {
		login, _ := c.Get("mobile_reauth_login_at")
		recent, _ := login.(time.Time)
		if err := h.gdpr.VerifyDeletionLogin(ctx, subject.UserID, action.TokenVersion, recent, body.Password, body.OTP, h.totp); err != nil {
			if infraerrors.Reason(err) == "FRESH_LOGIN_REQUIRED" {
				response.ErrorFrom(c, err)
			} else {
				response.Forbidden(c, "Verification failed")
			}
			return
		}
	}
	consumed, err := h.store.ReadAction(ctx, mobileauth.DeleteStart, body.State, true)
	if err != nil || consumed != action {
		response.BadRequest(c, "Expired request")
		return
	}
	if !*body.Approve {
		params.Set("error", "access_denied")
	} else {
		action.Purpose = mobileauth.DeleteConfirm
		id, _, err := h.store.IssueAction(ctx, action)
		if err != nil {
			response.Error(c, 503, "Verification unavailable")
			return
		}
		params.Set("reauth_ticket", id)
	}
	response.Success(c, gin.H{"redirect_url": mobileauth.RedirectURI + "?" + params.Encode()})
}

var deletionIdempotency = regexp.MustCompile("^[A-Za-z0-9_-]{16,128}$")

func (h *MobileAuthHandler) ConfirmDeletion(c *gin.Context) {
	session, _, ok := h.authenticateAccess(c, "profile")
	if !ok {
		return
	}
	key := c.GetHeader("Idempotency-Key")
	var body struct {
		Ticket  string `json:"reauth_ticket"`
		Confirm bool   `json:"confirm"`
	}
	if !deletionIdempotency.MatchString(key) || len(c.Request.Header.Values("Idempotency-Key")) != 1 ||
		c.ShouldBindJSON(&body) != nil || !body.Confirm || body.Ticket == "" {
		mobileAPIError(c, 400, "INVALID_REQUEST", "Confirmation and idempotency key required")
		return
	}
	ctx := c.Request.Context()
	prior, err := h.gdpr.ReceiptForRequest(ctx, session.UserID, key)
	if err != nil {
		accountError(c, err)
		return
	}
	if prior != nil {
		c.JSON(202, prior)
		return
	}
	grant, err := h.store.ReadAction(ctx, mobileauth.DeleteConfirm, body.Ticket, true)
	if err != nil {
		accountError(c, err)
		return
	}
	if !grant.Matches(session) {
		accountError(c, mobileauth.ErrInvalid)
		return
	}
	receipt, err := h.gdpr.DeleteAccountByReauth(ctx, grant, key, service.MobileDeletionCleanup{
		Store: h.store, Apple: h.apple, RemovePushTokens: service.RelayPushCleanup(h.cfg),
	})
	if err != nil {
		accountError(c, err)
		return
	}
	c.JSON(202, receipt)
}

func (h *MobileAuthHandler) DeletionStatus(c *gin.Context) {
	receipt, err := h.gdpr.ReceiptByToken(c.Request.Context(), c.Param("request_id"), desktopBearer(c))
	if err != nil {
		accountError(c, err)
		return
	}
	if receipt == nil {
		mobileAPIError(c, 401, "UNAUTHORIZED", "Invalid or expired receipt")
		return
	}
	c.JSON(200, receipt)
}
