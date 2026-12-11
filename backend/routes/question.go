package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

// not a model, a serialiser
type Question struct {
	ID   uuid.UUID `json:"id" `
	Text string    `json:"text"`
	Type int       `json:"type"`
}

func CreateResponseQuestion(question models.Question) Question {
	return Question{
		ID:   question.ID,
		Text: question.Text,
		Type: int(question.Type),
	}
}

func UpdateQuestion(w http.ResponseWriter, r *http.Request) {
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

	var payload models.Question
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	questionService := services.NewQuestionService()
	question, err := questionService.EditQuestion(r.Context(), id, companyID, payload)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	responseQuestion := CreateResponseQuestion(question)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responseQuestion)
}

func CreateQuestion(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	question := models.Question{CompanyID: companyID}
	if err := json.NewDecoder(r.Body).Decode(&question); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	question.CompanyID = companyID

	questionService := services.NewQuestionService()
	if err := questionService.CreateQuestion(r.Context(), &question); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "question": question})
}

func DeleteQuestion(w http.ResponseWriter, r *http.Request) {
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

	questionService := services.NewQuestionService()
	if err := questionService.DeleteQuestion(r.Context(), id, companyID); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func GetQuestions(w http.ResponseWriter, r *http.Request) {
	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	questionService := services.NewQuestionService()
	questions, err := questionService.ListQuestions(r.Context(), companyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to retrieve questions"})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "questions": questions})
}

func GetQuestion(w http.ResponseWriter, r *http.Request) {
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

	questionService := services.NewQuestionService()
	question, err := questionService.GetQuestion(r.Context(), id, companyID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Question not found"})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "question": question})
}
