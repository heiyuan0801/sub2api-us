package service

import (
	"context"
	"fmt"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/compositemodelroute"
	"github.com/Wei-Shaw/sub2api/ent/group"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/subscriptionplan"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

// normalizePlanCurrency validates and normalizes the display-only currency label.
// Empty means "no label" and is kept as-is so existing plans stay unchanged.
func normalizePlanCurrency(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	currency, err := payment.NormalizePaymentCurrency(raw)
	if err != nil {
		return "", infraerrors.BadRequest("PLAN_CURRENCY_INVALID", "currency must be a 3-letter ISO currency code")
	}
	return currency, nil
}

// validatePlanRequired checks that all required fields for a plan are provided.
func validatePlanRequired(name string, groupID int64, price float64, validityDays int, validityUnit string, originalPrice *float64) error {
	if strings.TrimSpace(name) == "" {
		return infraerrors.BadRequest("PLAN_NAME_REQUIRED", "plan name is required")
	}
	if groupID <= 0 {
		return infraerrors.BadRequest("PLAN_GROUP_REQUIRED", "group is required")
	}
	if !validPlanPrice(price) {
		return infraerrors.BadRequest("PLAN_PRICE_INVALID", "price must be > 0")
	}
	if validityDays <= 0 {
		return infraerrors.BadRequest("PLAN_VALIDITY_REQUIRED", "validity days must be > 0")
	}
	if strings.TrimSpace(validityUnit) == "" {
		return infraerrors.BadRequest("PLAN_VALIDITY_UNIT_REQUIRED", "validity unit is required")
	}
	if originalPrice != nil && *originalPrice < 0 {
		return infraerrors.BadRequest("PLAN_ORIGINAL_PRICE_INVALID", "original price must be >= 0")
	}
	return nil
}

// validatePlanPatch validates only the non-nil fields in a patch update.
func validatePlanPatch(req UpdatePlanRequest) error {
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return infraerrors.BadRequest("PLAN_NAME_REQUIRED", "plan name is required")
	}
	if req.GroupID != nil && *req.GroupID <= 0 {
		return infraerrors.BadRequest("PLAN_GROUP_REQUIRED", "group is required")
	}
	if req.Price != nil && !validPlanPrice(*req.Price) {
		return infraerrors.BadRequest("PLAN_PRICE_INVALID", "price must be > 0")
	}
	if req.ValidityDays != nil && *req.ValidityDays <= 0 {
		return infraerrors.BadRequest("PLAN_VALIDITY_REQUIRED", "validity days must be > 0")
	}
	if req.ValidityUnit != nil && strings.TrimSpace(*req.ValidityUnit) == "" {
		return infraerrors.BadRequest("PLAN_VALIDITY_UNIT_REQUIRED", "validity unit is required")
	}
	if req.OriginalPrice != nil && *req.OriginalPrice < 0 {
		return infraerrors.BadRequest("PLAN_ORIGINAL_PRICE_INVALID", "original price must be >= 0")
	}
	if req.WaffoProductID != nil && len(strings.TrimSpace(*req.WaffoProductID)) > 128 {
		return infraerrors.BadRequest("PLAN_WAFFO_PRODUCT_ID_INVALID", "waffo_product_id must be <= 128 characters")
	}
	return nil
}

func validPlanPrice(value float64) bool {
	if !(value >= 0.01 && value < 1e12) {
		return false
	}
	amount := decimal.NewFromFloat(value)
	return amount.Equal(amount.Round(2))
}

// --- Plan CRUD ---

// PlanGroupInfo holds the group details needed for subscription plan display.
type PlanGroupInfo struct {
	Platform                  string   `json:"platform"`
	Name                      string   `json:"name"`
	Description               string   `json:"description"`
	RateMultiplier            float64  `json:"rate_multiplier"`
	PeakRateEnabled           bool     `json:"peak_rate_enabled"`
	PeakStart                 string   `json:"peak_start"`
	PeakEnd                   string   `json:"peak_end"`
	PeakRateMultiplier        float64  `json:"peak_rate_multiplier"`
	DailyLimitUSD             *float64 `json:"daily_limit_usd"`
	WeeklyLimitUSD            *float64 `json:"weekly_limit_usd"`
	MonthlyLimitUSD           *float64 `json:"monthly_limit_usd"`
	WindowHours               int      `json:"window_hours"`
	WindowLimitUSD            *float64 `json:"window_limit_usd"`
	AllowBalanceOverflow      bool     `json:"allow_balance_overflow"`
	ImageRateIndependent      bool     `json:"image_rate_independent"`
	ImageRateMultiplier       float64  `json:"image_rate_multiplier"`
	VideoRateIndependent      bool     `json:"video_rate_independent"`
	VideoRateMultiplier       float64  `json:"video_rate_multiplier"`
	LongContextPricingEnabled bool     `json:"long_context_pricing_enabled"`
	ModelScopes               []string `json:"supported_model_scopes"`

	// 不对外输出；handler 按请求语言用它换出 Name / Description 的译文。
	I18n GroupI18n `json:"-"`
}

// GetGroupInfoMap returns a map of group_id → PlanGroupInfo for the given plans.
func (s *PaymentConfigService) GetGroupInfoMap(ctx context.Context, plans []*dbent.SubscriptionPlan) map[int64]PlanGroupInfo {
	ids := make([]int64, 0, len(plans))
	seen := make(map[int64]bool)
	for _, p := range plans {
		if !seen[p.GroupID] {
			seen[p.GroupID] = true
			ids = append(ids, p.GroupID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	groups, err := s.entClient.Group.Query().Where(group.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil
	}
	m := make(map[int64]PlanGroupInfo, len(groups))
	for _, g := range groups {
		desc := ""
		if g.Description != nil {
			desc = *g.Description
		}
		m[int64(g.ID)] = PlanGroupInfo{
			Platform:                  g.Platform,
			Name:                      g.Name,
			Description:               desc,
			RateMultiplier:            g.RateMultiplier,
			PeakRateEnabled:           g.PeakRateEnabled,
			PeakStart:                 g.PeakStart,
			PeakEnd:                   g.PeakEnd,
			PeakRateMultiplier:        g.PeakRateMultiplier,
			DailyLimitUSD:             g.DailyLimitUsd,
			WeeklyLimitUSD:            g.WeeklyLimitUsd,
			MonthlyLimitUSD:           g.MonthlyLimitUsd,
			WindowHours:               g.WindowHours,
			WindowLimitUSD:            g.WindowLimitUsd,
			AllowBalanceOverflow:      g.AllowBalanceOverflow,
			ImageRateIndependent:      g.ImageRateIndependent,
			ImageRateMultiplier:       g.ImageRateMultiplier,
			VideoRateIndependent:      g.VideoRateIndependent,
			VideoRateMultiplier:       g.VideoRateMultiplier,
			LongContextPricingEnabled: g.LongContextPricingEnabled,
			ModelScopes:               g.SupportedModelScopes,
			I18n:                      g.I18n,
		}
	}
	return m
}

// ListPublicPlansForSale returns purchasable subscription plans visible on the
// public subscription pricing page.
//
// When userID > 0, visibility matches ListPlansForSale (including user/group
// targeted plans). When userID <= 0 (anonymous visitor), only plans with
// visibility_scope "" or "all" on active subscription groups are returned.
func (s *PaymentConfigService) ListPublicPlansForSale(ctx context.Context, userID int64) ([]*dbent.SubscriptionPlan, error) {
	if userID > 0 {
		return s.ListPlansForSale(ctx, userID)
	}
	plans, err := s.entClient.SubscriptionPlan.Query().Where(subscriptionplan.ForSaleEQ(true)).
		Order(subscriptionplan.BySortOrder(), subscriptionplan.ByID()).All(ctx)
	if err != nil || len(plans) == 0 {
		return plans, err
	}
	candidateGroupIDs := make([]int64, 0, len(plans))
	publicPlans := make([]*dbent.SubscriptionPlan, 0, len(plans))
	for _, plan := range plans {
		if !canSeePaymentPlan(plan, 0, nil) {
			continue
		}
		publicPlans = append(publicPlans, plan)
		candidateGroupIDs = append(candidateGroupIDs, plan.GroupID)
	}
	if len(publicPlans) == 0 {
		return []*dbent.SubscriptionPlan{}, nil
	}
	activeIDs, err := s.entClient.Group.Query().Where(
		group.IDIn(candidateGroupIDs...), group.StatusEQ(StatusActive), group.SubscriptionTypeEQ(SubscriptionTypeSubscription),
	).IDs(ctx)
	if err != nil {
		return nil, err
	}
	activeGroups := make(map[int64]bool, len(activeIDs))
	for _, id := range activeIDs {
		activeGroups[id] = true
	}
	result := make([]*dbent.SubscriptionPlan, 0, len(publicPlans))
	for _, plan := range publicPlans {
		if activeGroups[plan.GroupID] {
			result = append(result, plan)
		}
	}
	return result, nil
}

// ListEnabledCompositeRoutesByGroupIDs returns enabled composite model routes
// grouped by group_id, ordered by priority then ID.
func (s *PaymentConfigService) ListEnabledCompositeRoutesByGroupIDs(ctx context.Context, groupIDs []int64) (map[int64][]CompositeRouteSummary, error) {
	out := make(map[int64][]CompositeRouteSummary)
	if s == nil || s.entClient == nil || len(groupIDs) == 0 {
		return out, nil
	}
	dedup := make([]int64, 0, len(groupIDs))
	seen := make(map[int64]bool, len(groupIDs))
	for _, id := range groupIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			dedup = append(dedup, id)
		}
	}
	if len(dedup) == 0 {
		return out, nil
	}
	rows, err := s.entClient.CompositeModelRoute.Query().
		Where(
			compositemodelroute.GroupIDIn(dedup...),
			compositemodelroute.EnabledEQ(true),
		).
		Order(
			dbent.Asc(compositemodelroute.FieldPriority),
			dbent.Asc(compositemodelroute.FieldID),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.GroupID] = append(out[row.GroupID], CompositeRouteSummary{
			PublicModel:    row.PublicModel,
			MatchType:      row.MatchType,
			TargetPlatform: row.TargetPlatform,
			UpstreamModel:  row.UpstreamModel,
		})
	}
	return out, nil
}

func (s *PaymentConfigService) ListPlans(ctx context.Context) ([]*dbent.SubscriptionPlan, error) {
	return s.entClient.SubscriptionPlan.Query().Order(subscriptionplan.BySortOrder(), subscriptionplan.ByID()).All(ctx)
}

func (s *PaymentConfigService) ListPlansForSale(ctx context.Context, userID int64) ([]*dbent.SubscriptionPlan, error) {
	plans, err := s.entClient.SubscriptionPlan.Query().Where(subscriptionplan.ForSaleEQ(true)).
		Order(subscriptionplan.BySortOrder(), subscriptionplan.ByID()).All(ctx)
	if err != nil || len(plans) == 0 {
		return plans, err
	}
	activeIDs := make([]int64, 0, len(plans))
	var groups map[int64]bool
	for _, plan := range plans {
		activeIDs = append(activeIDs, plan.GroupID)
		if groups == nil && plan.VisibilityScope == "groups" {
			groups, err = planViewerGroups(ctx, s.entClient, userID)
			if err != nil {
				return nil, err
			}
		}
	}
	activeIDs, err = s.entClient.Group.Query().Where(
		group.IDIn(activeIDs...), group.StatusEQ(StatusActive), group.SubscriptionTypeEQ(SubscriptionTypeSubscription),
	).IDs(ctx)
	if err != nil {
		return nil, err
	}
	activeGroups := make(map[int64]bool, len(activeIDs))
	for _, id := range activeIDs {
		activeGroups[id] = true
	}
	result := make([]*dbent.SubscriptionPlan, 0, len(plans))
	for _, plan := range plans {
		if activeGroups[plan.GroupID] && canSeePaymentPlan(plan, userID, groups) {
			result = append(result, plan)
		}
	}
	return result, nil
}

func (s *PaymentConfigService) CreatePlan(ctx context.Context, req CreatePlanRequest) (*dbent.SubscriptionPlan, error) {
	if err := validatePlanRequired(req.Name, req.GroupID, req.Price, req.ValidityDays, req.ValidityUnit, req.OriginalPrice); err != nil {
		return nil, err
	}
	currency, err := normalizePlanCurrency(req.Currency)
	if err != nil {
		return nil, err
	}
	presentation, err := normalizePlanPresentation(ctx, s.entClient, req.PlanPresentation)
	if err != nil {
		return nil, err
	}
	if err := validatePlanGroup(ctx, s.entClient, req.GroupID); err != nil {
		return nil, err
	}
	waffoProductID := strings.TrimSpace(req.WaffoProductID)
	if len(waffoProductID) > 128 {
		return nil, infraerrors.BadRequest("PLAN_WAFFO_PRODUCT_ID_INVALID", "waffo_product_id must be <= 128 characters")
	}
	b := s.entClient.SubscriptionPlan.Create().
		SetGroupID(req.GroupID).SetName(req.Name).SetDescription(req.Description).
		SetPrice(req.Price).SetCurrency(currency).SetValidityDays(req.ValidityDays).SetValidityUnit(req.ValidityUnit).
		SetFeatures(req.Features).SetProductName(req.ProductName).SetWaffoProductID(waffoProductID).
		SetForSale(req.ForSale).SetSortOrder(req.SortOrder).
		SetDisplayTags(presentation.DisplayTags).SetVisibilityScope(presentation.VisibilityScope).
		SetVisibilityUserIds(presentation.VisibilityUserIDs).SetVisibilityGroupIds(presentation.VisibilityGroupIDs)
	if req.OriginalPrice != nil {
		b.SetOriginalPrice(*req.OriginalPrice)
	}
	return b.Save(ctx)
}

// UpdatePlan updates a subscription plan by ID (patch semantics).
// NOTE: This function exceeds 30 lines due to per-field nil-check patch update boilerplate
// plus a validation guard for non-nil fields.
func (s *PaymentConfigService) UpdatePlan(ctx context.Context, id int64, req UpdatePlanRequest) (*dbent.SubscriptionPlan, error) {
	if err := validatePlanPatch(req); err != nil {
		return nil, err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	current, err := lockPlan(ctx, client, id)
	if err != nil {
		return nil, err
	}
	u := client.SubscriptionPlan.UpdateOneID(id)
	if req.GroupID != nil {
		if *req.GroupID != current.GroupID {
			if err := validatePlanGroup(ctx, client, *req.GroupID); err != nil {
				return nil, err
			}
		}
		u.SetGroupID(*req.GroupID)
	}
	if req.Name != nil {
		u.SetName(*req.Name)
	}
	if req.Description != nil {
		u.SetDescription(*req.Description)
	}
	if req.Price != nil {
		u.SetPrice(*req.Price)
	}
	if req.OriginalPrice != nil {
		u.SetOriginalPrice(*req.OriginalPrice)
	}
	if req.Currency != nil {
		currency, err := normalizePlanCurrency(*req.Currency)
		if err != nil {
			return nil, err
		}
		u.SetCurrency(currency)
	}
	if req.ValidityDays != nil {
		u.SetValidityDays(*req.ValidityDays)
	}
	if req.ValidityUnit != nil {
		u.SetValidityUnit(*req.ValidityUnit)
	}
	if req.Features != nil {
		u.SetFeatures(*req.Features)
	}
	if req.ProductName != nil {
		u.SetProductName(*req.ProductName)
	}
	if req.WaffoProductID != nil {
		u.SetWaffoProductID(strings.TrimSpace(*req.WaffoProductID))
	}
	if req.ForSale != nil {
		u.SetForSale(*req.ForSale)
	}
	if req.SortOrder != nil {
		u.SetSortOrder(*req.SortOrder)
	}
	if req.DisplayTags != nil || req.VisibilityScope != nil || req.VisibilityUserIDs != nil || req.VisibilityGroupIDs != nil {
		meta := PlanPresentationFromPlan(current)
		if req.DisplayTags != nil {
			meta.DisplayTags = *req.DisplayTags
		}
		if req.VisibilityScope != nil {
			meta.VisibilityScope = *req.VisibilityScope
		}
		if req.VisibilityUserIDs != nil {
			meta.VisibilityUserIDs = *req.VisibilityUserIDs
		}
		if req.VisibilityGroupIDs != nil {
			meta.VisibilityGroupIDs = *req.VisibilityGroupIDs
		}
		meta, err = normalizePlanPresentation(ctx, client, meta)
		if err != nil {
			return nil, err
		}
		u.SetDisplayTags(meta.DisplayTags).SetVisibilityScope(meta.VisibilityScope).
			SetVisibilityUserIds(meta.VisibilityUserIDs).SetVisibilityGroupIds(meta.VisibilityGroupIDs)
	}
	result, err := u.Save(ctx)
	if err != nil {
		return nil, err
	}
	if current.Price != result.Price {
		if err := ensureNoPendingPlanPrice(ctx, client, id); err != nil {
			return nil, err
		}
		if _, err := insertPlanPriceChange(ctx, client, current, result.Price, strings.TrimSpace(req.PriceReason), req.ActorID, nil); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result.Unwrap(), nil
}

func (s *PaymentConfigService) DeletePlan(ctx context.Context, id, actorID int64) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	if _, err := lockPlan(ctx, client, id); err != nil {
		return err
	}
	count, err := client.PaymentOrder.Query().
		Where(paymentorder.PlanIDEQ(id), paymentorder.StatusIn(pendingOrderStatuses...)).Count(ctx)
	if err != nil {
		return fmt.Errorf("check pending orders: %w", err)
	}
	if count > 0 {
		return infraerrors.Conflict("PENDING_ORDERS",
			fmt.Sprintf("this plan has %d in-progress orders and cannot be deleted — wait for orders to complete first", count))
	}
	if _, err := client.ExecContext(ctx, "UPDATE subscription_plan_price_changes SET status='cancelled', cancelled_by=$2, resolved_at=now() WHERE plan_id=$1 AND status='pending'", id, actorID); err != nil {
		return err
	}
	if err := client.SubscriptionPlan.DeleteOneID(id).Exec(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func validatePlanGroup(ctx context.Context, client *dbent.Client, id int64) error {
	exists, err := client.Group.Query().Where(group.IDEQ(id), group.SubscriptionTypeEQ(SubscriptionTypeSubscription)).Exist(ctx)
	if err == nil && !exists {
		return infraerrors.BadRequest("GROUP_TYPE_MISMATCH", "a subscription group is required")
	}
	return err
}

// GetPlan returns a subscription plan by ID.
func (s *PaymentConfigService) GetPlan(ctx context.Context, id int64) (*dbent.SubscriptionPlan, error) {
	plan, err := s.entClient.SubscriptionPlan.Get(ctx, id)
	if err != nil {
		return nil, infraerrors.NotFound("PLAN_NOT_FOUND", "subscription plan not found")
	}
	return plan, nil
}
