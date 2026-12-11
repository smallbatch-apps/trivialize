package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

func GetTags(w http.ResponseWriter, r *http.Request) {
	tagService := services.NewTagService()
	tags, err := tagService.ListTags(r.Context())

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to retrieve tags"})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "tags": tags})
}

type QuestionTags struct {
	QuestionID uuid.UUID   `json:"question_id"`
	TagIDs     []uuid.UUID `json:"tag_ids"`
}

func SetQuestionTags(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var questionTags QuestionTags
	if err := json.NewDecoder(r.Body).Decode(&questionTags); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	questionService := services.NewQuestionService()
	if _, err := questionService.GetQuestion(r.Context(), questionTags.QuestionID, companyID); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	tagService := services.NewTagService()
	if err := tagService.SetQuestionTags(r.Context(), questionTags.QuestionID, questionTags.TagIDs); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type RoundTags struct {
	RoundID uuid.UUID   `json:"round_id"`
	TagIDs  []uuid.UUID `json:"tag_ids"`
}

func SetRoundTags(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	var roundTags RoundTags
	if err := json.NewDecoder(r.Body).Decode(&roundTags); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	roundService := services.NewRoundService()
	if _, err := roundService.Get(r.Context(), roundTags.RoundID, companyID); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	tagService := services.NewTagService()
	if err := tagService.SetRoundTags(r.Context(), roundTags.RoundID, roundTags.TagIDs); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
