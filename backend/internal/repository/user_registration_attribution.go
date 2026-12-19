package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func insertRegistrationAttribution(ctx context.Context, client *dbent.Client, userID int64, source service.RegistrationAttribution) error {
	_, err := client.ExecContext(ctx, `
		INSERT INTO user_registration_attributions
		    (user_id, selected_source, source_note, utm_source, utm_medium, utm_campaign, utm_content, utm_term,
		     referrer_host, referrer_url, landing_path, click_id_type, detected_channel, detected_source,
		     country_code, registration_ip, accept_language)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		userID, source.SelectedSource, source.SourceNote, source.UTMSource, source.UTMMedium, source.UTMCampaign, source.UTMContent, source.UTMTerm,
		source.ReferrerHost, source.ReferrerURL, source.LandingPath, source.ClickIDType, source.DetectedChannel, source.DetectedSource,
		source.CountryCode, source.RegistrationIP, source.AcceptLanguage)
	if err != nil {
		return fmt.Errorf("save registration attribution: %w", err)
	}
	return nil
}

// registrationDimensionExprSQL returns a SQL expression computing the bucket value
// for the requested dimension ($dimParam). Expects aliases: a (user_registration_attributions),
// ua (user_affiliates), promo (LATERAL promo_codes).
func registrationDimensionExprSQL(dimParam string) string {
	return fmt.Sprintf(`
		CASE
		    WHEN %s = 'utm' THEN COALESCE(NULLIF(a.utm_source, ''), 'unknown')
		    WHEN %s = 'country' THEN COALESCE(NULLIF(UPPER(a.country_code), ''), 'unknown')
		    WHEN %s = 'landing_page' THEN COALESCE(NULLIF(a.landing_path, ''), 'unknown')
		    WHEN %s = 'auto_source' THEN
		        CASE
		            WHEN COALESCE(a.detected_source, '') <> '' AND a.detected_source <> 'direct' THEN a.detected_source
		            WHEN ua.inviter_id IS NOT NULL THEN 'friend_invite'
		            WHEN COALESCE(promo.code, '') <> '' THEN 'promo_code'
		            WHEN COALESCE(a.detected_source, '') = 'direct' THEN 'direct'
		            WHEN LOWER(COALESCE(a.utm_source, '')) IN ('chatgpt.com', 'chatgpt', 'openai') THEN 'chatgpt'
		            WHEN LOWER(COALESCE(a.utm_source, '')) IN ('festival', 'christmas') THEN 'festival_campaign'
		            WHEN COALESCE(a.utm_source, '') <> '' THEN LOWER(a.utm_source)
		            WHEN COALESCE(a.selected_source, '') <> '' THEN a.selected_source
		            ELSE 'unknown'
		        END
		    WHEN %s = 'auto_channel' THEN
		        CASE
		            WHEN COALESCE(a.detected_channel, '') <> '' AND a.detected_channel <> 'direct' THEN a.detected_channel
		            WHEN ua.inviter_id IS NOT NULL OR COALESCE(promo.code, '') <> '' THEN 'referral_invite'
		            WHEN COALESCE(a.detected_channel, '') = 'direct' THEN 'direct'
		            WHEN LOWER(COALESCE(a.utm_source, '')) IN ('chatgpt.com', 'chatgpt', 'openai') THEN 'ai_search'
		            WHEN LOWER(COALESCE(a.utm_source, '')) IN ('festival', 'christmas') THEN 'email_campaign'
		            WHEN COALESCE(a.utm_source, '') <> '' OR COALESCE(a.selected_source, '') <> '' THEN 'external_referral'
		            ELSE 'unknown'
		        END
		    ELSE COALESCE(NULLIF(a.selected_source, ''), 'unknown')
		END`, dimParam, dimParam, dimParam, dimParam, dimParam)
}

const registrationSourceJoins = `
	FROM users u
	LEFT JOIN user_registration_attributions a ON a.user_id = u.id
	LEFT JOIN user_affiliates ua ON ua.user_id = u.id
	LEFT JOIN LATERAL (
	    SELECT p.code
	    FROM promo_code_usages pu
	    JOIN promo_codes p ON p.id = pu.promo_code_id
	    WHERE pu.user_id = u.id
	    ORDER BY pu.used_at, pu.id
	    LIMIT 1
	) promo ON true`

// RegistrationSourceSummary computes the counters and trend from one statement
// so that newly committed registrations cannot produce conflicting percentages.
func (r *userRepository) RegistrationSourceSummary(ctx context.Context, f service.RegistrationSourceFilter) (*service.RegistrationSourceSummary, error) {
	q, err := r.userProfileIdentitySQL(ctx)
	if err != nil {
		return nil, err
	}
	dimExpr := registrationDimensionExprSQL("$6")
	query := `
		WITH totals AS (
		    SELECT COUNT(*) AS all_count,
		           COUNT(*) FILTER (WHERE created_at >= $3 AND created_at < $4) AS today_count
		    FROM users WHERE deleted_at IS NULL
		), selected_range AS (
		    SELECT to_char(u.created_at AT TIME ZONE $5, 'YYYY-MM-DD') AS local_day,
		           ` + dimExpr + ` AS source,
		           COALESCE(a.selected_source, '') = '' AS unreported
		    ` + registrationSourceJoins + `
		    WHERE u.deleted_at IS NULL AND u.created_at >= $1 AND u.created_at < $2
		), range_totals AS (
		    SELECT COUNT(*) AS range_count,
		           COUNT(*) FILTER (WHERE unreported) AS unreported_count,
		           COUNT(*) FILTER (WHERE source <> 'unknown') AS identified_count
		    FROM selected_range
		), daily AS (
		    SELECT local_day, source, COUNT(*) AS count
		    FROM selected_range GROUP BY local_day, source
		)
		SELECT totals.all_count, totals.today_count, range_totals.range_count,
		       range_totals.unreported_count, range_totals.identified_count,
		       daily.local_day, daily.source, daily.count
		FROM totals CROSS JOIN range_totals LEFT JOIN daily ON true
		ORDER BY daily.local_day, daily.source`

	rows, err := q.QueryContext(ctx, query, f.Start, f.End, f.TodayStart, f.TodayEnd, f.Timezone, f.Dimension)
	if err != nil {
		return nil, fmt.Errorf("query registration source summary: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := &service.RegistrationSourceSummary{
		Channels: []service.RegistrationSourceChannel{},
		Daily:    []service.RegistrationSourceDaily{},
	}
	sources := map[string]int64{}
	for rows.Next() {
		var day, source sql.NullString
		var count sql.NullInt64
		if err := rows.Scan(&out.TotalRegistrations, &out.TodayRegistrations, &out.RangeRegistrations, &out.UnreportedCount, &out.IdentifiedCount, &day, &source, &count); err != nil {
			return nil, err
		}
		if day.Valid {
			sources[source.String] += count.Int64
			out.Daily = append(out.Daily, service.RegistrationSourceDaily{Date: day.String, Source: source.String, Count: count.Int64})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for source, count := range sources {
		pct := 0.0
		if out.RangeRegistrations > 0 {
			pct = float64(count) / float64(out.RangeRegistrations) * 100
		}
		out.Channels = append(out.Channels, service.RegistrationSourceChannel{
			Source: source, Count: count, Percentage: pct,
		})
	}
	sort.Slice(out.Channels, func(i, j int) bool {
		if out.Channels[i].Count != out.Channels[j].Count {
			return out.Channels[i].Count > out.Channels[j].Count
		}
		return out.Channels[i].Source < out.Channels[j].Source
	})
	return out, nil
}

func registrationSourceUserWhereSQL() string {
	return `
	WHERE u.deleted_at IS NULL AND u.created_at >= $1 AND u.created_at < $2
	  AND ($4 = '' OR $4 = ` + registrationDimensionExprSQL("$3") + `)`
}

func registrationSourceUserQuerySQL() string {
	return `
	SELECT u.id, u.email, u.username, u.created_at, u.signup_source,
	       COALESCE(a.selected_source, ''), COALESCE(a.source_note, ''),
	       COALESCE(a.utm_source, ''), COALESCE(a.utm_medium, ''),
	       COALESCE(a.utm_campaign, ''), COALESCE(a.utm_content, ''),
	       COALESCE(a.utm_term, ''),
	       COALESCE(a.referrer_host, ''), COALESCE(a.referrer_url, ''),
	       COALESCE(a.landing_path, ''), COALESCE(a.click_id_type, ''),
	       COALESCE(a.detected_channel, ''), COALESCE(a.detected_source, ''),
	       COALESCE(a.country_code, ''), COALESCE(a.registration_ip, ''),
	       COALESCE(a.accept_language, ''),
	       ua.inviter_id, COALESCE(promo.code, '')` +
		registrationSourceJoins +
		registrationSourceUserWhereSQL() + `
	ORDER BY u.created_at DESC, u.id DESC`
}

func (r *userRepository) ListRegistrationSourceUsers(ctx context.Context, f service.RegistrationSourceFilter, params pagination.PaginationParams) ([]service.RegistrationSourceUser, *pagination.PaginationResult, error) {
	q, err := r.userProfileIdentitySQL(ctx)
	if err != nil {
		return nil, nil, err
	}
	var total int64
	if err := scanSingleRow(ctx, q, `SELECT COUNT(*)`+registrationSourceJoins+registrationSourceUserWhereSQL(),
		[]any{f.Start, f.End, f.Dimension, f.Source}, &total); err != nil {
		return nil, nil, fmt.Errorf("count registration source users: %w", err)
	}
	items := make([]service.RegistrationSourceUser, 0)
	rows, err := q.QueryContext(ctx, registrationSourceUserQuerySQL()+" LIMIT $5 OFFSET $6", f.Start, f.End, f.Dimension, f.Source, params.Limit(), params.Offset())
	if err != nil {
		return nil, nil, fmt.Errorf("list registration source users: %w", err)
	}
	err = forEachRegistrationSourceUser(rows, func(row service.RegistrationSourceUser) error {
		items = append(items, row)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return items, paginationResultFromTotal(total, params), nil
}

func (r *userRepository) ExportRegistrationSourceUsers(ctx context.Context, f service.RegistrationSourceFilter, write func(service.RegistrationSourceUser) error) error {
	q, err := r.userProfileIdentitySQL(ctx)
	if err != nil {
		return err
	}
	rows, err := q.QueryContext(ctx, registrationSourceUserQuerySQL(), f.Start, f.End, f.Dimension, f.Source)
	if err != nil {
		return fmt.Errorf("export registration source users: %w", err)
	}
	return forEachRegistrationSourceUser(rows, write)
}

func resolveRegistrationUserChannelAndSource(u service.RegistrationSourceUser) (channel, source string) {
	hasInvite := u.InviterID != nil
	hasPromo := u.PromoCode != ""
	if u.DetectedSource != "" && u.DetectedSource != service.RegistrationChannelDirect {
		return u.DetectedChannel, u.DetectedSource
	}
	if hasInvite {
		return service.RegistrationChannelReferralInvite, "friend_invite"
	}
	if hasPromo {
		return service.RegistrationChannelReferralInvite, "promo_code"
	}
	if u.DetectedSource == service.RegistrationChannelDirect {
		return service.RegistrationChannelDirect, service.RegistrationChannelDirect
	}
	if u.UTMSource != "" || u.ReferrerHost != "" || u.ClickIDType != "" || u.LandingPath != "" || u.SelectedSource != "" {
		return service.ClassifyRegistrationAttribution(u.RegistrationAttribution, hasInvite, hasPromo)
	}
	return service.RegistrationSourceUnknown, service.RegistrationSourceUnknown
}

func forEachRegistrationSourceUser(rows *sql.Rows, write func(service.RegistrationSourceUser) error) error {
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var u service.RegistrationSourceUser
		var inviter sql.NullInt64
		if err := rows.Scan(
			&u.ID, &u.Email, &u.Username, &u.CreatedAt, &u.SignupSource,
			&u.SelectedSource, &u.SourceNote, &u.UTMSource, &u.UTMMedium, &u.UTMCampaign, &u.UTMContent, &u.UTMTerm,
			&u.ReferrerHost, &u.ReferrerURL, &u.LandingPath, &u.ClickIDType, &u.DetectedChannel, &u.DetectedSource,
			&u.CountryCode, &u.RegistrationIP, &u.AcceptLanguage,
			&inviter, &u.PromoCode,
		); err != nil {
			return err
		}
		if inviter.Valid {
			u.InviterID = &inviter.Int64
		}
		u.ResolvedChannel, u.ResolvedSource = resolveRegistrationUserChannelAndSource(u)
		if err := write(u); err != nil {
			return err
		}
	}
	return rows.Err()
}
