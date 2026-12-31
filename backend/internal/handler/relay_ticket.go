package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const relayAudience = "https://relay.openmo.dev"
const relayTicketTTL = 45 * time.Second

var relayDeviceID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`)

type RelayTicketHandler struct {
	client  *redis.Client
	desktop *DesktopAuthHandler
	mobile  *MobileAuthHandler
}

func (h *Handlers) RelayTickets(client *redis.Client) *RelayTicketHandler {
	return &RelayTicketHandler{client, h.DesktopAuth(desktopauth.NewStore(client)), h.MobileAuth(mobileauth.NewStore(client))}
}

type relayGrant struct {
	DeviceID      string `json:"device_id"`
	PublicKey     string `json:"public_key"`
	Mobile        bool   `json:"mobile"`
	SessionDigest string `json:"session_digest"`
}

func relayDigest(s string) string {
	hash := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func relayKey(ticket string) string {
	return "openmo:relay:ticket:v1:" + relayDigest(ticket)
}

func validRelayKey(s string) bool {
	key, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return len(s) == 43 && err == nil && len(key) == 32
}

func (h *RelayTicketHandler) identity(c *gin.Context, grant relayGrant) (int64, bool) {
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
	if (!mobile && !strings.HasPrefix(token, "omd_")) || len(token) != 47 || !validRelayKey(token[4:]) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var input struct {
		DeviceID  string `json:"device_id"`
		PublicKey string `json:"public_key"`
	}
	if c.ShouldBindJSON(&input) != nil || !relayDeviceID.MatchString(input.DeviceID) || !validRelayKey(input.PublicKey) {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	grant := relayGrant{input.DeviceID, input.PublicKey, mobile, relayDigest(token)}
	id, ok := h.identity(c, grant)
	if !ok {
		return
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	ticket := "omrt_" + base64.RawURLEncoding.EncodeToString(secret[:])
	data, err := json.Marshal(grant)
	if err != nil || !h.client.SetNX(c.Request.Context(), relayKey(ticket), data, relayTicketTTL).Val() {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ticket": ticket, "account_id": strconv.FormatInt(id, 10), "audience": relayAudience, "expires_in": int(relayTicketTTL / time.Second)})
}

func (h *RelayTicketHandler) Redeem(c *gin.Context) {
	ticket := desktopBearer(c)
	secret, ok := strings.CutPrefix(ticket, "omrt_")
	if !ok || !validRelayKey(secret) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	data, err := h.client.GetDel(c.Request.Context(), relayKey(ticket)).Bytes()
	if errors.Is(err, redis.Nil) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var grant relayGrant
	if err != nil || json.Unmarshal(data, &grant) != nil || !relayDeviceID.MatchString(grant.DeviceID) || !validRelayKey(grant.PublicKey) {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	id, ok := h.identity(c, grant)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"account_id": strconv.FormatInt(id, 10), "device_id": grant.DeviceID, "public_key": grant.PublicKey, "audience": relayAudience})
}
