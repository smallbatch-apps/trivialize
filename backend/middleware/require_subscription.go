package middleware

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

type SubscriptionLookup func(ctx context.Context, companyID uuid.UUID) (models.Subscription, error)

// RequireSubscription leaves reads alone but refuses writes from a company without an active subscription.
func RequireSubscription(lookup SubscriptionLookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				next.ServeHTTP(w, r)
				return
			}
			companyID, ok := GetCompanyID(r)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			sub, err := lookup(r.Context(), companyID)
			if err != nil {
				log.Println("Subscription lookup failed:", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			if !sub.Entitled(time.Now()) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusPaymentRequired)
				json.NewEncoder(w).Encode(map[string]string{"error": "Your subscription isn't active, so your data is read-only."})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
