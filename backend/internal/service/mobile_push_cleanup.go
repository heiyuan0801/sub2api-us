package service

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

const openMoPushOrigin = "https://relay.openmo.dev"

var internalPushToken = regexp.MustCompile(`^[A-Za-z0-9._~-]{32,256}$`)

func RelayPushCleanup(cfg *config.Config) func(context.Context, int64) error {
	if cfg == nil || cfg.OpenMoRelayPushCleanupURL != openMoPushOrigin || !internalPushToken.MatchString(cfg.OpenMoRelayInternalToken) {
		return nil
	}
	token := cfg.OpenMoRelayInternalToken
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return func(ctx context.Context, userID int64) error {
		if userID <= 0 {
			return errors.New("invalid cleanup subject")
		}
		endpoint := openMoPushOrigin + "/api/device-link/openmo/push-tokens/" + strconv.FormatInt(userID, 10)
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
		if err != nil {
			return ErrServiceUnavailable
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := client.Do(req)
		if err != nil {
			return ErrServiceUnavailable
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusNoContent {
			return ErrServiceUnavailable
		}
		return nil
	}
}
