package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

func (h *RewardActivityHandler) PublicFestival(c *gin.Context) { h.festival(c, 0) }
func (h *RewardActivityHandler) MyFestival(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	h.festival(c, subject.UserID)
}
func (h *RewardActivityHandler) AdminFestival(c *gin.Context) { h.festival(c, -1) }
func (h *RewardActivityHandler) UpdateFestival(c *gin.Context) {
	var cfg service.FestivalConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "Invalid campaign time or amount format")
		return
	}
	if !response.ErrorFrom(c, h.service.SaveFestival(c.Request.Context(), cfg)) {
		q := c.Request.URL.Query()
		q.Set("key", cfg.Key)
		c.Request.URL.RawQuery = q.Encode()
		h.AdminFestival(c)
	}
}

func (h *RewardActivityHandler) festival(c *gin.Context, userID int64) {
	c.Header("Cache-Control", "private, no-store")
	ctx := service.WithCampaign(c.Request.Context(), c.Query("key"))
	if c.Query("visit") == "1" {
		ctx = service.WithFestivalContext(ctx, service.FestivalSignal{Visitor: c.GetHeader("X-Festival-Device")})
	}
	v, err := h.service.Festival(ctx, userID)
	if response.ErrorFrom(c, err) {
		return
	}
	if userID < 0 {
		response.Success(c, v)
		return
	}
	if !v.Config.Enabled {
		response.Success(c, gin.H{"disabled": true})
		return
	}
	v.Config.TotalCents = 0
	v.Config.DailyCents = 0
	if o := v.Config.Ops; o != nil {
		o.IPLimit = 0
		o.DeviceLimit = 0
		o.Warning = 0
		for i := range o.Days {
			o.Days[i].Budget = 0
			o.Days[i].Boost = 0
		}
	}
	v.Stats.Used = 0
	v.Stats.Today = 0
	v.Stats.Reserved = 0
	for i := range v.Config.Activities.Wheel.Prizes {
		v.Config.Activities.Wheel.Prizes[i].Weight = 0
	}
	response.Success(c, v)
}

func (h *RewardActivityHandler) FestivalActions(c *gin.Context) {
	sub, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var a service.FestivalAction
	if err := c.ShouldBindJSON(&a); err != nil {
		response.BadRequest(c, "Invalid holiday activity parameters")
		return
	}
	ctx := service.WithFestivalContext(c.Request.Context(), service.FestivalSignal{
		IP: resolveRegistrationClientIP(c), Device: c.GetHeader("X-Festival-Device"),
	})
	result, err := h.service.Participate(ctx, sub.UserID, a)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
func (h *RewardActivityHandler) FestivalUser(c *gin.Context) {
	sub, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	result, err := h.service.FestivalUser(c.Request.Context(), sub.UserID, c.Query("key"), c.Query("share"))
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
func (h *RewardActivityHandler) FestivalReport(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	page, _ := strconv.Atoi(c.Query("page"))
	result, err := h.service.FestivalReport(c.Request.Context(), service.FestivalQuery{Key: c.Query("key"), Page: page, Kind: strings.TrimSpace(c.Query("filter"))})
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}
