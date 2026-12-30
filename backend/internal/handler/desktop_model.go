package handler

import (
	"context"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type desktopModel struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	Platform  string `json:"platform"`
	Token     string `json:"token,omitempty"`
}

func (m desktopModel) grant() desktopauth.ModelGrant {
	return desktopauth.ModelGrant{KeyID: m.ID, GroupID: m.GroupID, Platform: m.Platform}
}

func selectableModel(key *service.APIKey, userID int64) *desktopModel {
	if key == nil || key.ID <= 0 || key.UserID != userID || key.IsAggregate || !key.IsActive() || key.IsExpired() || key.IsQuotaExhausted() {
		return nil
	}
	if key.GroupID == nil || key.Group == nil || key.Group.ID <= 0 || *key.GroupID != key.Group.ID || !key.Group.IsActive() {
		return nil
	}
	if key.Group.Platform != service.PlatformAnthropic && key.Group.Platform != service.PlatformOpenAI {
		return nil
	}
	return &desktopModel{ID: key.ID, Name: key.Name, GroupID: key.Group.ID, GroupName: key.Group.Name, Platform: key.Group.Platform}
}

func (h *DesktopAuthHandler) modelChoices(ctx context.Context, requestID string, userID int64) ([]desktopModel, error) {
	models := make([]desktopModel, 0)
	if h.keys == nil {
		return models, nil
	}
	groups, err := h.keys.GetAvailableGroups(ctx, userID)
	if err != nil {
		return nil, err
	}
	allowed := make(map[int64]string, len(groups))
	for i := range groups {
		allowed[groups[i].ID] = groups[i].Platform
	}
	grants := make([]desktopauth.ModelGrant, 0)
	for page := 1; ; page++ {
		keys, pages, err := h.keys.List(ctx, userID, pagination.PaginationParams{Page: page, PageSize: 250}, service.APIKeyListFilters{Status: service.StatusAPIKeyActive})
		if err != nil {
			return nil, err
		}
		for i := range keys {
			model := selectableModel(&keys[i], userID)
			if model != nil && allowed[model.GroupID] == model.Platform {
				models = append(models, *model)
				grants = append(grants, model.grant())
			}
		}
		if pages == nil || pages.Pages <= page || len(keys) == 0 {
			break
		}
	}
	return models, h.store.RecordChoices(ctx, requestID, userID, grants)
}

func (h *DesktopAuthHandler) currentModel(ctx context.Context, identity desktopauth.Identity) (*desktopModel, error) {
	if identity.Model == nil {
		return nil, nil
	}
	if h.keys == nil {
		return nil, desktopauth.ErrInvalid
	}
	key, err := h.keys.GetByID(ctx, identity.Model.KeyID)
	if errors.Is(err, service.ErrAPIKeyNotFound) {
		return nil, desktopauth.ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	model := selectableModel(key, identity.UserID)
	if model == nil || model.grant() != *identity.Model {
		return nil, desktopauth.ErrInvalid
	}
	groups, err := h.keys.GetAvailableGroups(ctx, identity.UserID)
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if group.ID == model.GroupID && group.Platform == model.Platform {
			return model, nil
		}
	}
	return nil, desktopauth.ErrInvalid
}
