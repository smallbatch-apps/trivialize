package billing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const testWebhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func signedHeader(t *testing.T, wh *standardwebhooks.Webhook, body []byte) http.Header {
	t.Helper()
	now := time.Now()
	sig, err := wh.Sign("msg_test", now, body)
	if err != nil {
		t.Fatal(err)
	}
	h := http.Header{}
	h.Set("webhook-id", "msg_test")
	h.Set("webhook-timestamp", strconv.FormatInt(now.Unix(), 10))
	h.Set("webhook-signature", sig)
	return h
}

func TestVerifyWebhook(t *testing.T) {
	wh, err := standardwebhooks.NewWebhook(testWebhookSecret)
	if err != nil {
		t.Fatal(err)
	}
	subscriptionEvent := []byte(`{"type":"subscription.active","data":{"subscription_id":"sub_123"}}`)
	paymentEvent := []byte(`{"type":"payment.succeeded","data":{"payment_id":"pay_123"}}`)

	t.Run("subscription event returns its id", func(t *testing.T) {
		id, err := verifyWebhook(wh, subscriptionEvent, signedHeader(t, wh, subscriptionEvent))
		if err != nil || id != "sub_123" {
			t.Fatalf("got %q, %v; want sub_123, nil", id, err)
		}
	})

	t.Run("other events are ignored", func(t *testing.T) {
		id, err := verifyWebhook(wh, paymentEvent, signedHeader(t, wh, paymentEvent))
		if err != nil || id != "" {
			t.Fatalf("got %q, %v; want empty, nil", id, err)
		}
	})

	t.Run("tampered body is rejected", func(t *testing.T) {
		header := signedHeader(t, wh, subscriptionEvent)
		tampered := []byte(`{"type":"subscription.active","data":{"subscription_id":"sub_999"}}`)
		if _, err := verifyWebhook(wh, tampered, header); !errors.Is(err, ErrInvalidWebhook) {
			t.Fatalf("err = %v, want ErrInvalidWebhook", err)
		}
	})

	t.Run("unsigned delivery is rejected", func(t *testing.T) {
		if _, err := verifyWebhook(wh, subscriptionEvent, http.Header{}); !errors.Is(err, ErrInvalidWebhook) {
			t.Fatalf("err = %v, want ErrInvalidWebhook", err)
		}
	})
}

func TestSubscription(t *testing.T) {
	for _, tc := range []struct {
		name          string
		body          string
		wantStatus    string
		wantPaidUntil bool
		wantErr       bool
	}{
		{"active trial", `{"subscription_id":"sub_1","status":"active","next_billing_date":"2027-01-05T00:00:00Z","metadata":{"company_id":"c1"},"customer":{"customer_id":"cus_1"}}`, "active", true, false},
		{"cancelled at period end keeps paid period", `{"subscription_id":"sub_1","status":"cancelled","cancel_at_next_billing_date":true,"next_billing_date":"2027-01-05T00:00:00Z","metadata":{"company_id":"c1"},"customer":{"customer_id":"cus_1"}}`, "cancelled", true, false},
		{"cancelled immediately ends paid period", `{"subscription_id":"sub_1","status":"cancelled","next_billing_date":"2027-01-05T00:00:00Z","metadata":{"company_id":"c1"},"customer":{"customer_id":"cus_1"}}`, "cancelled", false, false},
		{"unknown status is an error", `{"subscription_id":"sub_1","status":"trialing","next_billing_date":"2027-01-05T00:00:00Z"}`, "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/subscriptions/sub_1" || r.Header.Get("Authorization") != "Bearer key" {
					http.Error(w, "unexpected request", http.StatusBadRequest)
					return
				}
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			c := &Client{base: srv.URL + "/", apiKey: "key", http: srv.Client()}

			sub, err := c.Subscription(context.Background(), "sub_1")
			if tc.wantErr {
				if err == nil {
					t.Fatal("want error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if sub.Status != tc.wantStatus || sub.CompanyID != "c1" || sub.CustomerID != "cus_1" {
				t.Fatalf("got %+v", sub)
			}
			if sub.PaidUntil.IsZero() == tc.wantPaidUntil {
				t.Fatalf("PaidUntil = %v, want set = %v", sub.PaidUntil, tc.wantPaidUntil)
			}
		})
	}
}

func TestCheckoutPayload(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/checkouts" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"checkout_url":"https://checkout.example/abc"}`))
	}))
	defer srv.Close()
	c := &Client{base: srv.URL + "/", apiKey: "key", productID: "pdt_1", appURL: "https://app.example", http: srv.Client()}

	url, err := c.Checkout(context.Background(), CheckoutRequest{CompanyID: "c1", Email: "a@example.com", Name: "A"})
	if err != nil || url != "https://checkout.example/abc" {
		t.Fatalf("got %q, %v", url, err)
	}
	flags, _ := got["feature_flags"].(map[string]any)
	if flags["allow_discount_code"] != true {
		t.Fatalf("feature_flags = %v, want allow_discount_code true", got["feature_flags"])
	}
	if got["return_url"] != "https://app.example/billing/return" {
		t.Fatalf("return_url = %v", got["return_url"])
	}
	if meta, _ := got["metadata"].(map[string]any); meta["company_id"] != "c1" {
		t.Fatalf("metadata = %v", got["metadata"])
	}
}
