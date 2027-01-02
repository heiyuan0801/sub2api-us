package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/gin-gonic/gin"
)

func skillHubBearer(c *gin.Context) string {
	if len(c.Request.Header.Values("Authorization")) != 1 {
		return ""
	}
	return desktopBearer(c)
}

func (h *DesktopAuthHandler) IssueSkillHubTicket(c *gin.Context) {
	ticket, userID, err := h.store.IssueSkillHubTicket(c.Request.Context(), skillHubBearer(c), func(id desktopauth.Identity) error {
		_, err := h.profile(c, id)
		return err
	})
	if err != nil {
		desktopError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ticket": ticket, "account_id": strconv.FormatInt(userID, 10),
		"audience": desktopauth.SkillHubAudience, "scope": desktopauth.SkillHubScope,
		"expires_in": int(desktopauth.SkillHubTicketTTL / time.Second),
	})
}

func skillHubDisplayName(user desktopUser) string {
	name := strings.TrimSpace(user.Username)
	if strings.Contains(name, "@") || strings.EqualFold(name, strings.TrimSpace(user.Email)) ||
		utf8.RuneCountInString(name) > 64 || strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return ""
	}
	return name
}

func (h *DesktopAuthHandler) RedeemSkillHubTicket(c *gin.Context) {
	id, err := h.store.ConsumeSkillHubTicket(c.Request.Context(), skillHubBearer(c))
	if err != nil {
		desktopError(c, err)
		return
	}
	user, err := h.profile(c, id)
	if err != nil {
		desktopError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"account_id": strconv.FormatInt(id.UserID, 10), "display_name": skillHubDisplayName(user),
		"audience": desktopauth.SkillHubAudience, "scope": desktopauth.SkillHubScope,
	})
}
