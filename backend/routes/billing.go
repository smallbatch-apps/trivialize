package routes

import (
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/smallbatch-apps/trivialize/backend/billing"
	"github.com/smallbatch-apps/trivialize/backend/middleware"
	"github.com/smallbatch-apps/trivialize/backend/services"
)

// Client is nil when Dodo isn't configured; checkout, portal and webhooks then answer 503.
type Billing struct {
	Client *billing.Client
}

func (b Billing) available(w http.ResponseWriter) bool {
	if b.Client == nil {
		writeError(w, http.StatusServiceUnavailable, "Billing is not available right now.")
		return false
	}
	return true
}

func (b Billing) GetBilling(w http.ResponseWriter, r *http.Request) {
	companyID, _ := middleware.GetCompanyID(r)
	sub, err := services.NewSubscriptionService().GetForCompany(r.Context(), companyID)
	if err != nil {
		log.Println("Loading subscription failed:", err)
		writeError(w, http.StatusInternalServerError, "Could not load billing.")
		return
	}
	var paidUntil *time.Time
	if !sub.PaidUntil.IsZero() {
		paidUntil = &sub.PaidUntil
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     sub.Status,
		"entitled":   sub.Entitled(time.Now()),
		"paid_until": paidUntil,
		"can_manage": b.Client != nil && sub.CustomerID != "",
	})
}

func (b Billing) CreateCheckout(w http.ResponseWriter, r *http.Request) {
	if !b.available(w) {
		return
	}
	companyID, _ := middleware.GetCompanyID(r)
	email, _ := middleware.GetEmail(r)
	sub, err := services.NewSubscriptionService().GetForCompany(r.Context(), companyID)
	if err != nil {
		log.Println("Loading subscription failed:", err)
		writeError(w, http.StatusInternalServerError, "Could not start checkout.")
		return
	}
	if sub.Entitled(time.Now()) {
		writeError(w, http.StatusConflict, "Your subscription is already active.")
		return
	}
	user, err := services.NewUserService().GetUserByEmail(r.Context(), email)
	if err != nil || user.CompanyID != companyID {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	url, err := b.Client.Checkout(r.Context(), billing.CheckoutRequest{
		CompanyID: companyID.String(), CustomerID: sub.CustomerID, Email: user.Email, Name: user.Name,
	})
	if err != nil {
		log.Println("Creating checkout failed:", err)
		writeError(w, http.StatusBadGateway, "Could not start checkout. Please try again.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (b Billing) CreatePortal(w http.ResponseWriter, r *http.Request) {
	if !b.available(w) {
		return
	}
	companyID, _ := middleware.GetCompanyID(r)
	sub, err := services.NewSubscriptionService().GetForCompany(r.Context(), companyID)
	if err != nil {
		log.Println("Loading subscription failed:", err)
		writeError(w, http.StatusInternalServerError, "Could not open billing.")
		return
	}
	if sub.CustomerID == "" {
		writeError(w, http.StatusNotFound, "There is no billing account to manage yet.")
		return
	}
	url, err := b.Client.Portal(r.Context(), sub.CustomerID)
	if err != nil {
		log.Println("Creating portal session failed:", err)
		writeError(w, http.StatusBadGateway, "Could not open billing. Please try again.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (b Billing) DodoWebhook(w http.ResponseWriter, r *http.Request) {
	if !b.available(w) {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	subscriptionID, err := b.Client.VerifyWebhook(body, r.Header)
	if errors.Is(err, billing.ErrInvalidWebhook) {
		log.Println("Dodo webhook rejected:", err)
		http.Error(w, "invalid webhook", http.StatusUnauthorized)
		return
	}
	if subscriptionID != "" {
		if err := services.NewSubscriptionService().Sync(r.Context(), b.Client, subscriptionID); err != nil {
			log.Println("Dodo webhook sync failed:", err)
			http.Error(w, "sync failed", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
