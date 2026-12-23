package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	secret := "super-secret-key"
	wrongSecret := "wrong-secret-key"
	userID := uuid.New()

	tests := []struct {
		name           string
		setupToken     func(t *testing.T) string
		validateSecret string
		wantUserID     uuid.UUID
		wantErr        bool
	}{
		{
			name: "valid token",
			setupToken: func(t *testing.T) string {
				t.Helper()
				token, err := MakeJWT(userID, secret, time.Hour)
				if err != nil {
					t.Fatalf("MakeJWT failed: %v", err)
				}
				return token
			},
			validateSecret: secret,
			wantUserID:     userID,
			wantErr:        false,
		},
		{
			name: "expired token",
			setupToken: func(t *testing.T) string {
				t.Helper()
				token, err := MakeJWT(userID, secret, -time.Second)
				if err != nil {
					t.Fatalf("MakeJWT failed: %v", err)
				}
				return token
			},
			validateSecret: secret,
			wantUserID:     uuid.Nil,
			wantErr:        true,
		},
		{
			name: "wrong secret",
			setupToken: func(t *testing.T) string {
				t.Helper()
				token, err := MakeJWT(userID, secret, time.Hour)
				if err != nil {
					t.Fatalf("MakeJWT failed: %v", err)
				}
				return token
			},
			validateSecret: wrongSecret,
			wantUserID:     uuid.Nil,
			wantErr:        true,
		},
		{
			name: "malformed token string",
			setupToken: func(t *testing.T) string {
				t.Helper()
				return "not.a.jwt"
			},
			validateSecret: secret,
			wantUserID:     uuid.Nil,
			wantErr:        true,
		},
		{
			name: "invalid uuid in subject",
			setupToken: func(t *testing.T) string {
				t.Helper()
				token := jwt.NewWithClaims(
					jwt.SigningMethodHS256,
					jwt.RegisteredClaims{
						Issuer:    "chirpy-access",
						IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
						ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
						Subject:   "not-a-uuid",
					},
				)
				signed, err := token.SignedString([]byte(secret))
				if err != nil {
					t.Fatalf("SignedString failed: %v", err)
				}
				return signed
			},
			validateSecret: secret,
			wantUserID:     uuid.Nil,
			wantErr:        true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokenString := tc.setupToken(t)

			gotID, err := ValidateJWT(tokenString, tc.validateSecret)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (userID=%v)", gotID)
				}
				if gotID != uuid.Nil {
					t.Fatalf("expected uuid.Nil on error, got %v", gotID)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotID != tc.wantUserID {
				t.Fatalf("got userID %v, want %v", gotID, tc.wantUserID)
			}
		})
	}
}

func TestMakeJWT_Claims(t *testing.T) {
	secret := "super-secret-key"
	userID := uuid.New()
	ttl := 5 * time.Minute

	before := time.Now().UTC().Add(-time.Second)
	tokenString, err := MakeJWT(userID, secret, ttl)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}
	after := time.Now().UTC().Add(ttl + time.Second)

	parsed, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			t.Fatalf("unexpected signing method: %v", token.Method)
		}
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("ParseWithClaims failed: %v", err)
	}

	claims, ok := parsed.Claims.(*jwt.RegisteredClaims)
	if !ok {
		t.Fatalf("unexpected claims type %T", parsed.Claims)
	}

	if claims.Issuer != "chirpy-access" {
		t.Errorf("got issuer %q, want %q", claims.Issuer, "chirpy-access")
	}
	if claims.Subject != userID.String() {
		t.Errorf("got subject %q, want %q", claims.Subject, userID.String())
	}
	if claims.ExpiresAt == nil {
		t.Fatal("expected ExpiresAt to be set")
	}
	exp := claims.ExpiresAt.Time
	if exp.Before(before) || exp.After(after) {
		t.Errorf("ExpiresAt %v outside expected range [%v, %v]", exp, before, after)
	}
}
