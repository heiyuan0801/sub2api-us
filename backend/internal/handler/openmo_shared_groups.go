package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/sharedgroups"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type SharedGroupHandler struct {
	desktop *desktopauth.Store
	mobile  *mobileauth.Store
	users   *service.UserService
	groups  *sharedgroups.Store
}

func (h *Handlers) SharedGroupAPI(client *redis.Client) *SharedGroupHandler {
	api := &SharedGroupHandler{desktop: desktopauth.NewStore(client), mobile: mobileauth.NewStore(client), groups: h.SharedGroups}
	if h.Auth != nil {
		api.users = h.Auth.userService
	}
	return api
}

var errGroupSession = errors.New("invalid shared group session")

func (h *SharedGroupHandler) user(ctx context.Context, token string) (int64, error) {
	var uid, version int64
	switch {
	case strings.HasPrefix(token, "omd_"):
		session, err := h.desktop.Session(ctx, token)
		if err != nil {
			return 0, err
		}
		uid, version = session.UserID, session.TokenVersion
	case strings.HasPrefix(token, mobileauth.AccessPrefix):
		session, err := h.mobile.AccessSession(ctx, token)
		if err != nil {
			return 0, err
		}
		if !mobileauth.HasScope(session.Scope, "profile") || !mobileauth.HasScope(session.Scope, "devices") {
			return 0, sharedgroups.ErrDenied
		}
		uid, version = session.UserID, session.TokenVersion
	default:
		return 0, errGroupSession
	}
	if uid <= 0 || h.users == nil {
		return 0, errGroupSession
	}
	u, err := h.users.GetByID(ctx, uid)
	if err != nil {
		return 0, err
	}
	if u == nil || u.ID != uid || !u.IsActive() || u.TokenVersion != version {
		return 0, errGroupSession
	}
	return uid, nil
}

func groupFailure(c *gin.Context, err error) {
	status, code := http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE"
	switch {
	case errors.Is(err, errGroupSession), errors.Is(err, desktopauth.ErrUnauthorized), errors.Is(err, mobileauth.ErrUnauthorized), errors.Is(err, service.ErrUserNotFound):
		status, code = http.StatusUnauthorized, "UNAUTHENTICATED"
	case errors.Is(err, sharedgroups.ErrInvalid):
		status, code = http.StatusBadRequest, "INVALID_REQUEST"
	case errors.Is(err, sharedgroups.ErrMissing):
		status, code = http.StatusNotFound, "NOT_FOUND"
	case errors.Is(err, sharedgroups.ErrDenied):
		status, code = http.StatusForbidden, "FORBIDDEN"
	case errors.Is(err, sharedgroups.ErrInvite):
		status, code = http.StatusGone, "INVITE_INVALID"
	case errors.Is(err, sharedgroups.ErrConflict):
		status, code = http.StatusConflict, "CONFLICT"
	case errors.Is(err, sharedgroups.ErrLimit):
		status, code = http.StatusConflict, "LIMIT_REACHED"
	}
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code}})
}

func groupJSON(c *gin.Context, dst any) bool {
	data, err := io.ReadAll(c.Request.Body)
	if err != nil || !utf8.Valid(data) {
		return false
	}
	raw := bytes.TrimSpace(data)
	if len(raw) == 0 || raw[0] != '{' {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(dst) == nil && dec.Decode(new(any)) == io.EOF
}

func groupPage(query string) (after, before *int64, limit int, err error) {
	limit = 50
	params, e := url.ParseQuery(query)
	if e != nil {
		return nil, nil, 0, sharedgroups.ErrInvalid
	}
	for k, v := range params {
		if len(v) != 1 {
			return nil, nil, 0, sharedgroups.ErrInvalid
		}
		n, e := strconv.ParseInt(v[0], 10, 64)
		if e != nil || n < 0 || strconv.FormatInt(n, 10) != v[0] {
			return nil, nil, 0, sharedgroups.ErrInvalid
		}
		switch k {
		case "before_seq":
			before = &n
		case "after_seq":
			after = &n
		case "limit":
			if n < 1 || n > 100 {
				return nil, nil, 0, sharedgroups.ErrInvalid
			}
			limit = int(n)
		default:
			return nil, nil, 0, sharedgroups.ErrInvalid
		}
	}
	if (after != nil && before != nil) || (before != nil && *before == 0) {
		return nil, nil, 0, sharedgroups.ErrInvalid
	}
	return
}

type GroupAction func(context.Context, *gin.Context, int64, string) (any, error)

func (h *SharedGroupHandler) Endpoint(action GroupAction, query bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
		defer cancel()
		if len(c.Request.Header.Values("Authorization")) != 1 {
			groupFailure(c, errGroupSession)
			return
		}
		if !query && c.Request.URL.RawQuery != "" {
			groupFailure(c, sharedgroups.ErrInvalid)
			return
		}
		uid, err := h.user(ctx, desktopBearer(c))
		if err != nil {
			groupFailure(c, err)
			return
		}
		if h.groups == nil {
			groupFailure(c, service.ErrServiceUnavailable)
			return
		}
		out, err := action(ctx, c, uid, c.Param("group_id"))
		if err != nil {
			groupFailure(c, err)
			return
		}
		if out == nil {
			out = gin.H{"ok": true}
		}
		c.JSON(http.StatusOK, out)
	}
}

func (h *SharedGroupHandler) List(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	rows, err := h.groups.List(ctx, uid)
	return gin.H{"groups": rows, "user_id": strconv.FormatInt(uid, 10)}, err
}

func (h *SharedGroupHandler) Create(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Name string `json:"name"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	gid, err := h.groups.Create(ctx, uid, body.Name)
	return gin.H{"group_id": gid}, err
}

func (h *SharedGroupHandler) Detail(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	return h.groups.Detail(ctx, uid, id)
}

func (h *SharedGroupHandler) Rename(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Name     string `json:"name"`
		Revision int64  `json:"expected_revision"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	return nil, h.groups.Rename(ctx, uid, id, body.Name, body.Revision)
}

func (h *SharedGroupHandler) Dissolve(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if !groupJSON(c, &body) || !body.Confirm {
		return nil, sharedgroups.ErrInvalid
	}
	return nil, h.groups.Dissolve(ctx, uid, id)
}

func (h *SharedGroupHandler) Invite(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Hours int `json:"expires_in_hours"`
		Uses  int `json:"max_uses"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	return h.groups.Invite(ctx, uid, id, body.Hours, body.Uses)
}

func (h *SharedGroupHandler) Invites(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	items, err := h.groups.Invites(ctx, uid, id)
	return gin.H{"invites": items}, err
}

func (h *SharedGroupHandler) Revoke(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	return nil, h.groups.Revoke(ctx, uid, id, c.Param("invite_id"))
}

func (h *SharedGroupHandler) Preview(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Token string `json:"token"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	return h.groups.Preview(ctx, uid, body.Token)
}

func (h *SharedGroupHandler) Accept(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Token string `json:"token"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	gid, err := h.groups.Accept(ctx, uid, body.Token)
	return gin.H{"group_id": gid}, err
}

func (h *SharedGroupHandler) RemoveMember(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	text := c.Param("user_id")
	target, err := strconv.ParseInt(text, 10, 64)
	if err != nil || target < 1 || strconv.FormatInt(target, 10) != text {
		return nil, sharedgroups.ErrInvalid
	}
	return nil, h.groups.RemoveMember(ctx, uid, id, target)
}

func (h *SharedGroupHandler) AddCompanion(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		sharedgroups.Profile
		Local string `json:"local_bot_id"`
	}
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	bot, err := h.groups.AddCompanion(ctx, uid, id, body.Local, body.Profile)
	return gin.H{"companion_id": bot}, err
}

func (h *SharedGroupHandler) EditCompanion(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body sharedgroups.Profile
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	return nil, h.groups.EditCompanion(ctx, uid, id, c.Param("companion_id"), body)
}

func (h *SharedGroupHandler) RemoveCompanion(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	return nil, h.groups.RemoveCompanion(ctx, uid, id, c.Param("companion_id"))
}

func (h *SharedGroupHandler) Messages(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	after, before, limit, err := groupPage(c.Request.URL.RawQuery)
	if err != nil {
		return nil, err
	}
	return h.groups.Messages(ctx, uid, id, after, before, limit)
}

func (h *SharedGroupHandler) Post(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body sharedgroups.Send
	if !groupJSON(c, &body) {
		return nil, sharedgroups.ErrInvalid
	}
	return h.groups.Post(ctx, uid, id, body)
}

func (h *SharedGroupHandler) Read(ctx context.Context, c *gin.Context, uid int64, id string) (any, error) {
	var body struct {
		Seq *int64 `json:"seq"`
	}
	if !groupJSON(c, &body) || body.Seq == nil {
		return nil, sharedgroups.ErrInvalid
	}
	return nil, h.groups.Read(ctx, uid, id, *body.Seq)
}
