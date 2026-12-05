package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// TeamHandler handles authenticated Team Workspace endpoints under /api/v1/teams.
type TeamHandler struct {
	teamService *service.TeamService
}

// NewTeamHandler creates a new TeamHandler.
func NewTeamHandler(teamService *service.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

func parsePositiveIDParam(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid "+param)
		return 0, false
	}
	return id, true
}

// ListTeams GET /api/v1/teams
func (h *TeamHandler) ListTeams(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	items, err := h.teamService.ListMyTeams(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

// CreateTeam POST /api/v1/teams
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	var req service.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	detail, err := h.teamService.CreateTeam(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// GetTeam GET /api/v1/teams/:id
func (h *TeamHandler) GetTeam(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	detail, err := h.teamService.GetTeam(c.Request.Context(), teamID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// UpdateTeam PUT /api/v1/teams/:id
func (h *TeamHandler) UpdateTeam(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req service.UpdateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	detail, err := h.teamService.UpdateTeam(c.Request.Context(), teamID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// DeleteTeam DELETE /api/v1/teams/:id
func (h *TeamHandler) DeleteTeam(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.teamService.DeleteTeam(c.Request.Context(), teamID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Team deleted"})
}

// CreateInvite POST /api/v1/teams/:id/invites
func (h *TeamHandler) CreateInvite(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req service.CreateTeamInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	invite, err := h.teamService.CreateInvite(c.Request.Context(), teamID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, invite)
}

// RevokeInvite DELETE /api/v1/teams/:id/invites/:inviteId
func (h *TeamHandler) RevokeInvite(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	inviteID, ok := parsePositiveIDParam(c, "inviteId")
	if !ok {
		return
	}
	if err := h.teamService.RevokeInvite(c.Request.Context(), teamID, inviteID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Invite revoked"})
}

// PreviewInvite GET /api/v1/teams/invites/:token
func (h *TeamHandler) PreviewInvite(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	preview, err := h.teamService.PreviewInvite(c.Request.Context(), c.Param("token"), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preview)
}

// AcceptInvite POST /api/v1/teams/invites/:token/accept
func (h *TeamHandler) AcceptInvite(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	detail, err := h.teamService.AcceptInvite(c.Request.Context(), c.Param("token"), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, detail)
}

// UpdateMember PUT /api/v1/teams/:id/members/:userId
func (h *TeamHandler) UpdateMember(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId")
	if !ok {
		return
	}
	var req service.UpdateTeamMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	member, err := h.teamService.UpdateMember(c.Request.Context(), teamID, targetUserID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, member)
}

// RemoveMember DELETE /api/v1/teams/:id/members/:userId
func (h *TeamHandler) RemoveMember(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	targetUserID, ok := parsePositiveIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.teamService.RemoveMember(c.Request.Context(), teamID, targetUserID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Member removed"})
}

// ListKeys GET /api/v1/teams/:id/keys
func (h *TeamHandler) ListKeys(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.teamService.ListTeamKeys(c.Request.Context(), teamID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

// CreateKey POST /api/v1/teams/:id/keys
func (h *TeamHandler) CreateKey(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	var req service.CreateTeamAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	key, err := h.teamService.CreateTeamKey(c.Request.Context(), teamID, subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, key)
}

// RevokeKey DELETE /api/v1/teams/:id/keys/:keyId
func (h *TeamHandler) RevokeKey(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	keyID, ok := parsePositiveIDParam(c, "keyId")
	if !ok {
		return
	}
	if err := h.teamService.RevokeTeamKey(c.Request.Context(), teamID, keyID, subject.UserID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Team API key revoked"})
}

// GetUsage GET /api/v1/teams/:id/usage
func (h *TeamHandler) GetUsage(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	teamID, ok := parsePositiveIDParam(c, "id")
	if !ok {
		return
	}
	summary, err := h.teamService.GetTeamUsage(c.Request.Context(), teamID, subject.UserID, c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}
