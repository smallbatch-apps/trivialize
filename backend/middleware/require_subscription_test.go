package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

func TestRequireSubscription(t *testing.T) {
	lapsed := func(context.Context, uuid.UUID) (models.Subscription, error) {
		return models.Subscription{Status: "on_hold"}, nil
	}
	active := func(context.Context, uuid.UUID) (models.Subscription, error) {
		return models.Subscription{Status: "active"}, nil
	}

	for _, tc := range []struct {
		name   string
		method string
		lookup SubscriptionLookup
		want   int
	}{
		{"lapsed company can read", http.MethodGet, lapsed, http.StatusOK},
		{"lapsed company cannot write", http.MethodPost, lapsed, http.StatusPaymentRequired},
		{"lapsed company cannot delete", http.MethodDelete, lapsed, http.StatusPaymentRequired},
		{"active company can write", http.MethodPatch, active, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := RequireSubscription(tc.lookup)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
			req := httptest.NewRequest(tc.method, "/api/questions", nil)
			req = req.WithContext(context.WithValue(req.Context(), CompanyIDKey, testCompanyID))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
