// Package billing talks to Dodo Payments, which sells the one Trivialize subscription.
package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

var (
	ErrNotConfigured  = errors.New("billing is not configured")
	ErrInvalidWebhook = errors.New("invalid webhook")
)

var knownStatuses = map[string]bool{
	"pending": true, "active": true, "past_due": true, "on_hold": true,
	"paused": true, "cancelled": true, "failed": true, "expired": true,
}

type Client struct {
	base      string
	apiKey    string
	productID string
	appURL    string
	webhook   *standardwebhooks.Webhook
	http      *http.Client
}

// Subscription is Dodo's view of a subscription; CompanyID is echoed back from checkout metadata.
type Subscription struct {
	ID, CustomerID, CompanyID, Status string
	PaidUntil                         time.Time
}

type CheckoutRequest struct {
	CompanyID, CustomerID, Email, Name string
}

func FromEnv() (*Client, error) {
	apiKey, webhookSecret, productID, appURL := os.Getenv("DODO_API_KEY"), os.Getenv("DODO_WEBHOOK_SECRET"), os.Getenv("DODO_PRODUCT_ID"), os.Getenv("APP_URL")
	if apiKey == "" || webhookSecret == "" || productID == "" || appURL == "" {
		return nil, ErrNotConfigured
	}
	return New(apiKey, webhookSecret, productID, appURL, os.Getenv("DODO_LIVE") == "true")
}

func New(apiKey, webhookSecret, productID, appURL string, live bool) (*Client, error) {
	wh, err := standardwebhooks.NewWebhook(webhookSecret)
	if err != nil {
		return nil, fmt.Errorf("dodo webhook secret: %w", err)
	}
	base := "https://test.dodopayments.com/"
	if live {
		base = "https://live.dodopayments.com/"
	}
	return &Client{
		base: base, apiKey: apiKey, productID: productID, appURL: strings.TrimRight(appURL, "/"),
		webhook: wh, http: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) Checkout(ctx context.Context, req CheckoutRequest) (string, error) {
	customer := map[string]string{"email": req.Email, "name": req.Name}
	if req.CustomerID != "" {
		customer = map[string]string{"customer_id": req.CustomerID}
	}
	body := map[string]any{
		"product_cart":  []map[string]any{{"product_id": c.productID, "quantity": 1}},
		"customer":      customer,
		"return_url":    c.appURL + "/billing/return",
		"metadata":      map[string]string{"company_id": req.CompanyID},
		"feature_flags": map[string]bool{"allow_discount_code": true},
	}
	var res struct {
		CheckoutURL string `json:"checkout_url"`
	}
	if err := c.do(ctx, "POST", "checkouts", body, &res); err != nil {
		return "", err
	}
	return res.CheckoutURL, nil
}

func (c *Client) Portal(ctx context.Context, customerID string) (string, error) {
	var res struct {
		Link string `json:"link"`
	}
	path := "customers/" + url.PathEscape(customerID) + "/customer-portal/session?return_url=" + url.QueryEscape(c.appURL+"/questions")
	if err := c.do(ctx, "POST", path, nil, &res); err != nil {
		return "", err
	}
	return res.Link, nil
}

// VerifyWebhook returns the subscription a delivery concerns, or "" when it isn't about one.
func (c *Client) VerifyWebhook(body []byte, header http.Header) (string, error) {
	return verifyWebhook(c.webhook, body, header)
}

func verifyWebhook(wh *standardwebhooks.Webhook, body []byte, header http.Header) (string, error) {
	if err := wh.Verify(body, header); err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			SubscriptionID string `json:"subscription_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidWebhook, err)
	}
	if !strings.HasPrefix(event.Type, "subscription.") {
		return "", nil
	}
	return event.Data.SubscriptionID, nil
}

func (c *Client) Subscription(ctx context.Context, id string) (Subscription, error) {
	var res struct {
		SubscriptionID          string            `json:"subscription_id"`
		Status                  string            `json:"status"`
		NextBillingDate         time.Time         `json:"next_billing_date"`
		CancelAtNextBillingDate bool              `json:"cancel_at_next_billing_date"`
		Metadata                map[string]string `json:"metadata"`
		Customer                struct {
			CustomerID string `json:"customer_id"`
		} `json:"customer"`
	}
	if err := c.do(ctx, "GET", "subscriptions/"+url.PathEscape(id), nil, &res); err != nil {
		return Subscription{}, err
	}
	if !knownStatuses[res.Status] {
		return Subscription{}, fmt.Errorf("dodo subscription %s has unknown status %q", id, res.Status)
	}
	sub := Subscription{
		ID: res.SubscriptionID, CustomerID: res.Customer.CustomerID, CompanyID: res.Metadata["company_id"],
		Status: res.Status, PaidUntil: res.NextBillingDate,
	}
	if res.Status == "cancelled" && !res.CancelAtNextBillingDate {
		sub.PaidUntil = time.Time{}
	}
	return sub, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("dodo %s %s: %s: %s", method, strings.SplitN(path, "?", 2)[0], resp.Status, bytes.TrimSpace(msg))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
