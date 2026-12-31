package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

const appleIssuer = "https://appleid.apple.com"

var (
	ErrAppleNotConfigured = errors.New("apple authentication not configured")
	ErrAppleProof         = errors.New("invalid apple proof")
	ErrAppleBound         = errors.New("apple identity already linked")
	ErrLastMethod         = errors.New("no other login method")
	appleIdentifier       = regexp.MustCompile("^[A-Z0-9]{10}$")
)

type MobileApple struct {
	cfg  config.MobileAppleConfig
	key  *ecdsa.PrivateKey
	http *http.Client
	box  SecretEncryptor
}

func NewMobileApple(cfg *config.Config, totp *TotpService) *MobileApple {
	if cfg == nil || !cfg.MobileApple.Enabled || !cfg.Totp.EncryptionKeyConfigured || totp == nil || totp.encryptor == nil {
		return nil
	}
	a := cfg.MobileApple
	if a.ClientID != "dev.openmo.mobile" || !appleIdentifier.MatchString(a.TeamID) || !appleIdentifier.MatchString(a.KeyID) {
		return nil
	}
	key, err := jwt.ParseECPrivateKeyFromPEM([]byte(strings.ReplaceAll(a.PrivateKeyPEM, `\n`, "\n")))
	if err != nil || key.Curve != elliptic.P256() {
		return nil
	}
	a.PrivateKeyPEM = ""
	return &MobileApple{cfg: a, key: key, box: totp.encryptor, http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (a *MobileApple) request(ctx context.Context, path string, form url.Values, out any) error {
	if a == nil {
		return ErrAppleNotConfigured
	}
	var req *http.Request
	var err error
	if form == nil {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, appleIssuer+path, nil)
	} else {
		now := time.Now().UTC()
		secret := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.RegisteredClaims{
			Subject: a.cfg.ClientID, Issuer: a.cfg.TeamID, Audience: jwt.ClaimStrings{appleIssuer},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
		})
		secret.Header["kid"] = a.cfg.KeyID
		signed, e := secret.SignedString(a.key)
		if e != nil {
			return ErrServiceUnavailable
		}
		form.Set("client_id", a.cfg.ClientID)
		form.Set("client_secret", signed)
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, appleIssuer+path, strings.NewReader(form.Encode()))
	}
	if err != nil {
		return ErrServiceUnavailable
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Accept", "application/json")
	res, err := a.http.Do(req)
	if err != nil {
		return ErrServiceUnavailable
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == 400 && path == "/auth/token" {
		return ErrAppleProof
	}
	if res.StatusCode != 200 {
		return ErrServiceUnavailable
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(out) != nil {
		return ErrServiceUnavailable
	}
	return nil
}

type appleClaims struct {
	jwt.RegisteredClaims
	Nonce    string `json:"nonce"`
	CodeHash string `json:"c_hash"`
	Email    string `json:"email"`
}

func (a *MobileApple) keys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	var doc struct {
		Keys []struct{ Kid, Kty, Alg, Use, N, E string } `json:"keys"`
	}
	if err := a.request(ctx, "/auth/keys", nil, &doc); err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kid == "" || k.Kty != "RSA" || k.Alg != "RS256" || k.Use != "sig" || k.E != "AQAB" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil || len(n) < 256 || len(n) > 1024 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: 65537}
	}
	if len(keys) == 0 {
		return nil, ErrServiceUnavailable
	}
	return keys, nil
}

func (a *MobileApple) verify(token, nonce, code string, keys map[string]*rsa.PublicKey) (appleClaims, error) {
	var c appleClaims
	parsed, err := jwt.ParseWithClaims(token, &c, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if keys[kid] == nil {
			return nil, ErrAppleProof
		}
		return keys[kid], nil
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(appleIssuer), jwt.WithAudience(a.cfg.ClientID), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !parsed.Valid || c.Subject == "" || len(c.Subject) > 255 || c.IssuedAt == nil || len(c.Audience) != 1 {
		return appleClaims{}, ErrAppleProof
	}
	if nonce != "" && c.Nonce != nonce {
		return appleClaims{}, ErrAppleProof
	}
	if c.CodeHash != "" {
		h := sha256.Sum256([]byte(code))
		if c.CodeHash != base64.RawURLEncoding.EncodeToString(h[:16]) {
			return appleClaims{}, ErrAppleProof
		}
	}
	return c, nil
}

type appleLink struct{ subject, maskedEmail, encrypted string }

func (a *MobileApple) exchange(ctx context.Context, token, code, nonce string) (appleLink, error) {
	if a == nil {
		return appleLink{}, ErrAppleNotConfigured
	}
	if len(token) < 16 || len(token) > 8192 || len(code) < 8 || len(code) > 2048 || nonce == "" {
		return appleLink{}, ErrAppleProof
	}
	keys, err := a.keys(ctx)
	if err != nil {
		return appleLink{}, err
	}
	h := sha256.Sum256([]byte(nonce))
	expected := hex.EncodeToString(h[:])
	identity, err := a.verify(token, expected, code, keys)
	if err != nil {
		return appleLink{}, err
	}
	var tokens struct {
		Refresh string `json:"refresh_token"`
		ID      string `json:"id_token"`
	}
	if err := a.request(ctx, "/auth/token", url.Values{"grant_type": {"authorization_code"}, "code": {code}}, &tokens); err != nil {
		return appleLink{}, err
	}
	verified, err := a.verify(tokens.ID, "", code, keys)
	if err != nil || verified.Subject != identity.Subject || (verified.Nonce != "" && verified.Nonce != expected) || tokens.Refresh == "" {
		return appleLink{}, ErrAppleProof
	}
	cipher, err := a.box.Encrypt("apple-revoke-v1:" + tokens.Refresh)
	if err != nil {
		return appleLink{}, ErrServiceUnavailable
	}
	masked := ""
	if _, domain, ok := strings.Cut(identity.Email, "@"); ok && domain != "" && len(domain) < 254 {
		masked = "•••@" + domain
	}
	return appleLink{subject: identity.Subject, maskedEmail: masked, encrypted: cipher}, nil
}

func (a *MobileApple) revoke(ctx context.Context, cipher string) error {
	if a == nil {
		return ErrAppleNotConfigured
	}
	decoded, err := a.box.Decrypt(cipher)
	token, ok := strings.CutPrefix(decoded, "apple-revoke-v1:")
	if err != nil || !ok || token == "" {
		return ErrAppleProof
	}
	return a.request(ctx, "/auth/revoke", url.Values{"token": {token}, "token_type_hint": {"refresh_token"}}, nil)
}
