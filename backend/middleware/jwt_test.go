package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "test-secret"

var testCompanyID = uuid.MustParse("01934f3e-0000-7000-8000-000000000001")

func signWith(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func validClaims() Claims {
	return Claims{
		Email:     "quizmaster@example.com",
		CompanyID: testCompanyID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
}

func serve(authorization string) (int, uuid.UUID) {
	var seen uuid.UUID
	handler := JWTAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = GetCompanyID(r)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/questions", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code, seen
}

func TestSignedTokenIsAccepted(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)

	token, err := SignToken("quizmaster@example.com", testCompanyID)
	if err != nil {
		t.Fatal(err)
	}

	code, companyID := serve("Bearer " + token)
	if code != http.StatusOK {
		t.Fatalf("got status %d, want 200", code)
	}
	if companyID != testCompanyID {
		t.Fatalf("got company %s, want %s", companyID, testCompanyID)
	}
}

func TestRejectedTokens(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)

	expired := validClaims()
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))

	noExpiry := validClaims()
	noExpiry.ExpiresAt = nil

	noCompany := validClaims()
	noCompany.CompanyID = uuid.Nil

	cases := map[string]string{
		"missing header":     "",
		"not a bearer token": "Basic dXNlcjpwYXNz",
		"empty bearer token": "Bearer ",
		"garbage":            "Bearer not.a.jwt",
		"wrong secret":       "Bearer " + signWith(t, jwt.SigningMethodHS256, []byte("other-secret"), validClaims()),
		"unsigned alg none":  "Bearer " + signWith(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()),
		"different HMAC alg": "Bearer " + signWith(t, jwt.SigningMethodHS512, []byte(testSecret), validClaims()),
		"expired":            "Bearer " + signWith(t, jwt.SigningMethodHS256, []byte(testSecret), expired),
		"no expiry":          "Bearer " + signWith(t, jwt.SigningMethodHS256, []byte(testSecret), noExpiry),
		"no company":         "Bearer " + signWith(t, jwt.SigningMethodHS256, []byte(testSecret), noCompany),
	}

	for name, authorization := range cases {
		t.Run(name, func(t *testing.T) {
			if code, _ := serve(authorization); code != http.StatusUnauthorized {
				t.Fatalf("got status %d, want 401", code)
			}
		})
	}
}

func TestMissingSecretRejectsEverything(t *testing.T) {
	t.Setenv("JWT_SECRET", "")

	if _, err := SignToken("quizmaster@example.com", testCompanyID); err == nil {
		t.Fatal("SignToken succeeded without a secret")
	}

	token := signWith(t, jwt.SigningMethodHS256, []byte(""), validClaims())
	if code, _ := serve("Bearer " + token); code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want 401", code)
	}
}
