package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/authidentity"
	"github.com/Wei-Shaw/sub2api/ent/team"
	"github.com/Wei-Shaw/sub2api/ent/teammember"
	"github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"golang.org/x/crypto/bcrypt"
)

const MobileRetentionNotice = "Account access ends immediately. Billing and anti-abuse records may be retained. Remove local backups and custom relay memberships separately."

type MobileAppleState struct {
	Enabled     bool       `json:"enabled"`
	Bound       bool       `json:"bound"`
	CanUnbind   bool       `json:"can_unbind"`
	MaskedEmail string     `json:"masked_email,omitempty"`
	BoundAt     *time.Time `json:"bound_at,omitempty"`
}

type MobileAccountState struct {
	Apple            MobileAppleState
	Blockers         []string
	PasswordRequired bool
	TotpRequired     bool
}

func loadAccountUser(ctx context.Context, db *dbent.Client, id int64, lock bool) (*dbent.User, error) {
	q := db.User.Query().Where(user.IDEQ(id), user.DeletedAtIsNil(), user.StatusEQ(StatusActive))
	if lock && db.Driver().Dialect() == dialect.Postgres {
		q = q.ForUpdate()
	}
	u, err := q.Only(ctx)
	if dbent.IsNotFound(err) {
		return nil, ErrUserNotFound
	}
	return u, err
}

func checkOwnedTeams(ctx context.Context, db *dbent.Client, id int64, lock bool) ([]*dbent.Team, error) {
	q := db.Team.Query().Where(team.OwnerUserIDEQ(id), team.StatusEQ(TeamStatusActive))
	if lock && db.Driver().Dialect() == dialect.Postgres {
		q = q.ForUpdate()
	}
	teams, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	for _, owned := range teams {
		others, err := db.TeamMember.Query().Where(teammember.TeamIDEQ(owned.ID), teammember.UserIDNEQ(id), teammember.StatusEQ(TeamStatusActive)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if others {
			return nil, infraerrors.Conflict("TEAM_OWNERSHIP_ACTIVE", "Transfer ownership of active teams before deleting this account")
		}
	}
	return teams, nil
}

func mobileSignInMethods(ctx context.Context, db *dbent.Client, u *dbent.User) (MobileAppleState, bool, error) {
	methods, err := db.AuthIdentity.Query().Where(authidentity.UserIDEQ(u.ID)).All(ctx)
	if err != nil {
		return MobileAppleState{}, false, err
	}
	var state MobileAppleState
	password := strings.EqualFold(strings.TrimSpace(u.SignupSource), "email")
	alternative := false
	for _, m := range methods {
		switch m.ProviderType {
		case "apple":
			state.Bound = true
			state.BoundAt = &m.CreatedAt
			state.MaskedEmail, _ = m.Metadata["masked_email"].(string)
		case "email":
			password = true
		default:
			alternative = alternative || m.VerifiedAt != nil
		}
	}
	state.CanUnbind = state.Bound && (password || alternative)
	return state, password, nil
}

func (s *GDPRService) MobileAccount(ctx context.Context, id int64) (MobileAccountState, error) {
	var out MobileAccountState
	if s == nil || s.entClient == nil {
		return out, ErrServiceUnavailable
	}
	u, err := loadAccountUser(ctx, s.entClient, id, false)
	if err != nil {
		return out, err
	}
	out.Apple, out.PasswordRequired, err = mobileSignInMethods(ctx, s.entClient, u)
	if err != nil {
		return out, err
	}
	out.TotpRequired = u.TotpEnabled
	out.Blockers = []string{}
	if strings.EqualFold(strings.TrimSpace(u.Role), RoleAdmin) {
		out.Blockers = append(out.Blockers, "ADMIN_ACCOUNT_DELETE_FORBIDDEN")
	}
	if _, err := checkOwnedTeams(ctx, s.entClient, id, false); err != nil {
		if infraerrors.Reason(err) != "TEAM_OWNERSHIP_ACTIVE" {
			return out, err
		}
		out.Blockers = append(out.Blockers, "TEAM_OWNERSHIP_ACTIVE")
	}
	return out, nil
}

func (s *GDPRService) VerifyDeletionLogin(ctx context.Context, id int64, version int64, login time.Time, password, code string, totp *TotpService) error {
	if s == nil || s.entClient == nil {
		return ErrServiceUnavailable
	}
	u, err := loadAccountUser(ctx, s.entClient, id, false)
	if err != nil {
		return err
	}
	if resolvedTokenVersion(&User{Email: u.Email, PasswordHash: u.PasswordHash}) != version {
		return ErrUserNotFound
	}
	_, local, err := mobileSignInMethods(ctx, s.entClient, u)
	if err != nil {
		return err
	}
	if local {
		if password == "" || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
			return infraerrors.Forbidden("REAUTH_REQUIRED", "Password verification failed")
		}
	} else if login.IsZero() || login.After(time.Now()) || time.Since(login) > 5*time.Minute {
		return infraerrors.Forbidden("FRESH_LOGIN_REQUIRED", "Sign in again on the website")
	}
	if u.TotpEnabled && (totp == nil || totp.VerifyCode(ctx, id, code) != nil) {
		return infraerrors.Forbidden("REAUTH_REQUIRED", "Verification failed")
	}
	return nil
}

func readAppleToken(ctx context.Context, db *dbent.Client, id int64) (bool, string, error) {
	var rows entsql.Rows
	if err := db.Driver().Query(ctx, `SELECT COALESCE(apple_revocation_token_encrypted,'') FROM auth_identities WHERE user_id=$1 AND provider_type='apple'`, []any{id}, &rows); err != nil {
		return false, "", err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, "", rows.Err()
	}
	var value string
	if err := rows.Scan(&value); err != nil {
		return false, "", err
	}
	return true, value, nil
}

func (s *GDPRService) BindApple(ctx context.Context, id int64, apple *MobileApple, token, code, nonce string) error {
	if s == nil || s.entClient == nil {
		return ErrServiceUnavailable
	}
	link, err := apple.exchange(ctx, token, code, nonce)
	if err != nil {
		return err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = loadAccountUser(ctx, tx.Client(), id, true); err != nil {
		return err
	}
	now := time.Now().UTC()
	identity, err := tx.AuthIdentity.Create().SetUserID(id).SetProviderType("apple").SetProviderKey("apple").
		SetProviderSubject(link.subject).SetIssuer(appleIssuer).SetVerifiedAt(now).
		SetMetadata(map[string]any{"masked_email": link.maskedEmail}).Save(ctx)
	if dbent.IsConstraintError(err) {
		return ErrAppleBound
	}
	if err != nil {
		return err
	}
	var result entsql.Result
	err = tx.Client().Driver().Exec(ctx, `UPDATE auth_identities SET apple_revocation_token_encrypted=$1 WHERE id=$2 AND user_id=$3`, []any{link.encrypted, identity.ID, id}, &result)
	if err != nil {
		return err
	}
	if affected, e := result.RowsAffected(); e != nil || affected != 1 {
		return ErrServiceUnavailable
	}
	return tx.Commit()
}

func (s *GDPRService) UnbindApple(ctx context.Context, id int64, apple *MobileApple) (bool, error) {
	if apple == nil {
		return false, ErrAppleNotConfigured
	}
	if s == nil || s.entClient == nil {
		return false, ErrServiceUnavailable
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	u, err := loadAccountUser(ctx, tx.Client(), id, true)
	if err != nil {
		return false, err
	}
	state, _, err := mobileSignInMethods(ctx, tx.Client(), u)
	if err != nil || !state.Bound {
		return false, err
	}
	if !state.CanUnbind {
		return false, ErrLastMethod
	}
	bound, cipher, err := readAppleToken(ctx, tx.Client(), id)
	if err != nil || !bound {
		return false, errors.New("missing apple identity")
	}
	n, err := tx.AuthIdentity.Delete().Where(authidentity.UserIDEQ(id), authidentity.ProviderTypeEQ("apple")).Exec(ctx)
	if err != nil || n != 1 {
		return false, ErrServiceUnavailable
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return apple.revoke(context.WithoutCancel(ctx), cipher) != nil, nil
}
