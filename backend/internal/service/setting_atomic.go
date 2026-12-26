package service

import (
	"context"
	"errors"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// AtomicSettingRepository is an optional repository capability for settings
// whose writes must use the same uncached value that an operator reviewed.
// A nil expected value means the key was absent, not an empty stored value.
type AtomicSettingRepository interface {
	GetValueUncached(context.Context, string) (string, error)
	CompareAndSwapValue(context.Context, string, *string, string) (bool, error)
}

var ErrAtomicSettingUnavailable = infraerrors.ServiceUnavailable(
	"ATOMIC_SETTING_UNAVAILABLE",
	"Atomic settings updates are unavailable",
)

func (s *SettingService) GetRawSetting(ctx context.Context, key string) (string, error) {
	if s == nil || s.settingRepo == nil {
		return "", ErrSettingNotFound
	}
	return s.settingRepo.GetValue(ctx, key)
}

func (s *SettingService) SetRawSetting(ctx context.Context, key, value string) error {
	if s == nil || s.settingRepo == nil {
		return errors.New("setting repository unavailable")
	}
	if err := s.settingRepo.Set(ctx, key, value); err != nil {
		return err
	}
	if s.onUpdate != nil {
		s.onUpdate()
	}
	return nil
}

func (s *SettingService) GetRawSettingUncached(ctx context.Context, key string) (string, error) {
	if s == nil || s.settingRepo == nil {
		return "", ErrAtomicSettingUnavailable
	}
	repo, ok := s.settingRepo.(AtomicSettingRepository)
	if !ok {
		return "", ErrAtomicSettingUnavailable
	}
	return repo.GetValueUncached(ctx, key)
}

func (s *SettingService) CompareAndSwapRawSetting(ctx context.Context, key string, expected *string, value string) (bool, error) {
	if s == nil || s.settingRepo == nil {
		return false, ErrAtomicSettingUnavailable
	}
	repo, ok := s.settingRepo.(AtomicSettingRepository)
	if !ok {
		return false, ErrAtomicSettingUnavailable
	}
	changed, err := repo.CompareAndSwapValue(ctx, key, expected, value)
	if err == nil && changed && s.onUpdate != nil {
		s.onUpdate()
	}
	return changed, err
}

func (s *SettingService) NotifyRawSettingChanged(_ context.Context, _ ...string) {
	if s == nil {
		return
	}
	if s.onUpdate != nil {
		s.onUpdate()
	}
}
