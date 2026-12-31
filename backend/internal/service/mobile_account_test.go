//go:build unit

package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type appleTestTransport func(*http.Request) (*http.Response, error)

func (f appleTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type appleProofBox struct{}

func (appleProofBox) Encrypt(text string) (string, error) {
	return base64.StdEncoding.EncodeToString([]byte(text)), nil
}
func (appleProofBox) Decrypt(cipher string) (string, error) {
	b, e := base64.StdEncoding.DecodeString(cipher)
	return string(b), e
}

func TestMobileAppleVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	signing, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	sum := sha256.Sum256([]byte("input-nonce"))
	nonce := hex.EncodeToString(sum[:])
	const client = "dev.openmo.mobile"
	good := appleClaims{RegisteredClaims: jwt.RegisteredClaims{Subject: "unique-subject", Issuer: appleIssuer, Audience: jwt.ClaimStrings{client}, IssuedAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, Nonce: nonce, Email: "private@privaterelay.appleid.com"}
	signed := func(c appleClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
		tok.Header["kid"] = "test-key"
		result, err := tok.SignedString(key)
		require.NoError(t, err)
		return result
	}
	idToken := signed(good)
	api := &MobileApple{cfg: config.MobileAppleConfig{ClientID: client}, key: signing, box: appleProofBox{}}
	calls := 0
	api.http = &http.Client{Transport: appleTestTransport(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "appleid.apple.com", r.URL.Host)
		var response any
		switch r.URL.Path {
		case "/auth/keys":
			response = map[string]any{"keys": []map[string]string{{"kid": "test-key", "use": "sig", "kty": "RSA", "alg": "RS256", "n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB"}}}
		case "/auth/token":
			calls++
			require.Equal(t, client, r.FormValue("client_id"))
			response = map[string]string{"id_token": idToken, "refresh_token": "revoke-test"}
		case "/auth/revoke":
			require.Equal(t, "revoke-test", r.FormValue("token"))
		default:
			t.Fatal("unexpected endpoint")
		}
		body, _ := json.Marshal(response)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})}
	ctx := context.Background()
	for _, change := range []func(*appleClaims){
		func(c *appleClaims) { c.Nonce = "other" }, func(c *appleClaims) { c.Issuer = "https://invalid.example" },
		func(c *appleClaims) { c.Audience = jwt.ClaimStrings{"other"} }, func(c *appleClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour)) },
	} {
		c := good
		change(&c)
		_, err = api.exchange(ctx, signed(c), "auth-code", "input-nonce")
		require.ErrorIs(t, err, ErrAppleProof)
	}
	require.Zero(t, calls)
	link, err := api.exchange(ctx, idToken, "auth-code", "input-nonce")
	require.NoError(t, err)
	require.NotContains(t, link.maskedEmail, "private@")
	require.NotContains(t, link.encrypted, "revoke-test")
	require.NoError(t, api.revoke(ctx, link.encrypted))
	db := newTrialCreditTestEntClient(t, "file:mobile_apple?mode=memory&cache=shared")
	var res entsql.Result
	require.NoError(t, db.Driver().Exec(ctx, "ALTER TABLE auth_identities ADD COLUMN apple_revocation_token_encrypted TEXT", []any{}, &res))
	one, err := db.User.Create().SetEmail("first@example.test").SetSignupSource("google").SetPasswordHash("unused").Save(ctx)
	require.NoError(t, err)
	other, err := db.User.Create().SetEmail("second@example.test").SetPasswordHash("unused").Save(ctx)
	require.NoError(t, err)
	gdpr := NewGDPRService(db, nil, nil, nil)
	require.NoError(t, gdpr.BindApple(ctx, one.ID, api, idToken, "auth-code", "input-nonce"))
	require.ErrorIs(t, gdpr.BindApple(ctx, other.ID, api, idToken, "auth-code", "input-nonce"), ErrAppleBound)
	_, err = gdpr.UnbindApple(ctx, one.ID, api)
	require.ErrorIs(t, err, ErrLastMethod)
}

func TestMobileDeletionReceiptAndGuards(t *testing.T) {
	db := newTrialCreditTestEntClient(t, "file:mobile_deletion?mode=memory&cache=shared")
	ctx := context.Background()
	var res entsql.Result
	for _, sql := range []string{
		"ALTER TABLE auth_identities ADD COLUMN apple_revocation_token_encrypted TEXT",
		"CREATE TABLE account_deletion_requests(request_id TEXT PRIMARY KEY,user_id INTEGER,idempotency_key TEXT,status TEXT,manual_apple_revocation_required BOOLEAN,retention_notice TEXT,status_token_hash TEXT,created_at DATETIME,completed_at DATETIME,UNIQUE(user_id,idempotency_key))",
	} {
		require.NoError(t, db.Driver().Exec(ctx, sql, []any{}, &res))
	}
	gdpr := NewGDPRService(db, nil, nil, nil)
	revoker := &gdprTestSessionRevoker{}
	gdpr.sessionRevoker = revoker
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture"), bcrypt.MinCost)
	require.NoError(t, err)
	u, err := db.User.Create().SetEmail("delete@example.test").SetSignupSource("email").SetPasswordHash(string(hash)).Save(ctx)
	require.NoError(t, err)
	version := resolvedTokenVersion(&User{Email: u.Email, PasswordHash: u.PasswordHash})
	require.Error(t, gdpr.VerifyDeletionLogin(ctx, u.ID, version, time.Now(), "wrong", "", nil))
	require.NoError(t, gdpr.VerifyDeletionLogin(ctx, u.ID, version, time.Time{}, "fixture", "", nil))
	_, err = db.AuthIdentity.Create().SetProviderType("apple").SetProviderKey("apple").SetUserID(u.ID).SetProviderSubject("s").Save(ctx)
	require.NoError(t, err)
	proof := mobileauth.Action{UserID: u.ID, TokenVersion: version, SessionID: "client", Purpose: mobileauth.DeleteConfirm}
	key := "test-mobile-0000001"
	dropped := false
	result, err := gdpr.DeleteAccountByReauth(ctx, proof, key, MobileDeletionCleanup{RemovePushTokens: func(_ context.Context, id int64) error {
		dropped = id == u.ID
		return ErrServiceUnavailable
	}})
	require.NoError(t, err)
	require.True(t, dropped)
	require.True(t, result.Manual)
	require.NotEmpty(t, result.StatusToken)
	require.Equal(t, "completed", result.Status)
	again, err := gdpr.DeleteAccountByReauth(ctx, proof, key, MobileDeletionCleanup{})
	require.NoError(t, err)
	require.Equal(t, result.RequestID, again.RequestID)
	require.Empty(t, again.StatusToken)
	require.Equal(t, []int64{u.ID}, revoker.revokedUserIDs)
	status, err := gdpr.ReceiptByToken(ctx, result.RequestID, result.StatusToken)
	require.NoError(t, err)
	require.Equal(t, "completed", status.Status)
	status, err = gdpr.ReceiptByToken(ctx, result.RequestID, strings.Repeat("x", 64))
	require.NoError(t, err)
	require.Nil(t, status)
	deleted, err := db.User.Get(mixins.SkipSoftDelete(ctx), u.ID)
	require.NoError(t, err)
	require.NotEqual(t, version, resolvedTokenVersion(&User{Email: deleted.Email, PasswordHash: deleted.PasswordHash}))
	require.Equal(t, StatusDisabled, deleted.Status)
	admin, err := db.User.Create().SetRole(RoleAdmin).SetPasswordHash(string(hash)).SetEmail("admin@example.test").Save(ctx)
	require.NoError(t, err)
	summary, err := gdpr.MobileAccount(ctx, admin.ID)
	require.NoError(t, err)
	require.Contains(t, summary.Blockers, "ADMIN_ACCOUNT_DELETE_FORBIDDEN")
	proof.UserID = admin.ID
	_, err = gdpr.DeleteAccountByReauth(ctx, proof, key, MobileDeletionCleanup{})
	require.Equal(t, "ADMIN_ACCOUNT_DELETE_FORBIDDEN", infraerrors.Reason(err))
}
