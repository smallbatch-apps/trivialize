package models

import (
	"time"

	"github.com/google/uuid"
)

// Status is "none" before checkout, otherwise Dodo's subscription status verbatim.
type Subscription struct {
	CompanyID      uuid.UUID `json:"-"`
	Status         string    `json:"status"`
	Complimentary  bool      `json:"complimentary"`
	PaidUntil      time.Time `json:"paid_until"`
	CustomerID     string    `json:"-"`
	SubscriptionID string    `json:"-"`
}

func (s Subscription) Entitled(now time.Time) bool {
	switch {
	case s.Complimentary:
		return true
	case s.Status == "active", s.Status == "past_due":
		return true
	case s.Status == "cancelled":
		return s.PaidUntil.After(now)
	default:
		return false
	}
}
