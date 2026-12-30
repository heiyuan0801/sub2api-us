package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type DesktopAuthHandler struct {
	store *desktopauth.Store
	users *service.UserService
	keys  *service.APIKeyService
}

func (h *Handlers) DesktopAuth(store *desktopauth.Store) *DesktopAuthHandler {
	handler := &DesktopAuthHandler{store: store, users: h.Auth.userService}
	if h.APIKey != nil {
		handler.keys = h.APIKey.apiKeyService
	}
	return handler
}

type desktopUser struct {
	ID          int64         `json:"id"`
	Email       string        `json:"email"`
	Username    string        `json:"username"`
	Balance     float64       `json:"balance"`
	ModelAccess *desktopModel `json:"model_access,omitempty"`
}

func desktopError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, desktopauth.ErrInvalid):
		response.BadRequest(c, "Invalid desktop authorization request")
	case errors.Is(err, desktopauth.ErrUnauthorized), errors.Is(err, service.ErrUserNotFound):
		response.Unauthorized(c, "Invalid or expired desktop authorization")
	default:
		response.Error(c, http.StatusServiceUnavailable, "Desktop authorization temporarily unavailable")
	}
}

func (h *DesktopAuthHandler) Start(c *gin.Context) {
	var input struct {
		Challenge   string `json:"challenge" binding:"required"`
		ModelAccess bool   `json:"model_access"`
	}
	if c.ShouldBindJSON(&input) != nil {
		desktopError(c, desktopauth.ErrInvalid)
		return
	}
	ticket, err := h.store.Start(c.Request.Context(), input.Challenge, input.ModelAccess)
	if err != nil {
		desktopError(c, err)
		return
	}
	response.Success(c, ticket)
}

func browserUser(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Sign in to authorize this desktop")
		return 0, false
	}
	return subject.UserID, true
}

func (h *DesktopAuthHandler) Info(c *gin.Context) {
	userID, ok := browserUser(c)
	if !ok {
		return
	}
	var input struct {
		RequestID string `json:"request_id" binding:"required"`
	}
	if c.ShouldBindJSON(&input) != nil {
		desktopError(c, desktopauth.ErrInvalid)
		return
	}
	data, err := h.store.Info(c.Request.Context(), input.RequestID)
	if err != nil {
		desktopError(c, err)
		return
	}
	if data.ModelAccess {
		choices, err := h.modelChoices(c.Request.Context(), input.RequestID, userID)
		if err != nil {
			desktopError(c, err)
			return
		}
		response.Success(c, struct {
			desktopauth.Ticket
			Keys []desktopModel `json:"model_keys"`
		}{data, choices})
		return
	}
	response.Success(c, data)
}

func (h *DesktopAuthHandler) Decision(c *gin.Context) {
	id, ok := browserUser(c)
	if !ok {
		return
	}
	var input struct {
		RequestID  string `json:"request_id" binding:"required"`
		Approve    *bool  `json:"approve" binding:"required"`
		ModelKeyID *int64 `json:"model_key_id"`
	}
	if c.ShouldBindJSON(&input) != nil || input.Approve == nil || (input.ModelKeyID != nil && (!*input.Approve || *input.ModelKeyID <= 0)) {
		desktopError(c, desktopauth.ErrInvalid)
		return
	}
	ctx := c.Request.Context()
	var approval *desktopauth.Identity
	if *input.Approve {
		user, err := h.users.GetByID(ctx, id)
		if err != nil {
			desktopError(c, err)
			return
		}
		if !user.IsActive() {
			desktopError(c, desktopauth.ErrUnauthorized)
			return
		}
		approval = &desktopauth.Identity{UserID: id, TokenVersion: user.TokenVersion}
		if input.ModelKeyID != nil {
			grant, err := h.store.Offered(ctx, input.RequestID, id, *input.ModelKeyID)
			if err != nil {
				desktopError(c, err)
				return
			}
			approval.Model = &grant
			if _, err = h.currentModel(ctx, *approval); err != nil {
				desktopError(c, err)
				return
			}
		}
	}
	status, err := h.store.Decide(ctx, input.RequestID, approval)
	if err != nil {
		desktopError(c, err)
		return
	}
	response.Success(c, gin.H{"status": status})
}

func (h *DesktopAuthHandler) profile(c *gin.Context, identity desktopauth.Identity) (desktopUser, error) {
	u, err := h.users.GetByID(c.Request.Context(), identity.UserID)
	if err != nil {
		return desktopUser{}, err
	}
	if !u.IsActive() || u.TokenVersion != identity.TokenVersion {
		return desktopUser{}, desktopauth.ErrUnauthorized
	}
	return desktopUser{ID: u.ID, Email: u.Email, Username: u.Username, Balance: u.Balance}, nil
}

func (h *DesktopAuthHandler) Exchange(c *gin.Context) {
	var input struct {
		RequestID string `json:"request_id" binding:"required"`
		Verifier  string `json:"verifier" binding:"required"`
	}
	if c.ShouldBindJSON(&input) != nil {
		desktopError(c, desktopauth.ErrInvalid)
		return
	}
	var profile desktopUser
	var model *desktopModel
	status, tokens, err := h.store.Exchange(c.Request.Context(), input.RequestID, input.Verifier, func(identity desktopauth.Identity) error {
		var err error
		profile, err = h.profile(c, identity)
		if err != nil {
			return err
		}
		model, err = h.currentModel(c.Request.Context(), identity)
		return err
	})
	if err != nil {
		desktopError(c, err)
		return
	}
	data := gin.H{"status": status}
	if status == desktopauth.Approved {
		data["token"] = tokens.Session
		if model != nil {
			model.Token = tokens.Model
			data["model_access"] = model
		}
		data["expires_in"] = int64(desktopauth.SessionTTL / time.Second)
		data["user"] = profile
	}
	response.Success(c, data)
}

func desktopBearer(c *gin.Context) string {
	scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return token
}

func (h *DesktopAuthHandler) Me(c *gin.Context) {
	token := desktopBearer(c)
	identity, err := h.store.Session(c.Request.Context(), token)
	if err != nil {
		desktopError(c, err)
		return
	}
	profile, err := h.profile(c, identity)
	if err != nil {
		if errors.Is(err, desktopauth.ErrUnauthorized) || errors.Is(err, service.ErrUserNotFound) {
			_ = h.store.Logout(c.Request.Context(), token)
		}
		desktopError(c, err)
		return
	}
	profile.ModelAccess, err = h.currentModel(c.Request.Context(), identity)
	if err != nil && !errors.Is(err, desktopauth.ErrInvalid) {
		desktopError(c, err)
		return
	}
	response.Success(c, profile)
}

func (h *DesktopAuthHandler) Logout(c *gin.Context) {
	if err := h.store.Logout(c.Request.Context(), desktopBearer(c)); err != nil {
		desktopError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "signed-out"})
}
