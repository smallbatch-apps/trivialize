package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

func GetSessions(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get Sessions"))
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthenticateSocialUserRequest struct {
	Code string `json:"code"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var data LoginUserRequest

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	userService := services.NewUserService()
	user, err := userService.GetUserByEmail(r.Context(), data.Email)

	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("User not authorised"))
		return
	}

	err = user.ComparePassword(data.Password)

	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("User not authorised"))
		return
	}

	writeSession(w, user)
}

func DemoLogin(w http.ResponseWriter, r *http.Request) {
	user, err := services.NewUserService().GetUserByEmail(r.Context(), models.DemoUserEmail)
	if err != nil {
		log.Println("Demo user unavailable:", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "The demo is not available right now."})
		return
	}
	writeSession(w, user)
}

func writeSession(w http.ResponseWriter, user models.User) {
	tokenString, err := middleware.SignToken(user.Email, user.CompanyID)
	if err != nil {
		log.Println("Could not sign the token", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Could not sign the token"))
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"id": user.ID, "email": user.Email, "name": user.Name, "token": tokenString})
}

func LogoutUser(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Logout User"))
}

func AuthenticateSocialUser(w http.ResponseWriter, r *http.Request) {
	authenticationService := services.NewAuthenticationService()
	accountService := services.NewAccountService()
	userService := services.NewUserService()

	payload := AuthenticateSocialUserRequest{}

	var user models.User

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	tokenURL := "https://oauth2.googleapis.com/token"

	data := url.Values{}
	data.Set("code", payload.Code)
	data.Set("client_id", os.Getenv("GOOGLE_CLIENT_ID"))
	data.Set("client_secret", os.Getenv("GOOGLE_SECRET"))
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", os.Getenv("GOOGLE_REDIRECT_URI"))

	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		fmt.Println("Error making request:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	var tokenResp TokenResponse
	err = json.Unmarshal(body, &tokenResp)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	jwtDetails, _ := authenticationService.DecodeJWT(tokenResp.IDToken)
	provider := r.PathValue("provider")
	account, err := accountService.FindAccountByProvider(r.Context(), provider, jwtDetails.Sub)

	if err != nil {
		user, err = userService.GetUserByEmail(r.Context(), jwtDetails.Email)
		if err != nil {
			user = models.User{
				Email: jwtDetails.Email,
				Name:  jwtDetails.Name,
				Image: jwtDetails.Picture,
			}
			if err := userService.CreateUser(r.Context(), &user); err != nil {
				log.Println("Error creating user", err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Could not create user"))
				return
			}
		}

		account = models.Account{
			Provider:          provider,
			ProviderAccountId: jwtDetails.Sub,
			AccessToken:       tokenResp.AccessToken,
			TokenType:         tokenResp.TokenType,
			IdToken:           tokenResp.IDToken,
			UserID:            user.ID,
		}

		if err := accountService.CreateAccount(r.Context(), &account); err != nil {
			log.Println("Error creating account", err)
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Could not create account"))
			return
		}
	} else {
		user, err = userService.GetUserByID(r.Context(), account.UserID)
		if err != nil {
			log.Println("User does not exist", err)
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("This account has no matching user"))
			return
		}
	}

	tokenString, err := middleware.SignToken(user.Email, user.CompanyID)
	if err != nil {
		log.Println("Could not sign the token", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Could not create account"))
		return
	}

	w.Header().Set("Authorization", fmt.Sprintf("Bearer %s", tokenString))
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "user": user})
}
