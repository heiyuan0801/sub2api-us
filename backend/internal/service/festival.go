package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const FestivalSettingKey = "festival_campaign"

var festivalColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")
var festivalKeyPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,47}$")
var ErrFestivalChanged = infraerrors.Conflict("FESTIVAL_CHANGED", "The campaign has been updated or ended. Please refresh the page.")
var ErrFestivalBudget = infraerrors.Conflict("FESTIVAL_BUDGET", "Remaining campaign budget is insufficient; no spins were consumed and no order was created.")

type FestivalConfig struct {
	Paused     bool                  `json:"paused"`
	Archived   bool                  `json:"archived"`
	Ops        *FestivalOptions      `json:"ops"`
	Available  int64                 `json:"-"`
	Key        string                `json:"key"`
	Revision   string                `json:"revision"`
	Enabled    bool                  `json:"enabled"`
	Theme      string                `json:"theme"`
	Title      string                `json:"title"`
	Subtitle   string                `json:"subtitle"`
	StartsAt   time.Time             `json:"starts_at"`
	EndsAt     time.Time             `json:"ends_at"`
	DailyCents int64                 `json:"daily_cents"`
	TotalCents int64                 `json:"total_cents"`
	Activities RewardActivityConfig  `json:"activities"`
	Invite     bool                  `json:"invite"`
	Rewards    AffiliateFixedRewards `json:"rewards"`
	Recharge   bool                  `json:"recharge"`
	Tiers      []RechargeBonusTier   `json:"tiers"`
	Card       bool                  `json:"card"`
}
type FestivalEntry struct {
	Kind  string    `json:"kind"`
	Cents int64     `json:"cents"`
	Time  time.Time `json:"time"`
}
type FestivalStats struct {
	Today    int64           `json:"today"`
	Used     int64           `json:"used"`
	Reserved int64           `json:"reserved"`
	Earned   int64           `json:"earned"`
	Invited  int64           `json:"invited"`
	Entries  []FestivalEntry `json:"entries"`
	Winners  []FestivalEntry `json:"winners"`
}
type FestivalView struct {
	WarmupInvite     bool           `json:"warmup_invite"`
	Config           FestivalConfig `json:"config"`
	Stats            FestivalStats  `json:"stats"`
	Now              time.Time      `json:"now"`
	AffiliateEnabled bool           `json:"affiliate_enabled"`
	PaymentEnabled   bool           `json:"payment_enabled"`
	Exhausted        bool           `json:"exhausted"`
}

func ChristmasPreset() FestivalConfig {
	zone := time.UTC
	ops := DefaultFestivalOptions()
	ops.Reminders = defaultFestivalReminders(true)
	ops.PacketStart = "2026-12-24T20:00:00Z"
	ops.Days = []FestivalDay{{Date: "2026-12-25", Stars: 5, Prize: 4, Boost: 2, Budget: 50000}}
	ops.Ranking = []int64{1000, 500, 300}
	ops.Badge = "Christmas Star Collector"
	return FestivalConfig{Ops: ops, Key: "christmas-2026", Theme: "christmas", Title: "Christmas Holiday Gala", Subtitle: "Unbox daily gifts, spin the holiday wheel, and share Christmas bonuses with friends",
		StartsAt: time.Date(2026, 12, 20, 0, 0, 0, 0, zone), EndsAt: time.Date(2027, 1, 2, 0, 0, 0, 0, zone),
		DailyCents: 50000, TotalCents: 300000,
		Activities: RewardActivityConfig{CheckIn: RewardCheckInConfig{Enabled: true, ThresholdCents: 200, MinRewardCents: 5, MaxRewardCents: 20},
			Wheel: RewardWheelConfig{Enabled: true, ThresholdCents: 500, DailyLimit: 3, Prizes: []RewardPrize{
				{Name: "Candy Cane", RewardCents: 10, Weight: 7000}, {Name: "Holiday Bell", RewardCents: 20, Weight: 2000},
				{Name: "Surprise Stocking", RewardCents: 100, Weight: 900}, {Name: "Christmas Gift Box", RewardCents: 500, Weight: 90}, {Name: "Grand Holiday Prize", RewardCents: 2500, Weight: 10}}}},
		Invite: true, Rewards: AffiliateFixedRewards{Signup: AffiliateRewardPair{Inviter: 1, Invitee: 1}, Recharge: AffiliateRewardPair{Inviter: 1, Invitee: 1}, MinRecharge: 10},
		Recharge: true, Tiers: []RechargeBonusTier{{10, 5}, {30, 10}, {50, 15}, {100, 20}, {300, 25}}, Card: true}
}

func (c FestivalConfig) Active(now time.Time) bool {
	return c.Enabled && !c.Archived && !now.Before(c.StartsAt) && now.Before(c.EndsAt)
}
func (c *FestivalConfig) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.Subtitle = strings.TrimSpace(c.Subtitle)
	if !festivalKeyPattern.MatchString(c.Key) || (c.Theme != "christmas" && c.Theme != "celebration" && c.Theme != "newyear" && c.Theme != "spring" && c.Theme != "valentine" && c.Theme != "anniversary" && c.Theme != "double11" && c.Theme != "custom") || c.Title == "" || utf8.RuneCountInString(c.Title) > 64 || utf8.RuneCountInString(c.Subtitle) > 160 || strings.ContainsAny(c.Title+c.Subtitle, "\n\r<>") {
		return infraerrors.BadRequest("FESTIVAL_INVALID", "Invalid campaign key, theme, title, or subtitle")
	}
	if c.StartsAt.IsZero() || !c.EndsAt.After(c.StartsAt) || c.EndsAt.Sub(c.StartsAt) > 366*24*time.Hour {
		return infraerrors.BadRequest("FESTIVAL_TIME", "End time must be after start time and within 366 days")
	}
	if c.DailyCents <= 0 || c.TotalCents < c.DailyCents || c.TotalCents > 10000000000 {
		return infraerrors.BadRequest("FESTIVAL_LIMIT", "Daily budget must be positive and cannot exceed total budget")
	}
	if err := c.Activities.Validate(); err != nil {
		return err
	}
	if err := c.Rewards.Validate(); err != nil {
		return err
	}
	if c.Activities.CheckIn.Enabled && c.Activities.CheckIn.MaxRewardCents > c.DailyCents {
		return infraerrors.BadRequest("FESTIVAL_LIMIT", "Check-in reward exceeds daily budget")
	}
	for _, p := range c.Activities.Wheel.Prizes {
		if c.Activities.Wheel.Enabled && (p.RewardCents > c.DailyCents || strings.TrimSpace(p.Name) == "") {
			return infraerrors.BadRequest("FESTIVAL_PRIZE", "Prize name is required and reward cannot exceed daily budget")
		}
	}
	if c.Invite && (c.SignupCostCents() > c.DailyCents || festivalCents(c.Rewards.Recharge.Inviter+c.Rewards.Recharge.Invitee) > c.DailyCents) {
		return infraerrors.BadRequest("FESTIVAL_LIMIT", "Combined referral rewards exceed daily budget")
	}
	tiers, err := NormalizeRechargeBonusTiers(c.Tiers)
	if err != nil {
		return infraerrors.BadRequest("FESTIVAL_TIERS", "Invalid top-up bonus tiers: amounts must be unique with at most 2 decimals")
	}
	if c.Recharge && len(tiers) == 0 {
		return infraerrors.BadRequest("FESTIVAL_TIERS", "Configure at least one top-up bonus tier")
	}
	c.Tiers = tiers
	return c.CheckOptions()
}

func loadFestival(ctx context.Context, repo SettingRepository) (*FestivalConfig, error) {
	return loadFestivalFor(ctx, repo, false)
}

func loadFestivalFor(ctx context.Context, repo SettingRepository, signup bool) (*FestivalConfig, error) {
	if repo == nil {
		return nil, nil
	}
	raw, err := repo.GetValue(ctx, FestivalSettingKey)
	if errors.Is(err, ErrSettingNotFound) {
		return nil, nil
	}
	if err != nil || raw == "" {
		return nil, err
	}
	all, err := ReadFestivals(raw)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	c := PickFestival(all, "", now)
	if c != nil && (c.Active(now) || (signup && c.WarmupSignup(now))) {
		return c, nil
	}
	return nil, nil
}

// Keep admin settings and all ordinary order quotes intact outside the window.
func (s *PaymentConfigService) GetCheckoutConfig(ctx context.Context) (*PaymentConfig, error) {
	cfg, err := s.GetPaymentConfig(ctx)
	if err != nil {
		return nil, err
	}
	c, err := loadFestival(ctx, s.settingRepo)
	if err != nil {
		return nil, err
	}
	if c != nil && c.Recharge {
		available, err := c.PaymentAvailable(ctx, s)
		if err != nil {
			return nil, err
		}
		if !available {
			return cfg, nil
		}
		cfg.festival = c
		cfg.FirstRechargeBonusEnabled = false
		cfg.RechargeBonusMode = RechargeBonusModeBonus
		cfg.RechargeBonusTiers = c.Tiers
		cfg.RechargeBonusNotice = "Holiday top-up bonus tiers lock at order creation while campaign budget lasts."
	}
	return cfg, nil
}

func festivalCents(v float64) int64 { return int64(math.Round(v * 100)) }

type FestivalGrant struct {
	Kind, Source                           string
	UserID, FriendID, Amount, FriendAmount int64
	OrderID                                *int64
}
type festivalExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// A settings row lock serializes admission across all nodes. The next statement
// gets a fresh READ COMMITTED snapshot. Payment quotes reserve their entire
// subsidy at order creation, including late settlements. No mutable counters.
func (c *FestivalConfig) Reserve(ctx context.Context, tx festivalExecer, g FestivalGrant) error {
	if c == nil || g.Amount+g.FriendAmount <= 0 {
		return nil
	}
	if c.Paused {
		return ErrFestivalPaused
	}
	if _, err := tx.ExecContext(ctx, "SELECT id FROM settings WHERE key=$1 FOR UPDATE", FestivalSettingKey); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `
 INSERT INTO festival_grants(campaign_key,kind,source,user_id,friend_id,amount_cents,friend_cents,order_id)
 SELECT campaign_key,$3,$4,$5,NULLIF($6::bigint,0),$7,$8,$9 FROM festival_catalog
 WHERE campaign_key=$1 AND cfg->>'revision'=$2 AND cfg->>'paused' IS DISTINCT FROM 'true'
 AND (EXISTS(SELECT 1 FROM active_festival WHERE campaign_key=$1) OR
      ($3='signup' AND `+FestivalWarmupPredicate+`) OR
      ($3='ranking' AND cfg->>'enabled'='true' AND (cfg->>'ends_at')::timestamptz<=statement_timestamp()))
 AND (SELECT COALESCE(sum(cost),0) FROM festival_costs WHERE campaign_key=$1)+$10 <= (cfg->>'total_cents')::bigint
 AND (SELECT COALESCE(sum(cost),0) FROM festival_costs WHERE campaign_key=$1
 AND grant_day=(statement_timestamp() AT TIME ZONE 'Asia/Shanghai')::date)+$10 <= $11::bigint
 ON CONFLICT DO NOTHING`, c.Key, c.Revision, g.Kind, g.Source, g.UserID, g.FriendID, g.Amount, g.FriendAmount, g.OrderID, g.Amount+g.FriendAmount, c.Day(time.Now()).Budget)
	if err != nil {
		return fmt.Errorf("reserve festival reward: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrFestivalBudget
	}
	return nil
}

func (s *RewardActivityService) Festival(ctx context.Context, userID int64) (*FestivalView, error) {
	return s.repo.Festival(ctx, userID)
}
func (s *RewardActivityService) SaveFestival(ctx context.Context, c FestivalConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return s.repo.SaveFestival(ctx, c)
}

func (c *FestivalConfig) CampaignKey() string {
	if c == nil {
		return ""
	}
	return c.Key
}

type festivalRevisionKey struct{}

func WithFestivalRevision(ctx context.Context, revision string) context.Context {
	return context.WithValue(ctx, festivalRevisionKey{}, revision)
}
func ExpectedFestivalRevision(ctx context.Context) string {
	revision, _ := ctx.Value(festivalRevisionKey{}).(string)
	return revision
}
func (s *SettingService) festivalInvite(ctx context.Context) (*FestivalConfig, error) {
	if s == nil {
		return nil, nil
	}
	c, err := loadFestival(ctx, s.settingRepo)
	if err != nil || c == nil || !c.Invite {
		return nil, err
	}
	return c, nil
}
