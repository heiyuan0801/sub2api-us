package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	registrationDeviceIDCookieName    = "sub2api_reg_did"
	clientDeviceIDCookieName          = "sub2api_device_id"
	clientDeviceFPCookieName          = "sub2api_device_fp"
	oauthRegistrationDeviceFPCookie   = "oauth_device_fp"
	registrationDeviceCookieMaxAgeSec = 365 * 24 * 3600
	registrationDeviceIDHeader        = "X-Device-Id"
	registrationDeviceFPHeader        = "X-Device-Fingerprint"
	registrationFestivalDeviceHeader  = "X-Festival-Device"
)

func readRawCookie(c *gin.Context, name string) string {
	if c == nil || c.Request == nil {
		return ""
	}
	val, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(val)
}

func generateServerDeviceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}

func setRegistrationDeviceIDCookie(c *gin.Context, deviceID string, secure bool) {
	if c == nil || c.Writer == nil || deviceID == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     registrationDeviceIDCookieName,
		Value:    deviceID,
		Path:     "/",
		MaxAge:   registrationDeviceCookieMaxAgeSec,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// resolveRegistrationDeviceSignals extracts both the persistent device ID
// (preferring the server-managed HttpOnly cookie) and the browser hardware
// fingerprint digest from headers/cookies. When persistCookie is true and the
// server HttpOnly cookie is not yet present, it issues/persists one so future
// signups from the same browser are linked even across proxy IP switches.
func resolveRegistrationDeviceSignals(c *gin.Context, persistCookie bool, secure bool) (string, service.RegistrationDeviceSignals) {
	if c == nil || c.Request == nil {
		return "", service.RegistrationDeviceSignals{}
	}

	serverCookieID := readRawCookie(c, registrationDeviceIDCookieName)
	rawDeviceID := serverCookieID
	if rawDeviceID == "" {
		for _, candidate := range []string{
			c.GetHeader(registrationDeviceIDHeader),
			c.GetHeader(registrationFestivalDeviceHeader),
			readRawCookie(c, clientDeviceIDCookieName),
		} {
			if service.HashRegistrationDeviceID(candidate) != "" {
				rawDeviceID = strings.TrimSpace(candidate)
				break
			}
		}
	}

	if persistCookie && serverCookieID == "" {
		if rawDeviceID == "" {
			rawDeviceID = generateServerDeviceID()
		}
		if service.HashRegistrationDeviceID(rawDeviceID) != "" {
			setRegistrationDeviceIDCookie(c, rawDeviceID, secure)
		}
	}

	rawFP := ""
	for _, candidate := range []string{
		c.GetHeader(registrationDeviceFPHeader),
		readRawCookie(c, oauthRegistrationDeviceFPCookie),
		readRawCookie(c, clientDeviceFPCookieName),
	} {
		if service.HashRegistrationDeviceFingerprint(candidate) != "" {
			rawFP = strings.ToLower(strings.TrimSpace(candidate))
			break
		}
	}

	sig := service.RegistrationDeviceSignals{
		DeviceIDHash: service.HashRegistrationDeviceID(rawDeviceID),
		DeviceFPHash: service.HashRegistrationDeviceFingerprint(rawFP),
	}

	festivalDevice := rawDeviceID
	if festivalDevice == "" {
		festivalDevice = sig.DeviceFPHash
	}
	return festivalDevice, sig
}

// captureOAuthRegistrationDevice persists the server-side HttpOnly device ID
// cookie and stashes any browser hardware fingerprint into a short-lived
// HttpOnly OAuth cookie at OAuth /start so third-party redirects preserve both.
func captureOAuthRegistrationDevice(c *gin.Context, secure bool) {
	if c == nil || c.Request == nil {
		return
	}
	_, _ = resolveRegistrationDeviceSignals(c, true, secure)

	rawFP := ""
	for _, candidate := range []string{
		c.GetHeader(registrationDeviceFPHeader),
		readRawCookie(c, clientDeviceFPCookieName),
		readRawCookie(c, oauthRegistrationDeviceFPCookie),
	} {
		if service.HashRegistrationDeviceFingerprint(candidate) != "" {
			rawFP = strings.ToLower(strings.TrimSpace(candidate))
			break
		}
	}
	if rawFP != "" && c.Writer != nil {
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     oauthRegistrationDeviceFPCookie,
			Value:    rawFP,
			Path:     oauthPendingBrowserCookiePath,
			MaxAge:   oauthPendingCookieMaxAgeSec,
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
