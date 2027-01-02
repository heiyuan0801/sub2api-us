package handler

import (
	"errors"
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
	if errors.Is(err, desktopauth.ErrSkillHubRateLimited) {
		c.Header("Retry-After", "60")
		c.AbortWithStatus(http.StatusTooManyRequests)
		return
	}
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
	digits := 0
	for _, r := range name {
		if unicode.IsDigit(r) {
			digits++
			if digits >= 7 {
				return ""
			}
		}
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
