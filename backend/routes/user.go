package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

type User struct {
	ID       uuid.UUID `json:"id" `
	Name     string    `json:"name"`
	Image    string    `json:"image"`
	Email    string    `json:"email"`
	Password string    `json:"password"`
}

func CreateResponseUser(user models.User) User {
	return User{
		ID:    user.ID,
		Name:  user.Name,
		Image: user.Image,
		Email: user.Email,
	}
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	userService := services.NewUserService()
	if err := userService.CreateUser(r.Context(), &user); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	responseUser := CreateResponseUser(user)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(responseUser)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if len(email) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	userService := services.NewUserService()
	users, err := userService.FindUsersByEmailForCompany(r.Context(), email, companyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	responseUsers := []User{}
	for _, user := range users {
		responseUsers = append(responseUsers, CreateResponseUser(user))
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responseUsers)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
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

	userService := services.NewUserService()
	user, err := userService.GetUserForCompany(r.Context(), id, companyID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
		return
	}

	responseUser := CreateResponseUser(user)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responseUser)
}
