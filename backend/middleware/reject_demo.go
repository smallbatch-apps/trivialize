package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/smallbatch-apps/trivialize/backend/models"
)

func RejectDemo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if companyID, ok := GetCompanyID(r); ok && companyID == models.DemoCompanyID {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"error": "Uploads are disabled in the demo."})
			return
		}
		next.ServeHTTP(w, r)
	})
}
