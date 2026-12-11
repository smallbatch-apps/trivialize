package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

func CreateRound(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var round models.Round
	if err := json.NewDecoder(r.Body).Decode(&round); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	roundService := services.NewRoundService()
	if err := roundService.Create(r.Context(), companyID, &round); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "round": round})
}

func UpdateRound(w http.ResponseWriter, r *http.Request) {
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

	var payload models.Round
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	roundService := services.NewRoundService()
	round, err := roundService.Edit(r.Context(), id, companyID, payload)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "round": round})
}

type SortableRounds struct {
	RoundIDs []uuid.UUID `json:"round_ids"`
}

func SortRounds(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var rounds SortableRounds
	if err := json.NewDecoder(r.Body).Decode(&rounds); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	sortingService := services.NewSortingService()
	if err := sortingService.UpdateRoundSortOrder(r.Context(), companyID, rounds.RoundIDs); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(rounds)
}

func DeleteRound(w http.ResponseWriter, r *http.Request) {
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

	roundService := services.NewRoundService()
	if err := roundService.Delete(r.Context(), id, companyID); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
