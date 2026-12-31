package handler

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/relayticket"
	"github.com/gin-gonic/gin"
)

const relayAudience = "https://relay.openmo.dev"

var relayDeviceID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`)

type RelayTicketHandler struct {
	store   *relayticket.Store
	desktop *DesktopAuthHandler
	mobile  *MobileAuthHandler
}

func NewRelayTicketHandler(store *relayticket.Store, desktop *DesktopAuthHandler, mobile *MobileAuthHandler) *RelayTicketHandler {
	return &RelayTicketHandler{store: store, desktop: desktop, mobile: mobile}
}

func (h *RelayTicketHandler) identity(c *gin.Context, grant relayticket.Grant) (int64, bool) {
	ctx := c.Request.Context()
	if grant.Mobile {
		session, err := h.mobile.store.AccessSessionByDigest(ctx, grant.SessionDigest)
		if err == nil && (!mobileauth.HasScope(session.Scope, "devices") || session.DeviceID != grant.DeviceID) {
			c.AbortWithStatus(http.StatusForbidden)
			return 0, false
		}
		if err == nil {
			_, err = h.mobile.verifyActiveUser(c, session.UserID, session.TokenVersion)
		}
		if err != nil {
			if errors.Is(err, mobileauth.ErrUnauthorized) {
				c.AbortWithStatus(http.StatusUnauthorized)
			} else {
				c.AbortWithStatus(http.StatusServiceUnavailable)
			}
			return 0, false
		}
		return session.UserID, true
	}
	id, err := h.desktop.store.SessionByDigest(ctx, grant.SessionDigest)
	if err == nil {
		_, err = h.desktop.profile(c, id)
	}
	if err != nil {
		desktopError(c, err)
		return 0, false
	}
	return id.UserID, true
}

func (h *RelayTicketHandler) Issue(c *gin.Context) {
	token := desktopBearer(c)
	mobile := strings.HasPrefix(token, mobileauth.AccessPrefix)
	if (!mobile && !strings.HasPrefix(token, "omd_")) || len(token) != 47 || !relayticket.ValidKey(token[4:]) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var input struct {
		DeviceID  string `json:"device_id"`
		PublicKey string `json:"public_key"`
	}
	if c.ShouldBindJSON(&input) != nil || !relayDeviceID.MatchString(input.DeviceID) || !relayticket.ValidKey(input.PublicKey) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	grant := relayticket.Grant{DeviceID: input.DeviceID, PublicKey: input.PublicKey, Mobile: mobile, SessionDigest: relayticket.Digest(token)}
	id, ok := h.identity(c, grant)
	if !ok {
		return
	}
	ticket, err := h.store.Issue(c.Request.Context(), grant)
	if err != nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ticket": ticket, "account_id": strconv.FormatInt(id, 10), "audience": relayAudience, "expires_in": int(relayticket.Lifetime / time.Second)})
}

func (h *RelayTicketHandler) Redeem(c *gin.Context) {
	grant, err := h.store.Consume(c.Request.Context(), desktopBearer(c))
	if errors.Is(err, relayticket.ErrInvalid) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if err != nil || !relayDeviceID.MatchString(grant.DeviceID) {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	id, ok := h.identity(c, grant)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"account_id": strconv.FormatInt(id, 10), "device_id": grant.DeviceID, "public_key": grant.PublicKey, "audience": relayAudience})
}
