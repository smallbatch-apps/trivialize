package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

func TestDemoClaimFollowsCompany(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)

	for _, tc := range []struct {
		name      string
		companyID uuid.UUID
		want      bool
	}{
		{"demo company", models.DemoCompanyID, true},
		{"other company", testCompanyID, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, err := SignToken("someone@example.com", tc.companyID)
			if err != nil {
				t.Fatal(err)
			}
			claims, err := ParseToken(token)
			if err != nil {
				t.Fatal(err)
			}
			if claims.Demo != tc.want {
				t.Fatalf("Demo = %v, want %v", claims.Demo, tc.want)
			}
		})
	}
}

func TestRejectDemo(t *testing.T) {
	for _, tc := range []struct {
		name      string
		companyID uuid.UUID
		want      int
	}{
		{"demo company is refused", models.DemoCompanyID, http.StatusForbidden},
		{"other company passes", testCompanyID, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reached := false
			handler := RejectDemo(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
			}))

			req := httptest.NewRequest(http.MethodPost, "/api/documents/upload", nil)
			req = req.WithContext(context.WithValue(req.Context(), CompanyIDKey, tc.companyID))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if reached != (tc.want == http.StatusOK) {
				t.Fatalf("handler reached = %v", reached)
			}
		})
	}
}
