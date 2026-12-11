package services

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type AuthenticationService struct{}

func NewAuthenticationService() *AuthenticationService {
	return &AuthenticationService{}
}

type GoogleIDToken struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Sub           string `json:"sub"`
}

func (a *AuthenticationService) DecodeJWT(token string) (*GoogleIDToken, error) {

	var googleToken GoogleIDToken

	tokenParts := strings.Split(token, ".")
	if len(tokenParts) != 3 {
		return &googleToken, errors.New("invalid token format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(tokenParts[1])
	if err != nil {
		return nil, fmt.Errorf("error decoding payload: %v", err)
	}

	err = json.Unmarshal(payload, &googleToken)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}

	return &googleToken, nil
}
