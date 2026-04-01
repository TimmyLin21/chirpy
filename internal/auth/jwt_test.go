package auth

import (
	"testing"
	"time"
	"net/http"

	"github.com/google/uuid"
)

func TestValidateJWT(t *testing.T) {
	userID := uuid.New()
	validToken, _ := MakeJWT(userID, "secret", time.Hour)

	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{
			name:        "Valid token",
			tokenString: validToken,
			tokenSecret: "secret",
			wantUserID:  userID,
			wantErr:     false,
		},
		{
			name:        "Invalid token",
			tokenString: "invalid.token.string",
			tokenSecret: "secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name:        "Wrong secret",
			tokenString: validToken,
			tokenSecret: "wrong_secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotUserID, err := ValidateJWT(tt.tokenString, tt.tokenSecret)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotUserID != tt.wantUserID {
				t.Errorf("ValidateJWT() gotUserID = %v, want %v", gotUserID, tt.wantUserID)
			}
		})
	}
}
func TestGetBearerToken(t *testing.T) {

	tests := []struct {
		name        string
		authString 	string
		wantToken  	string
		wantErr     bool
	}{
		{
			name:        "Get token",
			authString:  "Bearer TOKEN_STRING",
			wantToken:   "TOKEN_STRING",
			wantErr:     false,
		},
		{
			name:        "Wrong Prefix",
			authString:  "Base TOKEN_STRING",
			wantToken:   "",
			wantErr:     true,
		},
		{
			name:        "Extra heading",
			authString:  "Bearer  TOKEN_STRING ",
			wantToken:   "TOKEN_STRING",
			wantErr:     false,
		},
		{
			name:        "Extra string",
			authString:  "Bearer TOKEN_STRING EXTRA",
			wantToken:   "",
			wantErr:     true,
		},
		{
			name:        "Miss token",
			authString:  "Bearer",
			wantToken:   "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := make(http.Header)
			header.Add("Authorization", tt.authString)
			gotToken, err := GetBearerToken(header)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotToken != tt.wantToken {
				t.Errorf("GetBearerToken() gotToken = %v, want %v", gotToken, tt.wantToken)
			}
		})
	}
}