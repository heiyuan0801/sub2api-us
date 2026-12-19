package service

import (
	"time"
)

// SubscriptionCacheData represents cached subscription data
type SubscriptionCacheData struct {
	Status            string
	ExpiresAt         time.Time
	WindowStart       *time.Time
	WindowUsage       float64
	DailyUsage        float64
	WeeklyUsage       float64
	MonthlyUsage      float64
	OverflowToBalance bool
	Version           int64
}
