package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

func ListSeries(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	seriesService := services.NewSeriesService()
	series, err := seriesService.ListAll(r.Context(), companyID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "series": series})
}

func UpdateSeries(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
		return
	}

	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var payload models.Series
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	seriesService := services.NewSeriesService()
	series, err := seriesService.Edit(r.Context(), id, companyID, payload)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "series": series})
}

func CreateSeries(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var payload models.Series
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	payload.CompanyID = companyID

	seriesService := services.NewSeriesService()
	if err := seriesService.Create(r.Context(), &payload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "series": payload})
}

func ListRecentQuestionUsageForSeries(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
		return
	}

	since, err := time.Parse(time.RFC3339, r.URL.Query().Get("since"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid or missing since"})
		return
	}

	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	seriesService := services.NewSeriesService()
	usage, err := seriesService.ListRecentQuestionUsage(r.Context(), id, companyID, since)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "usage": usage})
}

func DeleteSeries(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
		return
	}

	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	seriesService := services.NewSeriesService()
	if err := seriesService.Delete(r.Context(), id, companyID); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
