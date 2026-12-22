package routes

import (
	"strings"
	"testing"
)

func TestSignupRequestNormalized(t *testing.T) {
	valid := SignupRequest{Name: "Alex", Email: "alex@example.com", Password: "correct horse"}

	for _, tc := range []struct {
		name    string
		mutate  func(*SignupRequest)
		wantErr string
	}{
		{"valid", func(*SignupRequest) {}, ""},
		{"blank name", func(r *SignupRequest) { r.Name = "   " }, "name"},
		{"missing email", func(r *SignupRequest) { r.Email = "" }, "email"},
		{"malformed email", func(r *SignupRequest) { r.Email = "alex@" }, "email"},
		{"display-name email", func(r *SignupRequest) { r.Email = "Alex <alex@example.com>" }, "email"},
		{"short password", func(r *SignupRequest) { r.Password = "1234567" }, "at least 8"},
		{"eight-byte password", func(r *SignupRequest) { r.Password = "12345678" }, ""},
		{"72-byte password", func(r *SignupRequest) { r.Password = strings.Repeat("a", 72) }, ""},
		{"73-byte password", func(r *SignupRequest) { r.Password = strings.Repeat("a", 73) }, "at most 72"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := valid
			tc.mutate(&req)
			_, err := req.normalized()
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("err = %v, want one mentioning %q", err, tc.wantErr)
			}
		})
	}

	t.Run("trims and lowercases", func(t *testing.T) {
		got, err := SignupRequest{Name: "  Alex ", Email: " Alex@Example.COM ", Password: "correct horse"}.normalized()
		if err != nil {
			t.Fatal(err)
		}
		if got.Name != "Alex" || got.Email != "alex@example.com" {
			t.Fatalf("got name %q email %q", got.Name, got.Email)
		}
	})
}
