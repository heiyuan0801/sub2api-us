package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func ProvideAPIKeyAuthMiddleware(keys *service.APIKeyService, subscriptions *service.SubscriptionService, cfg *config.Config, redisClient *redis.Client) APIKeyAuthMiddleware {
	return APIKeyAuthMiddleware(apiKeyAuthWithSubscription(keys, subscriptions, cfg, desktopauth.NewStore(redisClient)))
}

const BillingRequestsPath = "/v1/sub2api/billing/requests"

func desktopModelRoute(r *http.Request, platform string) bool {
	if r.Method == http.MethodGet && r.URL.Path == "/v1/models" {
		return true
	}
	if r.Method != http.MethodPost {
		return false
	}
	if r.URL.Path == BillingRequestsPath {
		return platform == service.PlatformOpenAI || platform == service.PlatformAnthropic
	}
	switch platform {
	case service.PlatformOpenAI:
		return r.URL.Path == "/v1/responses" || r.URL.Path == "/v1/responses/compact" || r.URL.Path == "/v1/chat/completions"
	case service.PlatformAnthropic:
		return r.URL.Path == "/v1/messages" || r.URL.Path == "/v1/messages/count_tokens"
	}
	return false
}

func resolveGatewayKey(c *gin.Context, keys *service.APIKeyService, store *desktopauth.Store, token string) (*service.APIKey, error) {
	ctx := c.Request.Context()
	if !strings.HasPrefix(token, desktopauth.ModelTokenPrefix) {
		return keys.GetByKey(ctx, token)
	}
	if store == nil {
		return nil, service.ErrAPIKeyNotFound
	}
	identity, err := store.ModelSession(ctx, token)
	if errors.Is(err, desktopauth.ErrUnauthorized) {
		return nil, service.ErrAPIKeyNotFound
	}
	if err != nil {
		return nil, err
	}
	grant := identity.Model
	if !desktopModelRoute(c.Request, grant.Platform) {
		return nil, service.ErrAPIKeyNotFound
	}
	key, err := keys.GetDesktopKeyForAuth(ctx, grant.KeyID, identity.UserID, identity.TokenVersion, grant.GroupID, grant.Platform)
	if err != nil {
		return nil, err
	}
	c.Request.Header.Del("Authorization")
	c.Request.Header.Del("X-API-Key")
	c.Request.Header.Del("X-Goog-API-Key")
	return key, nil
}
