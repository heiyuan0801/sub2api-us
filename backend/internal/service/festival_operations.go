package service

import (
	"context"
	"encoding/json"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"log/slog"
	"strings"
	"time"
)

var FestivalZone = time.FixedZone("Asia/Shanghai", 8*3600)
var ErrFestivalRule = infraerrors.BadRequest("FESTIVAL_RULE", "Invalid campaign rule, schedule, or quantity")
var ErrFestivalUnavailable = infraerrors.Conflict("FESTIVAL_UNAVAILABLE", "Requirement not met, already claimed, or out of stock")
var ErrFestivalPaused = infraerrors.Conflict("FESTIVAL_PAUSED", "Holiday reward payouts are currently paused")

type FestivalItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Stars   int    `json:"stars"`
	Cents   int64  `json:"cents"`
	Stock   int    `json:"stock"`
	Limit   int    `json:"limit"`
	GroupID int64  `json:"group_id"`
	Percent int    `json:"percent"`
	Hours   int    `json:"hours"`
}
type FestivalDay struct {
	Date   string `json:"date"`
	Budget int64  `json:"budget"`
	Stars  int    `json:"stars"`
	Prize  int    `json:"prize"`
	Boost  int    `json:"boost"`
}

// Social games are independent of paid referrals. Older campaigns opt in explicitly.
type FestivalSocial struct {
	BoostEnabled bool  `json:"boost_enabled"`
	BoostStars   int   `json:"boost_stars"`
	BoostLimit   int   `json:"boost_limit"`
	CutEnabled   bool  `json:"cut_enabled"`
	CutCents     int64 `json:"cut_cents"`
	CutMin       int64 `json:"cut_min"`
	CutMax       int64 `json:"cut_max"`
	HelpLimit    int   `json:"help_limit"`
}

func defaultFestivalSocial() *FestivalSocial {
	return &FestivalSocial{BoostStars: 2, BoostLimit: 5, CutCents: 100, CutMin: 10, CutMax: 30, HelpLimit: 3}
}

type FestivalOptions struct {
	Reminders     *FestivalReminders `json:"reminders"`
	Social        *FestivalSocial    `json:"social"`
	Banner        bool               `json:"banner"`
	Popup         bool               `json:"popup"`
	Snow          bool               `json:"snow"`
	BannerText    string             `json:"banner_text"`
	PopupText     string             `json:"popup_text"`
	Background    string             `json:"background"`
	Warning       int                `json:"warning"`
	IPLimit       int                `json:"ip_limit"`
	DeviceLimit   int                `json:"device_limit"`
	Login         int                `json:"login"`
	APICall       int                `json:"api_call"`
	Streak        int                `json:"streak"`
	Assist        int                `json:"assist"`
	Calendar      int                `json:"calendar"`
	Days          []FestivalDay      `json:"days"`
	Shop          []FestivalItem     `json:"shop"`
	Badge         string             `json:"badge"`
	Ranking       []int64            `json:"ranking"`
	PacketStart   string             `json:"packet_start"`
	PacketMinutes int                `json:"packet_minutes"`
	PacketStock   int                `json:"packet_stock"`
	PacketMin     int64              `json:"packet_min"`
	PacketMax     int64              `json:"packet_max"`
}

// Older campaigns had two Muse tasks. Prefer the image reward, falling back
// to video if only that task was enabled. An explicit zero disables the new task.
func (o *FestivalOptions) UnmarshalJSON(data []byte) error {
	type options FestivalOptions
	var cfg struct {
		options
		APICall *int `json:"api_call"`
		Image   int  `json:"image"`
		Video   int  `json:"video"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	*o = FestivalOptions(cfg.options)
	switch {
	case cfg.APICall != nil:
		o.APICall = *cfg.APICall
	case cfg.Image > 0:
		o.APICall = cfg.Image
	default:
		o.APICall = cfg.Video
	}
	return nil
}

func DefaultFestivalOptions() *FestivalOptions {
	return &FestivalOptions{Social: defaultFestivalSocial(), Banner: true, Popup: true, Snow: true, Warning: 80, IPLimit: 5, DeviceLimit: 1, Login: 1, APICall: 2, Streak: 10, Assist: 5, Calendar: 1, Days: []FestivalDay{}, Badge: "Holiday Star Collector", Ranking: []int64{},
		PacketMinutes: 30, PacketStock: 100, PacketMin: 5, PacketMax: 50,
		Shop: []FestivalItem{
			{"credit", "Balance Gift Pack", "balance", 10, 100, 100, 3, 0, 0, 24},
			{"spin", "Extra Lucky Spin", "draw", 5, 0, 500, 5, 0, 0, 24},
			{"photo", "Image Gen Voucher", "image", 3, 20, 300, 3, 0, 100, 48},
			{"movie", "Video Gen Voucher", "video", 15, 100, 100, 1, 0, 100, 48},
			{"discount", "20% Off Group Voucher", "group", 5, 50, 200, 2, 0, 20, 24},
		}}
}
func (c *FestivalConfig) Defaults() {
	if c.Ops == nil {
		c.Ops = DefaultFestivalOptions()
	}
	if c.Ops.Reminders == nil {
		c.Ops.Reminders = defaultFestivalReminders(false)
	}
	if c.Ops.Social == nil {
		c.Ops.Social = defaultFestivalSocial()
	}
	if c.Tiers == nil {
		c.Tiers = []RechargeBonusTier{}
	}
	if c.Ops.Shop == nil {
		c.Ops.Shop = []FestivalItem{}
	}
	if c.Ops.Days == nil {
		c.Ops.Days = []FestivalDay{}
	}
	if c.Ops.Ranking == nil {
		c.Ops.Ranking = []int64{}
	}
}
func (c *FestivalConfig) CheckOptions() error {
	c.Defaults()
	o := c.Ops
	if err := o.Reminders.validate(); err != nil {
		return err
	}
	g := o.Social
	if (g.CutEnabled || g.BoostEnabled) && (g.HelpLimit < 1 || g.HelpLimit > 100) {
		return infraerrors.BadRequest("FESTIVAL_HELP_LIMIT", "Per-game assist limit must be between 1 and 100")
	}
	if g.BoostEnabled && (g.BoostStars < 1 || g.BoostStars > 10000 || g.BoostLimit < 1 || g.BoostLimit > 1000) {
		return infraerrors.BadRequest("FESTIVAL_BOOST", "Invalid boost stars or max boost limit")
	}
	if g.CutEnabled && (g.CutMin < 1 || g.CutMax < g.CutMin || g.CutMax > g.CutCents || g.CutCents > c.DailyCents || g.CutCents > g.CutMin*1000) {
		return infraerrors.BadRequest("FESTIVAL_CUT", "Invalid bargain slash range or packet value")
	}
	if c.Archived && c.Enabled || len(o.Shop) > 40 || len(o.Ranking) > 50 || len(o.Days) > 366 || len(o.BannerText) > 300 || len(o.PopupText) > 900 || len(o.Badge) > 90 || o.IPLimit < 0 || o.IPLimit > 10000 || o.DeviceLimit < 0 || o.DeviceLimit > 10000 || o.Warning < 1 || o.Warning > 100 {
		return ErrFestivalRule
	}
	if o.Background != "" && !festivalColor.MatchString(o.Background) {
		return ErrFestivalRule
	}
	for _, n := range []int{o.Login, o.APICall, o.Streak, o.Assist, o.Calendar} {
		if n < 0 || n > 10000 {
			return ErrFestivalRule
		}
	}
	seen := map[string]bool{}
	for _, d := range o.Days {
		t, err := time.ParseInLocation("2006-01-02", d.Date, FestivalZone)
		if err != nil || seen[d.Date] || !t.Before(c.EndsAt) || !t.AddDate(0, 0, 1).After(c.StartsAt) || d.Budget < 0 || d.Budget > c.TotalCents || d.Stars < 0 || d.Stars > 10000 || d.Boost < 1 || d.Boost > 100 || d.Prize < 0 || d.Prize >= len(c.Activities.Wheel.Prizes) || c.Activities.Wheel.Prizes[d.Prize].Weight*int64(d.Boost) > 1000000 {
			return ErrFestivalRule
		}
		seen[d.Date] = true
	}
	seen = map[string]bool{}
	for _, p := range o.Shop {
		if !festivalKeyPattern.MatchString(p.ID) || seen[p.ID] || strings.TrimSpace(p.Name) == "" || len(p.Name) > 120 || p.Stars < 1 || p.Stars > 1000000 || p.Stock < 0 || p.Stock > 10000000 || p.Limit < 1 || p.Limit > 100000 || p.GroupID < 0 {
			return ErrFestivalRule
		}
		seen[p.ID] = true
		if p.Kind != "draw" && (p.Cents < 1 || p.Cents > c.TotalCents) {
			return ErrFestivalRule
		}
		switch p.Kind {
		case "image", "video", "group":
			if p.Hours < 1 || p.Hours > 8760 || p.Kind == "group" && (p.Percent < 1 || p.Percent > 100) {
				return ErrFestivalRule
			}
		case "balance", "draw":
		default:
			return ErrFestivalRule
		}
	}
	for _, v := range o.Ranking {
		if v <= 0 || v > c.TotalCents {
			return ErrFestivalRule
		}
	}
	if o.PacketStart != "" {
		t, err := time.Parse(time.RFC3339, o.PacketStart)
		if err != nil || t.Before(c.StartsAt) || !t.Before(c.EndsAt) || o.PacketMinutes < 1 || o.PacketMinutes > 1440 || o.PacketStock < 1 || o.PacketStock > 1000000 || o.PacketMin < 1 || o.PacketMax < o.PacketMin || o.PacketMax > c.TotalCents {
			return ErrFestivalRule
		}
	}
	return nil
}
func (c FestivalConfig) Day(now time.Time) FestivalDay {
	d := FestivalDay{Date: now.In(FestivalZone).Format("2006-01-02"), Budget: c.DailyCents, Boost: 1}
	if c.Ops != nil {
		d.Stars = c.Ops.Calendar
		for _, item := range c.Ops.Days {
			if item.Date == d.Date {
				if item.Budget == 0 {
					item.Budget = c.DailyCents
				}
				return item
			}
		}
	}
	return d
}
func (c *FestivalConfig) Effective(now time.Time) {
	c.Defaults()
	d := c.Day(now)
	if d.Boost > 1 && d.Prize >= 0 && d.Prize < len(c.Activities.Wheel.Prizes) {
		c.Activities.Wheel.Prizes[d.Prize].Weight *= int64(d.Boost)
	}
	if c.Paused {
		c.Activities.Wheel.Enabled = false
		c.Activities.CheckIn.Enabled = false
	}
}

type FestivalBook struct {
	FestivalConfig
	Others []FestivalConfig `json:"others,omitempty"`
}

func ReadFestivals(raw string) ([]FestivalConfig, error) {
	if raw == "" {
		return []FestivalConfig{ChristmasPreset()}, nil
	}
	var b FestivalBook
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, err
	}
	a := append([]FestivalConfig{b.FestivalConfig}, b.Others...)
	for i := range a {
		a[i].Defaults()
	}
	return a, nil
}
func PickFestival(all []FestivalConfig, key string, now time.Time) *FestivalConfig {
	var current, coming, last *FestivalConfig
	for i := range all {
		c := &all[i]
		if key != "" {
			if c.Key == key {
				return c
			}
			continue
		}
		if !c.Enabled || c.Archived {
			continue
		}
		if c.Active(now) {
			current = c
		}
		if c.StartsAt.After(now) && (coming == nil || c.StartsAt.Before(coming.StartsAt)) {
			coming = c
		}
		if !now.Before(c.EndsAt) && (last == nil || c.EndsAt.After(last.EndsAt)) {
			last = c
		}
	}
	if current != nil {
		return current
	}
	if coming != nil {
		return coming
	}
	if last != nil {
		return last
	}
	if len(all) > 0 && key == "" {
		return &all[0]
	}
	return nil
}

type FestivalAction struct {
	Share    string `json:"share"`
	Key      string `json:"key"`
	Revision string `json:"revision"`
	Kind     string `json:"kind"`
	Item     string `json:"item"`
	Request  string `json:"request"`
}
type FestivalSignal struct{ IP, Device, Visitor string }
type festivalContext struct{}

func WithFestivalContext(ctx context.Context, sig FestivalSignal) context.Context {
	return context.WithValue(ctx, festivalContext{}, sig)
}
func FestivalSignals(ctx context.Context) FestivalSignal {
	sig, _ := ctx.Value(festivalContext{}).(FestivalSignal)
	if sig.IP == "" {
		sig.IP = TrialCreditClientIPFromContext(ctx)
	}
	sig.IP = NormalizeTrialCreditIPBucket(sig.IP)
	if len(sig.Device) > 96 || len(sig.Device) < 12 {
		sig.Device = ""
	}
	return sig
}

type festivalRequestKey struct{}

func WithCampaign(ctx context.Context, k string) context.Context {
	return context.WithValue(ctx, festivalRequestKey{}, k)
}
func Campaign(ctx context.Context) string { k, _ := ctx.Value(festivalRequestKey{}).(string); return k }

type FestivalResult struct {
	Share   string `json:"share,omitempty"`
	Cut     int64  `json:"cut,omitempty"`
	Boost   int    `json:"boost,omitempty"`
	Kind    string `json:"kind"`
	Stars   int    `json:"stars"`
	Cents   int64  `json:"cents"`
	Message string `json:"message"`
}
type FestivalQuery struct {
	Key, Kind string
	Page      int
}
type FestivalOperations interface {
	Participate(context.Context, int64, FestivalAction) (FestivalResult, error)
	FestivalUser(context.Context, int64, string, string) (any, error)
	FestivalReport(context.Context, FestivalQuery) (any, error)
	FestivalTick(context.Context) ([]int64, error)
}

func (s *RewardActivityService) Participate(ctx context.Context, uid int64, a FestivalAction) (FestivalResult, error) {
	r, err := s.repo.Participate(ctx, uid, a)
	if err == nil && r.Cents > 0 {
		s.invalidateRewardBalance(ctx, uid)
	}
	return r, err
}
func (s *RewardActivityService) FestivalUser(ctx context.Context, uid int64, key, share string) (any, error) {
	return s.repo.FestivalUser(ctx, uid, key, share)
}
func (s *RewardActivityService) FestivalReport(ctx context.Context, q FestivalQuery) (any, error) {
	return s.repo.FestivalReport(ctx, q)
}
func (s *RewardActivityService) StartFestivalWorker() func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		timer := time.NewTicker(time.Minute)
		defer timer.Stop()
		for {
			run, stop := context.WithTimeout(ctx, 45*time.Second)
			ids, err := s.repo.FestivalTick(run)
			stop()
			for _, id := range ids {
				s.invalidateRewardBalance(ctx, id)
			}
			if err != nil && ctx.Err() == nil {
				slog.Warn("festival maintenance", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}
func (c *FestivalConfig) PaymentAvailable(ctx context.Context, s *PaymentConfigService) (bool, error) {
	if c.Paused {
		return false, nil
	}
	if s.entClient == nil {
		return true, nil
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT COALESCE(sum(cost),0),COALESCE(sum(cost) FILTER (WHERE grant_day=(now() AT TIME ZONE 'Asia/Shanghai')::date),0) FROM festival_costs WHERE campaign_key=$1`, c.Key)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	var total, today int64
	if rows.Next() {
		if err = rows.Scan(&total, &today); err != nil {
			return false, err
		}
	}
	c.Available = min(c.TotalCents-total, c.Day(time.Now()).Budget-today)
	return c.Available > 0, rows.Err()
}
