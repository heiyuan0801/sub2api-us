package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type AffiliateRewardPair struct {
	Inviter float64 `json:"inviter"`
	Invitee float64 `json:"invitee"`
}

// A zero amount disables only that recipient's award, independently of percentage rebates.
type AffiliateFixedRewards struct {
	Signup             AffiliateRewardPair `json:"signup"`
	SignupInviterLimit int                 `json:"signup_inviter_limit"`
	Recharge           AffiliateRewardPair `json:"recharge"`
	MinRecharge        float64             `json:"min_recharge"`
	EveryRecharge      bool                `json:"every_recharge"`
}

func (r AffiliateFixedRewards) Validate() error {
	for _, value := range []float64{r.Signup.Inviter, r.Signup.Invitee, r.Recharge.Inviter, r.Recharge.Invitee, r.MinRecharge} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1_000_000 || math.Round(value*100)/100 != value {
			return infraerrors.BadRequest("INVALID_AFFILIATE_REWARDS", "Invitation amounts must be between 0 and 1000000 USD with at most two decimal places")
		}
	}
	if r.SignupInviterLimit < 0 || r.SignupInviterLimit > 1_000_000 {
		return infraerrors.BadRequest("INVALID_AFFILIATE_REWARDS", "Inviter signup reward limit must be an integer between 0 and 1000000")
	}
	return nil
}

func parseAffiliateRewards(raw string) AffiliateFixedRewards {
	var r AffiliateFixedRewards
	if raw == "" || json.Unmarshal([]byte(raw), &r) != nil || r.Validate() != nil {
		return AffiliateFixedRewards{}
	}
	return r
}

func (s *SettingService) affiliateRewards(ctx context.Context) (AffiliateFixedRewards, error) {
	if s == nil || s.settingRepo == nil {
		return AffiliateFixedRewards{}, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyAffiliateFixedRewards)
	if err != nil && !errors.Is(err, ErrSettingNotFound) {
		return AffiliateFixedRewards{}, err
	}
	return parseAffiliateRewards(raw), nil
}

// AffiliateAccrual separates percentage and fixed awards so they have their
// own ledger entries in one transaction. PerInviteeCap limits the inviter only.
type AffiliateAccrual struct {
	Festival           *FestivalConfig
	Rebate             float64
	Fixed              AffiliateRewardPair
	SignupInviterLimit int
	EveryRecharge      bool
	FreezeHours        int
	PerInviteeCap      float64
	OrderID            *int64
}
