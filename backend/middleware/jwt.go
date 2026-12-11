package middleware

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
)

type contextKey string

const CompanyIDKey contextKey = "company_id"

func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// hardcoded for dev/testing; real JWT validation isn't wired up yet
		companyID, err := uuid.Parse(os.Getenv("TRIVIALIZE_COMPANY_ID"))

		if err != nil {
			log.Println(err)
			http.Error(w, "Failed to parse company id", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), CompanyIDKey, companyID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetCompanyID(r *http.Request) (uuid.UUID, bool) {
	companyID, ok := r.Context().Value(CompanyIDKey).(uuid.UUID)
	return companyID, ok
}
