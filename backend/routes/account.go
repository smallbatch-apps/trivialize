package routes

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/models"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

type Account struct {
	ID                uuid.UUID `json:"id" `
	Provider          string    `json:"provider"`
	ProviderAccountId string    `json:"provider_account_id"`
	RefreshToken      string    `json:"refresh_token"`
	AccessToken       string    `json:"access_token"`
	TokenType         string    `json:"token_type"`
	Scope             string    `json:"scope"`
	IdToken           string    `json:"id_token"`
	SessionState      string    `json:"session_state"`
}

func CreateResponseAccount(account models.Account) Account {
	return Account{
		ID:                account.ID,
		Provider:          account.Provider,
		ProviderAccountId: account.ProviderAccountId,
		RefreshToken:      account.RefreshToken,
		AccessToken:       account.AccessToken,
		TokenType:         account.TokenType,
		Scope:             account.Scope,
		IdToken:           account.IdToken,
		SessionState:      account.SessionState,
	}
}

func UpdateAccount(w http.ResponseWriter, r *http.Request) {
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

	var payload models.Account
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	accountService := services.NewAccountService()
	account, err := accountService.UpdateAccountForCompany(r.Context(), id, companyID, payload)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	responseAccount := CreateResponseAccount(account)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(responseAccount)
}

func CreateAccount(w http.ResponseWriter, r *http.Request) {
	var account models.Account
	if err := json.NewDecoder(r.Body).Decode(&account); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	accountService := services.NewAccountService()
	if err := accountService.CreateAccount(r.Context(), &account); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(account)
}

func GetAccounts(w http.ResponseWriter, r *http.Request) {
	providerAccountID := r.URL.Query().Get("provider_account_id")
	provider := r.URL.Query().Get("provider")

	companyID, ok := middleware.GetCompanyID(r)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	accountService := services.NewAccountService()
	accounts, err := accountService.ListAccountsForCompanyByProvider(r.Context(), provider, providerAccountID, companyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(accounts)
}
