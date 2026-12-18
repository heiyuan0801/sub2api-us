package service

import (
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type FestivalReminderPhase struct {
	Popup     bool   `json:"popup"`
	Notify    bool   `json:"notify"`
	Frequency string `json:"frequency"`
	Text      string `json:"text"`
}

type FestivalReminders struct {
	Home         bool                  `json:"home"`
	Floating     bool                  `json:"floating"`
	FloatingText string                `json:"floating_text"`
	WarmupHours  int                   `json:"warmup_hours"`
	EndHours     int                   `json:"end_hours"`
	WarmupInvite bool                  `json:"warmup_invite"`
	InviteText   string                `json:"invite_text"`
	Warmup       FestivalReminderPhase `json:"warmup"`
	Started      FestivalReminderPhase `json:"started"`
	Ending       FestivalReminderPhase `json:"ending"`
}

// Existing events must not start distributing rewards or mass notifications on upgrade.
func defaultFestivalReminders(fresh bool) *FestivalReminders {
	return &FestivalReminders{
		Home: fresh, Floating: fresh, WarmupInvite: fresh, WarmupHours: 168, EndHours: 24,
		Warmup:  FestivalReminderPhase{Popup: true, Frequency: "once"},
		Started: FestivalReminderPhase{Popup: true, Notify: fresh, Frequency: "once"},
		Ending:  FestivalReminderPhase{Popup: fresh, Notify: fresh, Frequency: "once"},
	}
}

func (r *FestivalReminders) validate() error {
	if r.WarmupHours < 1 || r.WarmupHours > 8760 || r.EndHours < 1 || r.EndHours > 8760 ||
		utf8.RuneCountInString(r.InviteText) > 500 || utf8.RuneCountInString(r.FloatingText) > 32 {
		return infraerrors.BadRequest("FESTIVAL_REMINDER", "Reminder hours must be 1-8760, invite text max 500 chars, floating gift label max 32 chars")
	}
	for _, p := range []FestivalReminderPhase{r.Warmup, r.Started, r.Ending} {
		if utf8.RuneCountInString(p.Text) > 240 || strings.ContainsAny(p.Text, "<>") {
			return infraerrors.BadRequest("FESTIVAL_REMINDER_TEXT", "Reminder copy must be plain text up to 240 characters")
		}
		switch p.Frequency {
		case "once", "daily", "session", "visit":
		default:
			return infraerrors.BadRequest("FESTIVAL_REMINDER_FREQUENCY", "Invalid reminder frequency")
		}
	}
	return nil
}

func (c FestivalConfig) SignupCostCents() int64 {
	return festivalCents(c.Rewards.Signup.Inviter) + festivalCents(c.Rewards.Signup.Invitee)
}

func (c FestivalConfig) WarmupSignup(now time.Time) bool {
	if !c.Enabled || c.Archived || c.Paused || !c.Invite || c.Ops == nil || c.Ops.Reminders == nil {
		return false
	}
	r := c.Ops.Reminders
	return r.WarmupInvite && now.Before(c.StartsAt) && !now.Before(c.StartsAt.Add(-time.Duration(r.WarmupHours)*time.Hour))
}

// Both budget admission and invite attribution recheck the selected campaign
// under the settings row lock. A warmup never enables checkout or paid tasks.
const FestivalWarmupPredicate = `cfg->>'enabled'='true' AND cfg->>'archived' IS DISTINCT FROM 'true'
 AND cfg->>'paused' IS DISTINCT FROM 'true' AND cfg->>'invite'='true'
 AND cfg#>>'{ops,reminders,warmup_invite}'='true'
 AND (cfg->>'starts_at')::timestamptz>statement_timestamp()
 AND (cfg->>'starts_at')::timestamptz<=statement_timestamp() + (cfg#>>'{ops,reminders,warmup_hours}')::int * interval '1 hour'
 AND NOT EXISTS(SELECT FROM active_festival)
 AND campaign_key=(SELECT f.campaign_key FROM festival_catalog f WHERE f.cfg->>'enabled'='true'
    AND f.cfg->>'archived' IS DISTINCT FROM 'true' AND (f.cfg->>'starts_at')::timestamptz>statement_timestamp()
    ORDER BY (f.cfg->>'starts_at')::timestamptz LIMIT 1)`

// Keep a launch phase even for events shorter than the configured ending lead.
func (c *FestivalConfig) ReminderAt(now time.Time) (string, FestivalReminderPhase) {
	if !c.Enabled || c.Paused || c.Archived || !now.Before(c.EndsAt) || c.Ops == nil || c.Ops.Reminders == nil {
		return "", FestivalReminderPhase{}
	}
	r := c.Ops.Reminders
	if now.Before(c.StartsAt) {
		if now.Before(c.StartsAt.Add(-time.Duration(r.WarmupHours) * time.Hour)) {
			return "", FestivalReminderPhase{}
		}
		return "warmup", r.Warmup
	}
	lead := min(time.Duration(r.EndHours)*time.Hour, c.EndsAt.Sub(c.StartsAt)/2)
	if !now.Before(c.EndsAt.Add(-lead)) {
		return "ending", r.Ending
	}
	return "started", r.Started
}
