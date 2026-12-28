package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCaptureAndResolveOAuthRegistrationDeviceSignals(t *testing.T) {
	const rawFP = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	// 1. OAuth /start captures client fingerprint cookie and issues 1-year HttpOnly device cookie.
	r := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(r)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/google/start", nil)
	c.Request.AddCookie(&http.Cookie{Name: clientDeviceFPCookieName, Value: rawFP})
	captureOAuthRegistrationDevice(c, true)

	cookies := r.Result().Cookies()
	var didCookie, fpCookie *http.Cookie
	for _, ck := range cookies {
		switch ck.Name {
		case registrationDeviceIDCookieName:
			didCookie = ck
		case oauthRegistrationDeviceFPCookie:
			fpCookie = ck
		}
	}
	require.NotNil(t, didCookie, "expected server-issued HttpOnly device ID cookie")
	require.True(t, didCookie.HttpOnly)
	require.True(t, didCookie.Secure)
	require.Equal(t, "/", didCookie.Path)
	require.NotNil(t, fpCookie, "expected OAuth HttpOnly hardware fingerprint cookie")
	require.True(t, fpCookie.HttpOnly)
	require.Equal(t, rawFP, fpCookie.Value)

	// 2. OAuth /callback carries both cookies into oauthRegistrationContext -> device signals & festival signal.
	r2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(r2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/google/callback", nil)
	c2.Request.AddCookie(didCookie)
	c2.Request.AddCookie(fpCookie)

	ctx := oauthRegistrationContext(c2, nil, nil)
	devSig := service.RegistrationDeviceSignalsFromContext(ctx)
	require.Equal(t, service.HashRegistrationDeviceID(didCookie.Value), devSig.DeviceIDHash)
	require.Equal(t, service.HashRegistrationDeviceFingerprint(rawFP), devSig.DeviceFPHash)

	festSig := service.FestivalSignals(ctx)
	require.Equal(t, "192.0.2.1", festSig.IP)
	require.Equal(t, didCookie.Value, festSig.Device)
}

func TestResolveRegistrationDeviceSignals_PrefersServerHttpOnlyCookieOverSpoofedHeader(t *testing.T) {
	r := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(r)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", nil)
	c.Request.AddCookie(&http.Cookie{Name: registrationDeviceIDCookieName, Value: "server-trusted-id-999"})
	c.Request.Header.Set(registrationDeviceIDHeader, "attacker-spoofed-id-111")
	c.Request.Header.Set(registrationDeviceFPHeader, "not-valid-hex")

	festivalDev, sig := resolveRegistrationDeviceSignals(c, true, true)
	require.Equal(t, "server-trusted-id-999", festivalDev)
	require.Equal(t, service.HashRegistrationDeviceID("server-trusted-id-999"), sig.DeviceIDHash)
	require.Empty(t, sig.DeviceFPHash, "invalid non-hex fingerprint header must be rejected")
}
