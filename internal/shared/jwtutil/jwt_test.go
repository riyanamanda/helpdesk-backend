package jwtutil

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateToken_RoundTrip(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	token, jti, err := GenerateToken(userID, secret, time.Hour)
	require.NoError(t, err)

	claims, err := ParseToken(token, secret)
	require.NoError(t, err)

	assert.Equal(t, userID.String(), claims.Subject)
	assert.Equal(t, jti, claims.ID)
}

func TestParseToken_Errors(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		secret  string
		wantErr error
	}{
		{
			name:    "wrong secret",
			token:   mustGenerateToken(t, "secret-a", time.Hour),
			secret:  "secret-b",
			wantErr: jwt.ErrTokenSignatureInvalid,
		},
		{
			name:    "token expired",
			token:   mustGenerateToken(t, "s", -time.Minute),
			secret:  "s",
			wantErr: jwt.ErrTokenExpired,
		},
		{
			name:    "garbage",
			token:   "not-a-token",
			secret:  "s",
			wantErr: jwt.ErrTokenMalformed,
		},
		{
			name:    "alg none is rejected",
			token:   mustNoneToken(t),
			secret:  "s",
			wantErr: jwt.ErrTokenUnverifiable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := ParseToken(tt.token, tt.secret)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, claims)
		})
	}
}

func mustGenerateToken(t *testing.T, secret string, expiresIn time.Duration) string {
	t.Helper()

	token, _, err := GenerateToken(uuid.New(), secret, expiresIn)
	require.NoError(t, err)

	return token
}

func mustNoneToken(t *testing.T) string {
	t.Helper()

	claims := jwt.RegisteredClaims{
		Subject:   uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	return token
}
