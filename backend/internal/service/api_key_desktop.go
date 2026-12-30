package service

import "context"

func (s *APIKeyService) GetDesktopKeyForAuth(ctx context.Context, id, userID, tokenVersion, groupID int64, platform string) (*APIKey, error) {
	matches := func(k *APIKey) bool {
		return k != nil && k.ID == id && k.UserID == userID && k.User != nil && k.User.ID == userID && k.User.IsActive() &&
			k.GroupID != nil && *k.GroupID == groupID && k.Group != nil && k.Group.ID == groupID && k.Group.IsActive() &&
			k.Group.Platform == platform && !k.IsAggregate && k.IsActive() && !k.IsExpired() && !k.IsQuotaExhausted()
	}
	current, err := s.apiKeyRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !matches(current) || resolvedTokenVersion(current.User) != tokenVersion {
		return nil, ErrAPIKeyNotFound
	}
	key, err := s.GetByKey(ctx, current.Key)
	if err != nil {
		return nil, err
	}
	if !matches(key) {
		return nil, ErrAPIKeyNotFound
	}
	scoped := *key
	scoped.Key = ""
	return &scoped, nil
}
