package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/group"
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"
	"github.com/Wei-Shaw/sub2api/ent/team"
	"github.com/Wei-Shaw/sub2api/ent/teaminvite"
	"github.com/Wei-Shaw/sub2api/ent/teammember"
	"github.com/Wei-Shaw/sub2api/ent/usagelog"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const (
	TeamRoleOwner  = "owner"
	TeamRoleAdmin  = "admin"
	TeamRoleMember = "member"

	TeamStatusActive  = "active"
	TeamStatusDeleted = "deleted"

	TeamInviteStatusPending  = "pending"
	TeamInviteStatusAccepted = "accepted"
	TeamInviteStatusRevoked  = "revoked"
	TeamInviteStatusExpired  = "expired"

	teamInviteTTL  = 7 * 24 * time.Hour
	maxTeamNameLen = 120
	maxTeamKeyName = 100
)

// TeamSummary represents a team in list views.
type TeamSummary struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	OwnerUserID   int64     `json:"owner_user_id"`
	MonthlyBudget float64   `json:"monthly_budget"`
	Status        string    `json:"status"`
	MyRole        string    `json:"my_role"`
	MyBudgetLimit float64   `json:"my_budget_limit"`
	MemberCount   int       `json:"member_count"`
	OwnerBalance  *float64  `json:"owner_balance,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TeamMemberView represents an active member of a team.
type TeamMemberView struct {
	ID          int64     `json:"id"`
	TeamID      int64     `json:"team_id"`
	UserID      int64     `json:"user_id"`
	Email       string    `json:"email"`
	Username    string    `json:"username"`
	Role        string    `json:"role"`
	BudgetLimit float64   `json:"budget_limit"`
	BudgetUsed  float64   `json:"budget_used"`
	Status      string    `json:"status"`
	JoinedAt    time.Time `json:"joined_at"`
}

// TeamInviteView represents an invitation to join a team.
type TeamInviteView struct {
	ID          int64     `json:"id"`
	TeamID      int64     `json:"team_id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	BudgetLimit float64   `json:"budget_limit"`
	Token       string    `json:"token"`
	Status      string    `json:"status"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// TeamInvitePreview is returned by GET /api/v1/teams/invites/:token.
type TeamInvitePreview struct {
	Token           string    `json:"token"`
	TeamID          int64     `json:"team_id"`
	TeamName        string    `json:"team_name"`
	InviterEmail    string    `json:"inviter_email"`
	InviterUsername string    `json:"inviter_username"`
	Email           string    `json:"email"`
	Role            string    `json:"role"`
	BudgetLimit     float64   `json:"budget_limit"`
	Status          string    `json:"status"`
	ExpiresAt       time.Time `json:"expires_at"`
	Expired         bool      `json:"expired"`
	EmailMatches    bool      `json:"email_matches"`
}

// TeamDetail includes full team metadata, active members, and (for managers) pending invites.
type TeamDetail struct {
	TeamSummary
	Members []TeamMemberView `json:"members"`
	Invites []TeamInviteView `json:"invites"`
}

// TeamAPIKeyView represents an API key scoped to a team workspace and attributed to a member.
type TeamAPIKeyView struct {
	ID             int64      `json:"id"`
	TeamID         int64      `json:"team_id"`
	MemberUserID   int64      `json:"member_user_id"`
	MemberEmail    string     `json:"member_email"`
	MemberUsername string     `json:"member_username"`
	Name           string     `json:"name"`
	Key            string     `json:"key"`
	GroupID        *int64     `json:"group_id"`
	GroupName      string     `json:"group_name"`
	Status         string     `json:"status"`
	Quota          float64    `json:"quota"`
	QuotaUsed      float64    `json:"quota_used"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// TeamMemberUsageRow represents per-member usage & savings within a team.
type TeamMemberUsageRow struct {
	UserID       int64   `json:"user_id"`
	Email        string  `json:"email"`
	Username     string  `json:"username"`
	Role         string  `json:"role"`
	Requests     int64   `json:"requests"`
	TotalTokens  int64   `json:"total_tokens"`
	TotalCost    float64 `json:"total_cost"`
	ActualCost   float64 `json:"actual_cost"`
	SavedCost    float64 `json:"saved_cost"`
	SavedPercent float64 `json:"saved_percent"`
	BudgetLimit  float64 `json:"budget_limit"`
	BudgetUsed   float64 `json:"budget_used"`
}

// TeamUsageSummary is returned by GET /api/v1/teams/:id/usage.
type TeamUsageSummary struct {
	TeamID        int64                `json:"team_id"`
	StartDate     string               `json:"start_date"`
	EndDate       string               `json:"end_date"`
	MonthlyBudget float64              `json:"monthly_budget"`
	TotalRequests int64                `json:"total_requests"`
	TotalTokens   int64                `json:"total_tokens"`
	TotalCost     float64              `json:"total_cost"`
	ActualCost    float64              `json:"actual_cost"`
	SavedCost     float64              `json:"saved_cost"`
	SavedPercent  float64              `json:"saved_percent"`
	Members       []TeamMemberUsageRow `json:"members"`
}

// Request payloads.
type CreateTeamRequest struct {
	Name          string  `json:"name"`
	MonthlyBudget float64 `json:"monthly_budget"`
}

type UpdateTeamRequest struct {
	Name          *string  `json:"name"`
	MonthlyBudget *float64 `json:"monthly_budget"`
}

type CreateTeamInviteRequest struct {
	Email       string  `json:"email"`
	Role        string  `json:"role"`
	BudgetLimit float64 `json:"budget_limit"`
}

type UpdateTeamMemberRequest struct {
	Role        *string  `json:"role"`
	BudgetLimit *float64 `json:"budget_limit"`
}

type CreateTeamAPIKeyRequest struct {
	Name         string  `json:"name"`
	GroupID      *int64  `json:"group_id"`
	Quota        float64 `json:"quota"`
	MemberUserID *int64  `json:"member_user_id"`
}

// TeamService implements lightweight team workspaces with shared owner balance,
// member budget caps, invite tokens, and per-member usage breakdown.
type TeamService struct {
	entClient            *dbent.Client
	userRepo             UserRepository
	groupRepo            GroupRepository
	authCacheInvalidator APIKeyAuthCacheInvalidator
	nowFn                func() time.Time
}

// NewTeamService constructs a TeamService.
func NewTeamService(
	entClient *dbent.Client,
	userRepo UserRepository,
	groupRepo GroupRepository,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
) *TeamService {
	return &TeamService{
		entClient:            entClient,
		userRepo:             userRepo,
		groupRepo:            groupRepo,
		authCacheInvalidator: authCacheInvalidator,
		nowFn:                time.Now,
	}
}

func (s *TeamService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn().UTC()
	}
	return time.Now().UTC()
}

func isTeamManager(role string) bool {
	return role == TeamRoleOwner || role == TeamRoleAdmin
}

func validateNonNegativeBudget(v float64, field string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return infraerrors.BadRequest("INVALID_BUDGET", fmt.Sprintf("%s must be a non-negative number", field))
	}
	return nil
}

// ListMyTeams returns all active teams the user belongs to.
func (s *TeamService) ListMyTeams(ctx context.Context, userID int64) ([]TeamSummary, error) {
	memberships, err := s.entClient.TeamMember.Query().
		Where(
			teammember.UserIDEQ(userID),
			teammember.StatusEQ(TeamStatusActive),
		).
		Order(dbent.Desc(teammember.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list user team memberships: %w", err)
	}
	if len(memberships) == 0 {
		return []TeamSummary{}, nil
	}

	teamIDs := make([]int64, 0, len(memberships))
	memberByTeam := make(map[int64]*dbent.TeamMember, len(memberships))
	for _, m := range memberships {
		teamIDs = append(teamIDs, m.TeamID)
		memberByTeam[m.TeamID] = m
	}

	teams, err := s.entClient.Team.Query().
		Where(
			team.IDIn(teamIDs...),
			team.StatusEQ(TeamStatusActive),
		).
		Order(dbent.Desc(team.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query teams: %w", err)
	}

	out := make([]TeamSummary, 0, len(teams))
	for _, t := range teams {
		m := memberByTeam[t.ID]
		count, _ := s.entClient.TeamMember.Query().
			Where(teammember.TeamIDEQ(t.ID), teammember.StatusEQ(TeamStatusActive)).
			Count(ctx)
		summary := TeamSummary{
			ID:            t.ID,
			Name:          t.Name,
			OwnerUserID:   t.OwnerUserID,
			MonthlyBudget: t.MonthlyBudget,
			Status:        t.Status,
			MyRole:        m.Role,
			MyBudgetLimit: m.BudgetLimit,
			MemberCount:   count,
			CreatedAt:     t.CreatedAt,
			UpdatedAt:     t.UpdatedAt,
		}
		if isTeamManager(m.Role) && s.userRepo != nil {
			if owner, oErr := s.userRepo.GetByID(ctx, t.OwnerUserID); oErr == nil && owner != nil {
				bal := owner.Balance
				summary.OwnerBalance = &bal
			}
		}
		out = append(out, summary)
	}
	return out, nil
}

// CreateTeam creates a new team workspace with userID as owner.
func (s *TeamService) CreateTeam(ctx context.Context, userID int64, req CreateTeamRequest) (*TeamDetail, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, infraerrors.BadRequest("INVALID_TEAM_NAME", "team name is required")
	}
	if utf8.RuneCountInString(name) > maxTeamNameLen {
		return nil, infraerrors.BadRequest("INVALID_TEAM_NAME", fmt.Sprintf("team name must be at most %d characters", maxTeamNameLen))
	}
	if err := validateNonNegativeBudget(req.MonthlyBudget, "monthly_budget"); err != nil {
		return nil, err
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create team tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := s.now()
	created, err := tx.Team.Create().
		SetName(name).
		SetOwnerUserID(userID).
		SetMonthlyBudget(req.MonthlyBudget).
		SetStatus(TeamStatusActive).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create team: %w", err)
	}

	_, err = tx.TeamMember.Create().
		SetTeamID(created.ID).
		SetUserID(userID).
		SetRole(TeamRoleOwner).
		SetBudgetLimit(0).
		SetStatus(TeamStatusActive).
		SetJoinedAt(now).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create owner membership: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit create team tx: %w", err)
	}

	return s.GetTeam(ctx, created.ID, userID)
}

func (s *TeamService) requireActiveTeamAndMember(ctx context.Context, teamID, userID int64) (*dbent.Team, *dbent.TeamMember, error) {
	t, err := s.entClient.Team.Query().
		Where(team.IDEQ(teamID), team.StatusEQ(TeamStatusActive)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, nil, infraerrors.NotFound("TEAM_NOT_FOUND", "team not found")
		}
		return nil, nil, fmt.Errorf("get team: %w", err)
	}

	m, err := s.entClient.TeamMember.Query().
		Where(
			teammember.TeamIDEQ(teamID),
			teammember.UserIDEQ(userID),
			teammember.StatusEQ(TeamStatusActive),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, nil, infraerrors.Forbidden("TEAM_ACCESS_DENIED", "you are not a member of this team")
		}
		return nil, nil, fmt.Errorf("get team member: %w", err)
	}
	return t, m, nil
}

// GetTeam returns full team details, active members, and (for owner/admin) pending invites.
func (s *TeamService) GetTeam(ctx context.Context, teamID, userID int64) (*TeamDetail, error) {
	t, me, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}

	members, err := s.entClient.TeamMember.Query().
		Where(teammember.TeamIDEQ(teamID), teammember.StatusEQ(TeamStatusActive)).
		Order(dbent.Asc(teammember.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query team members: %w", err)
	}

	// Sum budget_used across each member's team API keys (including soft-deleted keys).
	budgetUsedByMember, err := s.sumTeamKeyQuotaUsedByMember(ctx, teamID)
	if err != nil {
		return nil, err
	}

	memberViews := make([]TeamMemberView, 0, len(members))
	for _, m := range members {
		email, username := s.lookupUserIdentity(ctx, m.UserID)
		memberViews = append(memberViews, TeamMemberView{
			ID:          m.ID,
			TeamID:      m.TeamID,
			UserID:      m.UserID,
			Email:       email,
			Username:    username,
			Role:        m.Role,
			BudgetLimit: m.BudgetLimit,
			BudgetUsed:  budgetUsedByMember[m.UserID],
			Status:      m.Status,
			JoinedAt:    m.JoinedAt,
		})
	}

	inviteViews := []TeamInviteView{}
	if isTeamManager(me.Role) {
		now := s.now()
		invites, invErr := s.entClient.TeamInvite.Query().
			Where(
				teaminvite.TeamIDEQ(teamID),
				teaminvite.StatusEQ(TeamInviteStatusPending),
			).
			Order(dbent.Desc(teaminvite.FieldCreatedAt)).
			All(ctx)
		if invErr != nil {
			return nil, fmt.Errorf("query team invites: %w", invErr)
		}
		for _, inv := range invites {
			if inv.ExpiresAt.Before(now) {
				continue
			}
			inviteViews = append(inviteViews, TeamInviteView{
				ID:          inv.ID,
				TeamID:      inv.TeamID,
				Email:       inv.Email,
				Role:        inv.Role,
				BudgetLimit: inv.BudgetLimit,
				Token:       inv.Token,
				Status:      inv.Status,
				ExpiresAt:   inv.ExpiresAt,
				CreatedAt:   inv.CreatedAt,
			})
		}
	}

	detail := &TeamDetail{
		TeamSummary: TeamSummary{
			ID:            t.ID,
			Name:          t.Name,
			OwnerUserID:   t.OwnerUserID,
			MonthlyBudget: t.MonthlyBudget,
			Status:        t.Status,
			MyRole:        me.Role,
			MyBudgetLimit: me.BudgetLimit,
			MemberCount:   len(memberViews),
			CreatedAt:     t.CreatedAt,
			UpdatedAt:     t.UpdatedAt,
		},
		Members: memberViews,
		Invites: inviteViews,
	}
	if isTeamManager(me.Role) && s.userRepo != nil {
		if owner, oErr := s.userRepo.GetByID(ctx, t.OwnerUserID); oErr == nil && owner != nil {
			bal := owner.Balance
			detail.OwnerBalance = &bal
		}
	}
	return detail, nil
}

// UpdateTeam allows owner/admin to update team name and monthly budget.
func (s *TeamService) UpdateTeam(ctx context.Context, teamID, userID int64, req UpdateTeamRequest) (*TeamDetail, error) {
	t, me, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	if !isTeamManager(me.Role) {
		return nil, infraerrors.Forbidden("TEAM_FORBIDDEN", "only team owner or admin can update team settings")
	}

	upd := s.entClient.Team.UpdateOneID(t.ID).SetUpdatedAt(s.now())
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || utf8.RuneCountInString(name) > maxTeamNameLen {
			return nil, infraerrors.BadRequest("INVALID_TEAM_NAME", fmt.Sprintf("team name must be 1-%d characters", maxTeamNameLen))
		}
		upd = upd.SetName(name)
	}
	if req.MonthlyBudget != nil {
		if err := validateNonNegativeBudget(*req.MonthlyBudget, "monthly_budget"); err != nil {
			return nil, err
		}
		upd = upd.SetMonthlyBudget(*req.MonthlyBudget)
	}
	if _, err := upd.Save(ctx); err != nil {
		return nil, fmt.Errorf("update team: %w", err)
	}
	return s.GetTeam(ctx, teamID, userID)
}

// DeleteTeam deletes a team (owner only), revoking all team API keys and pending invites.
func (s *TeamService) DeleteTeam(ctx context.Context, teamID, userID int64) error {
	t, me, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return err
	}
	if me.Role != TeamRoleOwner {
		return infraerrors.Forbidden("TEAM_OWNER_REQUIRED", "only the team owner can delete the team")
	}

	// Revoke all active/non-deleted team API keys first and collect raw keys for cache invalidation.
	teamKeys, err := s.entClient.APIKey.Query().
		Where(apikey.TeamIDEQ(t.ID)).
		All(ctx)
	if err != nil {
		return fmt.Errorf("query team api keys for deletion: %w", err)
	}
	now := s.now()
	for _, k := range teamKeys {
		rawKey := k.Key
		tombstone := fmt.Sprintf("__deleted__%d__%d", k.ID, now.UnixNano())
		if _, err := s.entClient.APIKey.UpdateOneID(k.ID).
			SetKey(tombstone).
			SetStatus(StatusDisabled).
			SetDeletedAt(now).
			Save(ctx); err != nil {
			return fmt.Errorf("revoke team api key %d: %w", k.ID, err)
		}
		if s.authCacheInvalidator != nil && rawKey != "" {
			s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, rawKey)
		}
	}

	_, _ = s.entClient.TeamInvite.Update().
		Where(teaminvite.TeamIDEQ(t.ID), teaminvite.StatusEQ(TeamInviteStatusPending)).
		SetStatus(TeamInviteStatusRevoked).
		SetUpdatedAt(now).
		Save(ctx)

	_, err = s.entClient.Team.UpdateOneID(t.ID).
		SetStatus(TeamStatusDeleted).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("mark team deleted: %w", err)
	}
	return nil
}

// CreateInvite creates a 7-day tokenized invite for an email address.
func (s *TeamService) CreateInvite(ctx context.Context, teamID, userID int64, req CreateTeamInviteRequest) (*TeamInviteView, error) {
	t, me, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}
	if !isTeamManager(me.Role) {
		return nil, infraerrors.Forbidden("TEAM_FORBIDDEN", "only team owner or admin can invite members")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	addr, mailErr := mail.ParseAddress(email)
	if email == "" || mailErr != nil || addr == nil || !strings.EqualFold(addr.Address, email) {
		return nil, infraerrors.BadRequest("INVALID_EMAIL", "a valid email address is required")
	}

	role := strings.ToLower(strings.TrimSpace(req.Role))
	if role == "" {
		role = TeamRoleMember
	}
	if role != TeamRoleMember && role != TeamRoleAdmin {
		return nil, infraerrors.BadRequest("INVALID_ROLE", "invite role must be member or admin")
	}
	if role == TeamRoleAdmin && me.Role != TeamRoleOwner {
		return nil, infraerrors.Forbidden("TEAM_OWNER_REQUIRED", "only the team owner can invite an admin")
	}
	if err := validateNonNegativeBudget(req.BudgetLimit, "budget_limit"); err != nil {
		return nil, err
	}

	// Prevent inviting someone who is already an active member of this team.
	if s.userRepo != nil {
		if existingUser, uErr := s.userRepo.GetByEmail(ctx, email); uErr == nil && existingUser != nil {
			alreadyMember, _ := s.entClient.TeamMember.Query().
				Where(
					teammember.TeamIDEQ(t.ID),
					teammember.UserIDEQ(existingUser.ID),
					teammember.StatusEQ(TeamStatusActive),
				).Exist(ctx)
			if alreadyMember {
				return nil, infraerrors.Conflict("ALREADY_TEAM_MEMBER", "this user is already a member of the team")
			}
		}
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("generate invite token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)

	now := s.now()
	inv, err := s.entClient.TeamInvite.Create().
		SetTeamID(t.ID).
		SetInviterUserID(userID).
		SetEmail(email).
		SetRole(role).
		SetBudgetLimit(req.BudgetLimit).
		SetToken(token).
		SetStatus(TeamInviteStatusPending).
		SetExpiresAt(now.Add(teamInviteTTL)).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create team invite: %w", err)
	}

	return &TeamInviteView{
		ID:          inv.ID,
		TeamID:      inv.TeamID,
		Email:       inv.Email,
		Role:        inv.Role,
		BudgetLimit: inv.BudgetLimit,
		Token:       inv.Token,
		Status:      inv.Status,
		ExpiresAt:   inv.ExpiresAt,
		CreatedAt:   inv.CreatedAt,
	}, nil
}

// RevokeInvite revokes a pending team invitation.
func (s *TeamService) RevokeInvite(ctx context.Context, teamID, inviteID, userID int64) error {
	_, me, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return err
	}
	if !isTeamManager(me.Role) {
		return infraerrors.Forbidden("TEAM_FORBIDDEN", "only team owner or admin can revoke invites")
	}

	inv, err := s.entClient.TeamInvite.Query().
		Where(teaminvite.IDEQ(inviteID), teaminvite.TeamIDEQ(teamID)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return infraerrors.NotFound("INVITE_NOT_FOUND", "invite not found")
		}
		return fmt.Errorf("get invite: %w", err)
	}
	if inv.Status != TeamInviteStatusPending {
		return infraerrors.BadRequest("INVITE_NOT_PENDING", "invite is no longer pending")
	}
	_, err = s.entClient.TeamInvite.UpdateOneID(inv.ID).
		SetStatus(TeamInviteStatusRevoked).
		SetUpdatedAt(s.now()).
		Save(ctx)
	return err
}

// PreviewInvite returns invite metadata for an authenticated user viewing an invite link.
func (s *TeamService) PreviewInvite(ctx context.Context, token string, userID int64) (*TeamInvitePreview, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, infraerrors.BadRequest("INVALID_INVITE_TOKEN", "invite token is required")
	}
	inv, err := s.entClient.TeamInvite.Query().
		Where(teaminvite.TokenEQ(token)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("INVITE_NOT_FOUND", "invite not found")
		}
		return nil, fmt.Errorf("query invite: %w", err)
	}

	t, err := s.entClient.Team.Query().
		Where(team.IDEQ(inv.TeamID), team.StatusEQ(TeamStatusActive)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("TEAM_NOT_FOUND", "team is no longer active")
		}
		return nil, fmt.Errorf("query invite team: %w", err)
	}

	inviterEmail, inviterUsername := s.lookupUserIdentity(ctx, inv.InviterUserID)
	viewerEmail, _ := s.lookupUserIdentity(ctx, userID)
	now := s.now()
	expired := inv.ExpiresAt.Before(now) || inv.Status == TeamInviteStatusExpired

	return &TeamInvitePreview{
		Token:           inv.Token,
		TeamID:          t.ID,
		TeamName:        t.Name,
		InviterEmail:    inviterEmail,
		InviterUsername: inviterUsername,
		Email:           inv.Email,
		Role:            inv.Role,
		BudgetLimit:     inv.BudgetLimit,
		Status:          inv.Status,
		ExpiresAt:       inv.ExpiresAt,
		Expired:         expired,
		EmailMatches:    strings.EqualFold(strings.TrimSpace(viewerEmail), strings.TrimSpace(inv.Email)),
	}, nil
}

// AcceptInvite validates email match, pending status, and expiry, then joins the user to the team.
func (s *TeamService) AcceptInvite(ctx context.Context, token string, userID int64) (*TeamDetail, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, infraerrors.BadRequest("INVALID_INVITE_TOKEN", "invite token is required")
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	inv, err := s.entClient.TeamInvite.Query().
		Where(teaminvite.TokenEQ(token)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("INVITE_NOT_FOUND", "invite not found")
		}
		return nil, fmt.Errorf("get invite: %w", err)
	}

	t, err := s.entClient.Team.Query().
		Where(team.IDEQ(inv.TeamID), team.StatusEQ(TeamStatusActive)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("TEAM_NOT_FOUND", "team is no longer active")
		}
		return nil, fmt.Errorf("get team: %w", err)
	}

	now := s.now()
	if inv.Status != TeamInviteStatusPending {
		return nil, infraerrors.BadRequest("INVITE_NOT_PENDING", fmt.Sprintf("invite has already been %s", inv.Status))
	}
	if inv.ExpiresAt.Before(now) {
		_, _ = s.entClient.TeamInvite.UpdateOneID(inv.ID).
			SetStatus(TeamInviteStatusExpired).
			SetUpdatedAt(now).
			Save(ctx)
		return nil, infraerrors.BadRequest("INVITE_EXPIRED", "invite link has expired")
	}
	if !strings.EqualFold(strings.TrimSpace(user.Email), strings.TrimSpace(inv.Email)) {
		return nil, infraerrors.Forbidden("INVITE_EMAIL_MISMATCH", "signed-in account email does not match this invitation")
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin accept invite tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Mark invite accepted atomically only if still pending.
	updatedCount, err := tx.TeamInvite.Update().
		Where(teaminvite.IDEQ(inv.ID), teaminvite.StatusEQ(TeamInviteStatusPending)).
		SetStatus(TeamInviteStatusAccepted).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("mark invite accepted: %w", err)
	}
	if updatedCount == 0 {
		return nil, infraerrors.BadRequest("INVITE_NOT_PENDING", "invite is no longer pending")
	}

	existingMember, mErr := tx.TeamMember.Query().
		Where(teammember.TeamIDEQ(t.ID), teammember.UserIDEQ(userID)).
		Only(ctx)
	if mErr != nil && !dbent.IsNotFound(mErr) {
		return nil, fmt.Errorf("check existing team membership: %w", mErr)
	}
	if existingMember != nil {
		if _, err := tx.TeamMember.UpdateOneID(existingMember.ID).
			SetRole(inv.Role).
			SetBudgetLimit(inv.BudgetLimit).
			SetStatus(TeamStatusActive).
			SetJoinedAt(now).
			SetUpdatedAt(now).
			Save(ctx); err != nil {
			return nil, fmt.Errorf("reactivate team membership: %w", err)
		}
	} else {
		if _, err := tx.TeamMember.Create().
			SetTeamID(t.ID).
			SetUserID(userID).
			SetRole(inv.Role).
			SetBudgetLimit(inv.BudgetLimit).
			SetStatus(TeamStatusActive).
			SetJoinedAt(now).
			SetCreatedAt(now).
			SetUpdatedAt(now).
			Save(ctx); err != nil {
			return nil, fmt.Errorf("create team membership: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit accept invite tx: %w", err)
	}

	return s.GetTeam(ctx, t.ID, userID)
}

// UpdateMember updates a team member's role (owner only) and/or budget_limit (owner/admin).
func (s *TeamService) UpdateMember(ctx context.Context, teamID, targetUserID, actorUserID int64, req UpdateTeamMemberRequest) (*TeamMemberView, error) {
	_, actor, err := s.requireActiveTeamAndMember(ctx, teamID, actorUserID)
	if err != nil {
		return nil, err
	}
	if !isTeamManager(actor.Role) {
		return nil, infraerrors.Forbidden("TEAM_FORBIDDEN", "only team owner or admin can update members")
	}

	target, err := s.entClient.TeamMember.Query().
		Where(
			teammember.TeamIDEQ(teamID),
			teammember.UserIDEQ(targetUserID),
			teammember.StatusEQ(TeamStatusActive),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("TEAM_MEMBER_NOT_FOUND", "team member not found")
		}
		return nil, fmt.Errorf("get target member: %w", err)
	}

	upd := s.entClient.TeamMember.UpdateOneID(target.ID).SetUpdatedAt(s.now())
	if req.Role != nil {
		if actor.Role != TeamRoleOwner {
			return nil, infraerrors.Forbidden("TEAM_OWNER_REQUIRED", "only the team owner can change member roles")
		}
		if target.Role == TeamRoleOwner {
			return nil, infraerrors.BadRequest("CANNOT_CHANGE_OWNER_ROLE", "cannot change the team owner's role")
		}
		role := strings.ToLower(strings.TrimSpace(*req.Role))
		if role != TeamRoleAdmin && role != TeamRoleMember {
			return nil, infraerrors.BadRequest("INVALID_ROLE", "role must be admin or member")
		}
		upd = upd.SetRole(role)
	}
	if req.BudgetLimit != nil {
		if actor.Role == TeamRoleAdmin && target.Role != TeamRoleMember {
			return nil, infraerrors.Forbidden("TEAM_FORBIDDEN", "admins can only adjust member budget limits")
		}
		if err := validateNonNegativeBudget(*req.BudgetLimit, "budget_limit"); err != nil {
			return nil, err
		}
		upd = upd.SetBudgetLimit(*req.BudgetLimit)
	}

	updated, err := upd.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update team member: %w", err)
	}

	usedByMember, _ := s.sumTeamKeyQuotaUsedByMember(ctx, teamID)
	email, username := s.lookupUserIdentity(ctx, updated.UserID)
	return &TeamMemberView{
		ID:          updated.ID,
		TeamID:      updated.TeamID,
		UserID:      updated.UserID,
		Email:       email,
		Username:    username,
		Role:        updated.Role,
		BudgetLimit: updated.BudgetLimit,
		BudgetUsed:  usedByMember[updated.UserID],
		Status:      updated.Status,
		JoinedAt:    updated.JoinedAt,
	}, nil
}

// RemoveMember removes a member from the team (or lets a non-owner leave) and revokes all their team API keys.
func (s *TeamService) RemoveMember(ctx context.Context, teamID, targetUserID, actorUserID int64) error {
	_, actor, err := s.requireActiveTeamAndMember(ctx, teamID, actorUserID)
	if err != nil {
		return err
	}

	target, err := s.entClient.TeamMember.Query().
		Where(
			teammember.TeamIDEQ(teamID),
			teammember.UserIDEQ(targetUserID),
			teammember.StatusEQ(TeamStatusActive),
		).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return infraerrors.NotFound("TEAM_MEMBER_NOT_FOUND", "team member not found")
		}
		return fmt.Errorf("get target member: %w", err)
	}

	if target.Role == TeamRoleOwner {
		return infraerrors.BadRequest("CANNOT_REMOVE_OWNER", "team owner cannot be removed; delete the team instead")
	}

	isSelf := target.UserID == actor.UserID
	if !isSelf {
		if actor.Role == TeamRoleMember {
			return infraerrors.Forbidden("TEAM_FORBIDDEN", "members can only remove themselves")
		}
		if actor.Role == TeamRoleAdmin && target.Role == TeamRoleAdmin {
			return infraerrors.Forbidden("TEAM_OWNER_REQUIRED", "only the team owner can remove another admin")
		}
	}

	// Revoke all team API keys attributed to this member.
	memberKeys, err := s.entClient.APIKey.Query().
		Where(
			apikey.TeamIDEQ(teamID),
			apikey.MemberUserIDEQ(target.UserID),
		).
		All(ctx)
	if err != nil {
		return fmt.Errorf("query member team keys: %w", err)
	}
	now := s.now()
	for _, k := range memberKeys {
		rawKey := k.Key
		tombstone := fmt.Sprintf("__deleted__%d__%d", k.ID, now.UnixNano())
		if _, err := s.entClient.APIKey.UpdateOneID(k.ID).
			SetKey(tombstone).
			SetStatus(StatusDisabled).
			SetDeletedAt(now).
			Save(ctx); err != nil {
			return fmt.Errorf("revoke member api key %d: %w", k.ID, err)
		}
		if s.authCacheInvalidator != nil && rawKey != "" {
			s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, rawKey)
		}
	}

	_, err = s.entClient.TeamMember.UpdateOneID(target.ID).
		SetStatus("removed").
		SetUpdatedAt(now).
		Save(ctx)
	return err
}

// ListTeamKeys returns team API keys: all keys for owner/admin, own keys only for member.
func (s *TeamService) ListTeamKeys(ctx context.Context, teamID, userID int64) ([]TeamAPIKeyView, error) {
	_, actor, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}

	q := s.entClient.APIKey.Query().Where(apikey.TeamIDEQ(teamID))
	if !isTeamManager(actor.Role) {
		q = q.Where(apikey.MemberUserIDEQ(actor.UserID))
	}
	keys, err := q.Order(dbent.Desc(apikey.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list team api keys: %w", err)
	}

	groupNames := s.loadGroupNameMap(ctx, keys)
	out := make([]TeamAPIKeyView, 0, len(keys))
	for _, k := range keys {
		memberID := int64(0)
		if k.MemberUserID != nil {
			memberID = *k.MemberUserID
		}
		email, username := s.lookupUserIdentity(ctx, memberID)
		gName := ""
		if k.GroupID != nil {
			gName = groupNames[*k.GroupID]
		}
		out = append(out, TeamAPIKeyView{
			ID:             k.ID,
			TeamID:         teamID,
			MemberUserID:   memberID,
			MemberEmail:    email,
			MemberUsername: username,
			Name:           k.Name,
			Key:            k.Key,
			GroupID:        k.GroupID,
			GroupName:      gName,
			Status:         k.Status,
			Quota:          k.Quota,
			QuotaUsed:      k.QuotaUsed,
			LastUsedAt:     k.LastUsedAt,
			CreatedAt:      k.CreatedAt,
		})
	}
	return out, nil
}

// CreateTeamKey creates an API key billed against the team owner's shared balance pool,
// attributed to the target member, and strictly bounded by the member's budget_limit.
func (s *TeamService) CreateTeamKey(ctx context.Context, teamID, actorUserID int64, req CreateTeamAPIKeyRequest) (*TeamAPIKeyView, error) {
	t, actor, err := s.requireActiveTeamAndMember(ctx, teamID, actorUserID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > maxTeamKeyName {
		return nil, infraerrors.BadRequest("INVALID_KEY_NAME", fmt.Sprintf("key name must be 1-%d characters", maxTeamKeyName))
	}
	if err := validateNonNegativeBudget(req.Quota, "quota"); err != nil {
		return nil, err
	}

	targetMember := actor
	if req.MemberUserID != nil && *req.MemberUserID != actor.UserID {
		if !isTeamManager(actor.Role) {
			return nil, infraerrors.Forbidden("TEAM_FORBIDDEN", "members can only create keys for themselves")
		}
		found, mErr := s.entClient.TeamMember.Query().
			Where(
				teammember.TeamIDEQ(teamID),
				teammember.UserIDEQ(*req.MemberUserID),
				teammember.StatusEQ(TeamStatusActive),
			).
			Only(ctx)
		if mErr != nil {
			if dbent.IsNotFound(mErr) {
				return nil, infraerrors.NotFound("TEAM_MEMBER_NOT_FOUND", "target member not found in team")
			}
			return nil, fmt.Errorf("get target member: %w", mErr)
		}
		targetMember = found
	}

	// Enforce per-member budget limit across ALL team keys (including revoked/soft-deleted
	// keys' historical QuotaUsed) so a member cannot bypass their cap by revoking spent keys.
	if targetMember.BudgetLimit > 0 {
		if req.Quota <= 0 {
			return nil, infraerrors.BadRequest("TEAM_BUDGET_EXCEEDED", fmt.Sprintf("key quota must be > 0 and within member budget limit ($%.2f)", targetMember.BudgetLimit))
		}
		existingKeys, kErr := s.entClient.APIKey.Query().
			Where(
				apikey.TeamIDEQ(teamID),
				apikey.MemberUserIDEQ(targetMember.UserID),
			).
			All(mixins.SkipSoftDelete(ctx))
		if kErr != nil {
			return nil, fmt.Errorf("check member team key quotas: %w", kErr)
		}
		var committedBudget float64
		for _, k := range existingKeys {
			if k.DeletedAt == nil && k.Status == StatusActive {
				committedBudget += math.Max(k.Quota, k.QuotaUsed)
			} else {
				committedBudget += k.QuotaUsed
			}
		}
		if committedBudget+req.Quota > targetMember.BudgetLimit+1e-6 {
			remaining := math.Max(0, targetMember.BudgetLimit-committedBudget)
			return nil, infraerrors.BadRequest("TEAM_BUDGET_EXCEEDED", fmt.Sprintf("requested quota ($%.2f) exceeds remaining member budget ($%.2f of $%.2f)", req.Quota, remaining, targetMember.BudgetLimit))
		}
	}

	// Validate optional group binding against the team owner's permissions (since gateway bills owner).
	var groupName string
	if req.GroupID != nil && *req.GroupID > 0 {
		if s.groupRepo != nil {
			g, gErr := s.groupRepo.GetByID(ctx, *req.GroupID)
			if gErr != nil || g == nil || g.Status != StatusActive {
				return nil, infraerrors.NotFound("GROUP_NOT_FOUND", "selected group is not available")
			}
			if s.userRepo != nil {
				owner, oErr := s.userRepo.GetByID(ctx, t.OwnerUserID)
				if oErr != nil {
					return nil, fmt.Errorf("get team owner: %w", oErr)
				}
				if !owner.CanBindGroup(g.ID, g.IsExclusive) {
					return nil, ErrGroupNotAllowed
				}
			}
			groupName = g.Name
		}
	}

	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return nil, fmt.Errorf("generate api key: %w", err)
	}
	rawKey := "sk-" + hex.EncodeToString(keyBytes)

	createOp := s.entClient.APIKey.Create().
		SetUserID(t.OwnerUserID).
		SetTeamID(t.ID).
		SetMemberUserID(targetMember.UserID).
		SetKey(rawKey).
		SetName(name).
		SetStatus(StatusActive).
		SetQuota(req.Quota)
	if req.GroupID != nil && *req.GroupID > 0 {
		createOp = createOp.SetGroupID(*req.GroupID)
	}
	created, err := createOp.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create team api key: %w", err)
	}

	email, username := s.lookupUserIdentity(ctx, targetMember.UserID)
	return &TeamAPIKeyView{
		ID:             created.ID,
		TeamID:         t.ID,
		MemberUserID:   targetMember.UserID,
		MemberEmail:    email,
		MemberUsername: username,
		Name:           created.Name,
		Key:            created.Key,
		GroupID:        created.GroupID,
		GroupName:      groupName,
		Status:         created.Status,
		Quota:          created.Quota,
		QuotaUsed:      created.QuotaUsed,
		LastUsedAt:     created.LastUsedAt,
		CreatedAt:      created.CreatedAt,
	}, nil
}

// RevokeTeamKey revokes & tombstones a team API key (owner/admin any team key; member own keys only).
func (s *TeamService) RevokeTeamKey(ctx context.Context, teamID, keyID, actorUserID int64) error {
	_, actor, err := s.requireActiveTeamAndMember(ctx, teamID, actorUserID)
	if err != nil {
		return err
	}

	k, err := s.entClient.APIKey.Query().
		Where(apikey.IDEQ(keyID), apikey.TeamIDEQ(teamID)).
		Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return ErrAPIKeyNotFound
		}
		return fmt.Errorf("get team api key: %w", err)
	}

	if !isTeamManager(actor.Role) {
		if k.MemberUserID == nil || *k.MemberUserID != actor.UserID {
			return infraerrors.Forbidden("TEAM_FORBIDDEN", "members can only revoke their own team API keys")
		}
	}

	rawKey := k.Key
	now := s.now()
	tombstone := fmt.Sprintf("__deleted__%d__%d", k.ID, now.UnixNano())
	if _, err := s.entClient.APIKey.UpdateOneID(k.ID).
		SetKey(tombstone).
		SetStatus(StatusDisabled).
		SetDeletedAt(now).
		Save(ctx); err != nil {
		return fmt.Errorf("revoke team api key: %w", err)
	}
	if s.authCacheInvalidator != nil && rawKey != "" {
		s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, rawKey)
	}
	return nil
}

// GetTeamUsage aggregates per-member usage & savings from usage_logs across all keys belonging to teamID.
func (s *TeamService) GetTeamUsage(ctx context.Context, teamID, userID int64, startDateStr, endDateStr string) (*TeamUsageSummary, error) {
	t, actor, err := s.requireActiveTeamAndMember(ctx, teamID, userID)
	if err != nil {
		return nil, err
	}

	startTime, endExclusive, startLabel, endLabel, err := parseTeamUsageDateRange(s.now(), startDateStr, endDateStr)
	if err != nil {
		return nil, err
	}

	members, err := s.entClient.TeamMember.Query().
		Where(teammember.TeamIDEQ(teamID), teammember.StatusEQ(TeamStatusActive)).
		Order(dbent.Asc(teammember.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query team members: %w", err)
	}

	// Include soft-deleted team keys so historical usage from revoked keys is preserved.
	allKeys, err := s.entClient.APIKey.Query().
		Where(apikey.TeamIDEQ(teamID)).
		All(mixins.SkipSoftDelete(ctx))
	if err != nil {
		return nil, fmt.Errorf("query team keys for usage: %w", err)
	}

	keyToMember := make(map[int64]int64, len(allKeys))
	keyIDs := make([]int64, 0, len(allKeys))
	quotaUsedByMember := make(map[int64]float64)
	for _, k := range allKeys {
		memberID := t.OwnerUserID
		if k.MemberUserID != nil {
			memberID = *k.MemberUserID
		}
		if !isTeamManager(actor.Role) && memberID != actor.UserID {
			continue
		}
		keyToMember[k.ID] = memberID
		keyIDs = append(keyIDs, k.ID)
		quotaUsedByMember[memberID] += k.QuotaUsed
	}

	type memberAgg struct {
		requests    int64
		totalTokens int64
		totalCost   float64
		actualCost  float64
	}
	aggByMember := make(map[int64]*memberAgg)

	if len(keyIDs) > 0 {
		logs, lErr := s.entClient.UsageLog.Query().
			Where(
				usagelog.APIKeyIDIn(keyIDs...),
				usagelog.CreatedAtGTE(startTime),
				usagelog.CreatedAtLT(endExclusive),
			).
			All(ctx)
		if lErr != nil {
			return nil, fmt.Errorf("query team usage logs: %w", lErr)
		}
		for _, log := range logs {
			memberID, ok := keyToMember[log.APIKeyID]
			if !ok {
				continue
			}
			agg := aggByMember[memberID]
			if agg == nil {
				agg = &memberAgg{}
				aggByMember[memberID] = agg
			}
			agg.requests++
			agg.totalTokens += int64(log.InputTokens + log.OutputTokens + log.CacheCreationTokens + log.CacheReadTokens)
			agg.totalCost += log.TotalCost
			agg.actualCost += log.ActualCost
		}
	}

	rows := make([]TeamMemberUsageRow, 0, len(members))
	var (
		totalRequests int64
		totalTokens   int64
		totalCost     float64
		actualCost    float64
	)

	seenUsers := make(map[int64]bool, len(members))
	for _, m := range members {
		if !isTeamManager(actor.Role) && m.UserID != actor.UserID {
			continue
		}
		seenUsers[m.UserID] = true
		agg := aggByMember[m.UserID]
		if agg == nil {
			agg = &memberAgg{}
		}
		saved, savedPct := usagestats.ComputeSavings(agg.totalCost, agg.actualCost)
		email, username := s.lookupUserIdentity(ctx, m.UserID)
		rows = append(rows, TeamMemberUsageRow{
			UserID:       m.UserID,
			Email:        email,
			Username:     username,
			Role:         m.Role,
			Requests:     agg.requests,
			TotalTokens:  agg.totalTokens,
			TotalCost:    agg.totalCost,
			ActualCost:   agg.actualCost,
			SavedCost:    saved,
			SavedPercent: savedPct,
			BudgetLimit:  m.BudgetLimit,
			BudgetUsed:   quotaUsedByMember[m.UserID],
		})
		totalRequests += agg.requests
		totalTokens += agg.totalTokens
		totalCost += agg.totalCost
		actualCost += agg.actualCost
	}

	// Include historical usage from former members for owner/admin visibility.
	if isTeamManager(actor.Role) {
		for memberID, agg := range aggByMember {
			if seenUsers[memberID] {
				continue
			}
			saved, savedPct := usagestats.ComputeSavings(agg.totalCost, agg.actualCost)
			email, username := s.lookupUserIdentity(ctx, memberID)
			rows = append(rows, TeamMemberUsageRow{
				UserID:       memberID,
				Email:        email,
				Username:     username,
				Role:         "removed",
				Requests:     agg.requests,
				TotalTokens:  agg.totalTokens,
				TotalCost:    agg.totalCost,
				ActualCost:   agg.actualCost,
				SavedCost:    saved,
				SavedPercent: savedPct,
				BudgetLimit:  0,
				BudgetUsed:   quotaUsedByMember[memberID],
			})
			totalRequests += agg.requests
			totalTokens += agg.totalTokens
			totalCost += agg.totalCost
			actualCost += agg.actualCost
		}
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].ActualCost != rows[j].ActualCost {
			return rows[i].ActualCost > rows[j].ActualCost
		}
		return rows[i].UserID < rows[j].UserID
	})

	totalSaved, totalSavedPct := usagestats.ComputeSavings(totalCost, actualCost)
	return &TeamUsageSummary{
		TeamID:        t.ID,
		StartDate:     startLabel,
		EndDate:       endLabel,
		MonthlyBudget: t.MonthlyBudget,
		TotalRequests: totalRequests,
		TotalTokens:   totalTokens,
		TotalCost:     totalCost,
		ActualCost:    actualCost,
		SavedCost:     totalSaved,
		SavedPercent:  totalSavedPct,
		Members:       rows,
	}, nil
}

func (s *TeamService) sumTeamKeyQuotaUsedByMember(ctx context.Context, teamID int64) (map[int64]float64, error) {
	keys, err := s.entClient.APIKey.Query().
		Where(apikey.TeamIDEQ(teamID)).
		All(mixins.SkipSoftDelete(ctx))
	if err != nil {
		return nil, fmt.Errorf("sum team key quota used: %w", err)
	}
	out := make(map[int64]float64)
	for _, k := range keys {
		if k.MemberUserID != nil {
			out[*k.MemberUserID] += k.QuotaUsed
		}
	}
	return out, nil
}

func (s *TeamService) lookupUserIdentity(ctx context.Context, userID int64) (string, string) {
	if s.userRepo == nil || userID <= 0 {
		return "", ""
	}
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || u == nil {
		return "", ""
	}
	return u.Email, u.Username
}

func (s *TeamService) loadGroupNameMap(ctx context.Context, keys []*dbent.APIKey) map[int64]string {
	out := make(map[int64]string)
	seen := make(map[int64]struct{})
	var ids []int64
	for _, k := range keys {
		if k.GroupID == nil || *k.GroupID <= 0 {
			continue
		}
		if _, ok := seen[*k.GroupID]; ok {
			continue
		}
		seen[*k.GroupID] = struct{}{}
		ids = append(ids, *k.GroupID)
	}
	if len(ids) == 0 || s.entClient == nil {
		return out
	}
	groups, err := s.entClient.Group.Query().Where(group.IDIn(ids...)).All(ctx)
	if err != nil {
		return out
	}
	for _, g := range groups {
		out[g.ID] = g.Name
	}
	return out
}

func parseTeamUsageDateRange(now time.Time, startStr, endStr string) (time.Time, time.Time, string, string, error) {
	nowUTC := now.UTC()
	if strings.TrimSpace(startStr) == "" && strings.TrimSpace(endStr) == "" {
		monthStart := time.Date(nowUTC.Year(), nowUTC.Month(), 1, 0, 0, 0, 0, time.UTC)
		nextMonth := monthStart.AddDate(0, 1, 0)
		monthEnd := nextMonth.AddDate(0, 0, -1)
		return monthStart, nextMonth, monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"), nil
	}

	var startTime time.Time
	var err error
	if strings.TrimSpace(startStr) != "" {
		startTime, err = time.Parse("2006-01-02", strings.TrimSpace(startStr))
		if err != nil {
			return time.Time{}, time.Time{}, "", "", infraerrors.BadRequest("INVALID_DATE", "start_date must be YYYY-MM-DD")
		}
	} else {
		startTime = time.Date(nowUTC.Year(), nowUTC.Month(), 1, 0, 0, 0, 0, time.UTC)
	}

	var endDate time.Time
	if strings.TrimSpace(endStr) != "" {
		endDate, err = time.Parse("2006-01-02", strings.TrimSpace(endStr))
		if err != nil {
			return time.Time{}, time.Time{}, "", "", infraerrors.BadRequest("INVALID_DATE", "end_date must be YYYY-MM-DD")
		}
	} else {
		endDate = time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day(), 0, 0, 0, 0, time.UTC)
	}
	if endDate.Before(startTime) {
		return time.Time{}, time.Time{}, "", "", infraerrors.BadRequest("INVALID_DATE_RANGE", "end_date must be on or after start_date")
	}
	endExclusive := endDate.AddDate(0, 0, 1)
	return startTime.UTC(), endExclusive.UTC(), startTime.Format("2006-01-02"), endDate.Format("2006-01-02"), nil
}
