package middleware

import (
	"net/http"
	"os"

	"github.com/google/uuid"
)

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		companyID, ok := GetCompanyID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		expectedCompanyID, err := uuid.Parse(os.Getenv("TRIVIALIZE_COMPANY_ID"))
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if companyID == expectedCompanyID {
			next.ServeHTTP(w, r)
			return
		}

		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})
}
