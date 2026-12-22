package routes

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

// bcrypt ignores everything past 72 bytes
const (
	minPasswordBytes = 8
	maxPasswordBytes = 72
)

type SignupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req SignupRequest) normalized() (SignupRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = services.NormalizeEmail(req.Email)

	if req.Name == "" {
		return req, errors.New("Please enter your name.")
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
		return req, errors.New("Please enter a valid email address.")
	}
	if len(req.Password) < minPasswordBytes {
		return req, errors.New("Your password must be at least 8 characters.")
	}
	if len(req.Password) > maxPasswordBytes {
		return req, errors.New("Your password must be at most 72 bytes.")
	}
	return req, nil
}

func SignupUser(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request.")
		return
	}
	req, err := req.normalized()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := services.SignUp(r.Context(), req.Name, req.Email, req.Password)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		writeError(w, http.StatusConflict, "An account with that email already exists.")
		return
	}
	if err != nil {
		log.Println("Sign-up failed:", err)
		writeError(w, http.StatusInternalServerError, "Sign-up failed. Please try again.")
		return
	}
	writeSession(w, user)
}
