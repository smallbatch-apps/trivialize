package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

type RoundResponse struct {
	ID            uuid.UUID         `json:"id"`
	Text          string            `json:"text"`
	Sort          int               `json:"sort"`
	QuestionCount int               `json:"question_count"`
	Tags          []models.Tag      `json:"tags"`
	Questions     []models.Question `json:"questions"`
}

func GetQuestionRoundsForEvent(w http.ResponseWriter, r *http.Request) {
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

	questionRoundService := services.NewQuestionRoundService()
	rounds, err := questionRoundService.GetQuestionRoundsForEvent(r.Context(), id, companyID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Cannot find rounds for this event"})
		return
	}

	var roundResponses []RoundResponse
	for _, round := range rounds {

		roundResp := RoundResponse{
			ID:            round.ID,
			Text:          round.Text,
			Sort:          round.Sort,
			Tags:          round.Tags,
			QuestionCount: round.QuestionCount,
			Questions:     []models.Question{},
		}

		for _, questionRound := range round.Questions {
			roundResp.Questions = append(roundResp.Questions, questionRound.Question)
		}

		roundResponses = append(roundResponses, roundResp)
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "rounds": roundResponses})
}

type RoundQuestions struct {
	QuestionIDs []uuid.UUID `json:"question_ids"`
}

func SetQuestionRounds(w http.ResponseWriter, r *http.Request) {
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

	var roundQuestions RoundQuestions
	if err := json.NewDecoder(r.Body).Decode(&roundQuestions); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	questionRoundService := services.NewQuestionRoundService()
	if err := questionRoundService.SetRoundQuestions(r.Context(), id, companyID, roundQuestions.QuestionIDs); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
