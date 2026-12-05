//go:build unit

package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type teamTestUserRepo struct {
	UserRepository
	users map[int64]*User
}

func (r *teamTestUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	cloned := *u
	return &cloned, nil
}

func (r *teamTestUserRepo) GetByEmail(_ context.Context, email string) (*User, error) {
	for _, u := range r.users {
		if u.Email == email {
			cloned := *u
			return &cloned, nil
		}
	}
	return nil, ErrUserNotFound
}

type teamTestCacheInvalidator struct {
	invalidatedKeys []string
}

func (c *teamTestCacheInvalidator) InvalidateAuthCacheByKey(_ context.Context, key string) {
	c.invalidatedKeys = append(c.invalidatedKeys, key)
}
func (c *teamTestCacheInvalidator) InvalidateAuthCacheByUserID(context.Context, int64)  {}
func (c *teamTestCacheInvalidator) InvalidateAuthCacheByGroupID(context.Context, int64) {}

func TestTeamServiceRBACInvitesKeysAndUsage(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", "file:team_service_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	ownerDB, err := client.User.Create().SetEmail("owner@acme.io").SetPasswordHash("h").SetUsername("owner").SetBalance(200).Save(ctx)
	require.NoError(t, err)
	memberDB, err := client.User.Create().SetEmail("dev@acme.io").SetPasswordHash("h").SetUsername("dev").SetBalance(0).Save(ctx)
	require.NoError(t, err)
	outsiderDB, err := client.User.Create().SetEmail("stranger@other.io").SetPasswordHash("h").SetUsername("stranger").Save(ctx)
	require.NoError(t, err)

	acctDB, err := client.Account.Create().
		SetName("test-acct").
		SetPlatform("openai").
		SetType("apikey").
		SetCredentials(map[string]any{"api_key": "sk-up"}).
		Save(ctx)
	require.NoError(t, err)

	userRepo := &teamTestUserRepo{
		users: map[int64]*User{
			ownerDB.ID:    {ID: ownerDB.ID, Email: ownerDB.Email, Username: ownerDB.Username, Balance: 200},
			memberDB.ID:   {ID: memberDB.ID, Email: memberDB.Email, Username: memberDB.Username, Balance: 0},
			outsiderDB.ID: {ID: outsiderDB.ID, Email: outsiderDB.Email, Username: outsiderDB.Username, Balance: 0},
		},
	}
	invalidator := &teamTestCacheInvalidator{}
	now := time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC)
	svc := NewTeamService(client, userRepo, nil, invalidator)
	svc.nowFn = func() time.Time { return now }

	// 1. Owner creates team
	detail, err := svc.CreateTeam(ctx, ownerDB.ID, CreateTeamRequest{
		Name:          "Acme Engineering",
		MonthlyBudget: 500,
	})
	require.NoError(t, err)
	require.Equal(t, "Acme Engineering", detail.Name)
	require.Equal(t, TeamRoleOwner, detail.MyRole)
	require.NotNil(t, detail.OwnerBalance)
	require.Equal(t, 200.0, *detail.OwnerBalance)

	// 2. Owner invites dev@acme.io with $50 budget limit
	invite, err := svc.CreateInvite(ctx, detail.ID, ownerDB.ID, CreateTeamInviteRequest{
		Email:       "DEV@acme.io",
		Role:        TeamRoleMember,
		BudgetLimit: 50,
	})
	require.NoError(t, err)
	require.Len(t, invite.Token, 64)

	// 3. Outsider cannot accept dev@acme.io's invite (403 email mismatch)
	_, err = svc.AcceptInvite(ctx, invite.Token, outsiderDB.ID)
	var appErr *infraerrors.ApplicationError
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(403), appErr.Code)

	// 4. Matching user accepts invite and joins team
	preview, err := svc.PreviewInvite(ctx, invite.Token, memberDB.ID)
	require.NoError(t, err)
	require.True(t, preview.EmailMatches)
	require.False(t, preview.Expired)

	joined, err := svc.AcceptInvite(ctx, invite.Token, memberDB.ID)
	require.NoError(t, err)
	require.Equal(t, TeamRoleMember, joined.MyRole)
	require.Nil(t, joined.OwnerBalance, "members must not see owner balance")
	require.Empty(t, joined.Invites, "members must not see pending invites")

	// 5. Member cannot invite others or update team
	_, err = svc.CreateInvite(ctx, detail.ID, memberDB.ID, CreateTeamInviteRequest{Email: "x@acme.io"})
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(403), appErr.Code)

	// 6. Team key budget cap enforcement: member has $50 limit
	// Cannot create unlimited ($0) key
	_, err = svc.CreateTeamKey(ctx, detail.ID, memberDB.ID, CreateTeamAPIKeyRequest{Name: "unlim", Quota: 0})
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, "TEAM_BUDGET_EXCEEDED", appErr.Reason)

	// Can create $30 key, billed to team owner's balance pool (user_id == ownerDB.ID)
	memberKey, err := svc.CreateTeamKey(ctx, detail.ID, memberDB.ID, CreateTeamAPIKeyRequest{Name: "dev-key-1", Quota: 30})
	require.NoError(t, err)
	require.Equal(t, memberDB.ID, memberKey.MemberUserID)
	dbKey, err := client.APIKey.Get(ctx, memberKey.ID)
	require.NoError(t, err)
	require.Equal(t, ownerDB.ID, dbKey.UserID, "team key must bill against owner_user_id")
	require.Equal(t, detail.ID, *dbKey.TeamID)
	require.Equal(t, memberDB.ID, *dbKey.MemberUserID)

	// Second key requesting $25 exceeds cumulative $50 cap (30 + 25 > 50)
	_, err = svc.CreateTeamKey(ctx, detail.ID, memberDB.ID, CreateTeamAPIKeyRequest{Name: "dev-key-2", Quota: 25})
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, "TEAM_BUDGET_EXCEEDED", appErr.Reason)

	// Owner creates an owner key
	ownerKey, err := svc.CreateTeamKey(ctx, detail.ID, ownerDB.ID, CreateTeamAPIKeyRequest{Name: "owner-key", Quota: 0})
	require.NoError(t, err)

	// 7. Key isolation: member sees only own key and cannot revoke owner's key
	memberVisibleKeys, err := svc.ListTeamKeys(ctx, detail.ID, memberDB.ID)
	require.NoError(t, err)
	require.Len(t, memberVisibleKeys, 1)
	require.Equal(t, memberKey.ID, memberVisibleKeys[0].ID)

	err = svc.RevokeTeamKey(ctx, detail.ID, ownerKey.ID, memberDB.ID)
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(403), appErr.Code)

	ownerVisibleKeys, err := svc.ListTeamKeys(ctx, detail.ID, ownerDB.ID)
	require.NoError(t, err)
	require.Len(t, ownerVisibleKeys, 2)

	// 8. Usage & savings aggregation by team keys
	_, err = client.UsageLog.Create().
		SetUserID(ownerDB.ID).
		SetAPIKeyID(memberKey.ID).
		SetAccountID(acctDB.ID).
		SetRequestID("req-team-1").
		SetModel("gpt-5").
		SetInputTokens(1000).
		SetOutputTokens(500).
		SetTotalCost(10.0).
		SetActualCost(6.0).
		SetCreatedAt(now).
		Save(ctx)
	require.NoError(t, err)

	_, err = client.UsageLog.Create().
		SetUserID(ownerDB.ID).
		SetAPIKeyID(ownerKey.ID).
		SetAccountID(acctDB.ID).
		SetRequestID("req-team-2").
		SetModel("claude-sonnet-4-6").
		SetInputTokens(2000).
		SetOutputTokens(1000).
		SetTotalCost(20.0).
		SetActualCost(14.0).
		SetCreatedAt(now).
		Save(ctx)
	require.NoError(t, err)

	usageOwner, err := svc.GetTeamUsage(ctx, detail.ID, ownerDB.ID, "", "")
	require.NoError(t, err)
	require.Equal(t, int64(2), usageOwner.TotalRequests)
	require.Equal(t, int64(4500), usageOwner.TotalTokens)
	require.InDelta(t, 30.0, usageOwner.TotalCost, 1e-6)
	require.InDelta(t, 20.0, usageOwner.ActualCost, 1e-6)
	require.InDelta(t, 10.0, usageOwner.SavedCost, 1e-6)
	require.Equal(t, 33.3, usageOwner.SavedPercent)
	require.Len(t, usageOwner.Members, 2)

	// Member sees only their own usage row
	usageMember, err := svc.GetTeamUsage(ctx, detail.ID, memberDB.ID, "", "")
	require.NoError(t, err)
	require.Len(t, usageMember.Members, 1)
	require.Equal(t, memberDB.ID, usageMember.Members[0].UserID)
	require.InDelta(t, 4.0, usageMember.Members[0].SavedCost, 1e-6)

	// 9. Removing member revokes & tombstones member's team key and invalidates cache
	require.NoError(t, svc.RemoveMember(ctx, detail.ID, memberDB.ID, ownerDB.ID))
	require.Contains(t, invalidator.invalidatedKeys, memberKey.Key)
	revokedDBKey, err := client.APIKey.Query().Where(apikey.IDEQ(memberKey.ID)).Only(mixins.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.NotNil(t, revokedDBKey.DeletedAt)
	require.NotEqual(t, memberKey.Key, revokedDBKey.Key)

	// 10. Deleting team revokes remaining owner key
	require.NoError(t, svc.DeleteTeam(ctx, detail.ID, ownerDB.ID))
	require.Contains(t, invalidator.invalidatedKeys, ownerKey.Key)
}

func TestTeamServiceRevokedKeySpendCountsAgainstBudgetCap(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", "file:team_service_revoked_cap_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	ownerDB, err := client.User.Create().SetEmail("owner-cap@acme.io").SetPasswordHash("h").SetUsername("owner").SetBalance(500).Save(ctx)
	require.NoError(t, err)
	memberDB, err := client.User.Create().SetEmail("dev-cap@acme.io").SetPasswordHash("h").SetUsername("dev").Save(ctx)
	require.NoError(t, err)

	userRepo := &teamTestUserRepo{
		users: map[int64]*User{
			ownerDB.ID:  {ID: ownerDB.ID, Email: ownerDB.Email, Username: ownerDB.Username, Balance: 500},
			memberDB.ID: {ID: memberDB.ID, Email: memberDB.Email, Username: memberDB.Username},
		},
	}
	svc := NewTeamService(client, userRepo, nil, &teamTestCacheInvalidator{})

	teamDetail, err := svc.CreateTeam(ctx, ownerDB.ID, CreateTeamRequest{Name: "Cap Test Team"})
	require.NoError(t, err)

	inv, err := svc.CreateInvite(ctx, teamDetail.ID, ownerDB.ID, CreateTeamInviteRequest{
		Email:       memberDB.Email,
		Role:        TeamRoleMember,
		BudgetLimit: 50,
	})
	require.NoError(t, err)
	_, err = svc.AcceptInvite(ctx, inv.Token, memberDB.ID)
	require.NoError(t, err)

	// Member creates a $50 key, spends $30 on it, then revokes (soft-deletes) the key.
	key1, err := svc.CreateTeamKey(ctx, teamDetail.ID, memberDB.ID, CreateTeamAPIKeyRequest{
		Name:  "key-1",
		Quota: 50,
	})
	require.NoError(t, err)
	_, err = client.APIKey.UpdateOneID(key1.ID).SetQuotaUsed(30).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.RevokeTeamKey(ctx, teamDetail.ID, key1.ID, memberDB.ID))

	// Attempting to create a $21 key must be rejected ($30 spent + $21 > $50 cap).
	_, err = svc.CreateTeamKey(ctx, teamDetail.ID, memberDB.ID, CreateTeamAPIKeyRequest{
		Name:  "key-too-big",
		Quota: 21,
	})
	var appErr *infraerrors.ApplicationError
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, int32(400), appErr.Code)
	require.Equal(t, "TEAM_BUDGET_EXCEEDED", appErr.Reason)

	// Creating a $20 key succeeds ($30 spent + $20 == $50 cap).
	key2, err := svc.CreateTeamKey(ctx, teamDetail.ID, memberDB.ID, CreateTeamAPIKeyRequest{
		Name:  "key-within-remaining",
		Quota: 20,
	})
	require.NoError(t, err)
	require.Equal(t, 20.0, key2.Quota)

	// Any additional quota ($1) is rejected ($30 spent + $20 active + $1 > $50 cap).
	_, err = svc.CreateTeamKey(ctx, teamDetail.ID, memberDB.ID, CreateTeamAPIKeyRequest{
		Name:  "key-over-cap",
		Quota: 1,
	})
	require.True(t, errors.As(err, &appErr))
	require.Equal(t, "TEAM_BUDGET_EXCEEDED", appErr.Reason)
}
