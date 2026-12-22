package models

import (
	"testing"
	"time"
)

func TestSubscriptionEntitled(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	future, past := now.Add(time.Hour), now.Add(-time.Hour)

	for _, tc := range []struct {
		name string
		sub  Subscription
		want bool
	}{
		{"none", Subscription{Status: "none"}, false},
		{"pending", Subscription{Status: "pending"}, false},
		{"active", Subscription{Status: "active"}, true},
		{"past due", Subscription{Status: "past_due"}, true},
		{"on hold", Subscription{Status: "on_hold"}, false},
		{"paused", Subscription{Status: "paused"}, false},
		{"failed", Subscription{Status: "failed"}, false},
		{"expired", Subscription{Status: "expired"}, false},
		{"cancelled, paid period running", Subscription{Status: "cancelled", PaidUntil: future}, true},
		{"cancelled, paid period over", Subscription{Status: "cancelled", PaidUntil: past}, false},
		{"cancelled, no paid period", Subscription{Status: "cancelled"}, false},
		{"complimentary", Subscription{Status: "none", Complimentary: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.sub.Entitled(now); got != tc.want {
				t.Fatalf("Entitled() = %v, want %v", got, tc.want)
			}
		})
	}
}
