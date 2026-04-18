package utils

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCustomError_Error(t *testing.T) {
	customErr := CustomError{
		Code:    400,
		Message: "Bad Request",
	}

	assert.Equal(t, "Bad Request", customErr.Error())
}

func TestNewCustomError(t *testing.T) {
	customErr := NewCustomError("Test error", 400)

	assert.Equal(t, 400, customErr.Code)
	assert.Equal(t, "Test error", customErr.Message)
	assert.Equal(t, "Test error", customErr.Error())
}

func TestGetStatusCode(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		expected int
	}{
		{
			name:     "ErrPhoneNumberAlreadyRegistered",
			message:  ErrPhoneNumberAlreadyRegistered,
			expected: 409,
		},
		{
			name:     "ErrPhoneNumberAndPINNotMatch",
			message:  ErrPhoneNumberAndPINNotMatch,
			expected: 401,
		},
		{
			name:     "ErrInvalidRequest",
			message:  ErrInvalidRequest,
			expected: 400,
		},
		{
			name:     "ErrInternalServer",
			message:  ErrInternalServer,
			expected: 500,
		},
		{
			name:     "ErrUnauthorized",
			message:  ErrUnauthorized,
			expected: 401,
		},
		{
			name:     "ErrNotFound",
			message:  ErrNotFound,
			expected: 404,
		},
		{
			name:     "ErrBalanceNotEnough",
			message:  ErrBalanceNotEnough,
			expected: 400,
		},
		{
			name:     "Unknown error message",
			message:  "Unknown error",
			expected: 500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetStatusCode(tt.message)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGenerateToken(t *testing.T) {
	// Set test JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "test-secret-key")

	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "Success Generate Token",
			userID:  "test-user-id",
			wantErr: false,
		},
		{
			name:    "Empty User ID",
			userID:  "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GenerateToken(tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				// Verify token can be parsed
				claims, err := VerifyToken(token)
				assert.NoError(t, err)
				assert.Equal(t, tt.userID, claims.UserID)
				assert.NotNil(t, claims.ExpiresAt)
				assert.NotNil(t, claims.IssuedAt)
			}
		})
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	// Set test JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "test-secret-key")

	tests := []struct {
		name    string
		userID  string
		wantErr bool
	}{
		{
			name:    "Success Generate Refresh Token",
			userID:  "test-user-id",
			wantErr: false,
		},
		{
			name:    "Empty User ID",
			userID:  "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GenerateRefreshToken(tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				// Verify token can be parsed
				claims, err := VerifyToken(token)
				assert.NoError(t, err)
				assert.Equal(t, tt.userID, claims.UserID)
				assert.NotNil(t, claims.ExpiresAt)
				assert.NotNil(t, claims.IssuedAt)

				// Refresh token should expire in 7 days
				expectedExpiry := time.Now().Add(7 * 24 * time.Hour)
				assert.True(t, claims.ExpiresAt.Time.After(expectedExpiry.Add(-time.Minute)))
				assert.True(t, claims.ExpiresAt.Time.Before(expectedExpiry.Add(time.Minute)))
			}
		})
	}
}

func TestVerifyToken(t *testing.T) {
	// Set test JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "test-secret-key")

	// Generate a valid token first
	validToken, err := GenerateToken("test-user-id")
	assert.NoError(t, err)

	tests := []struct {
		name        string
		tokenString string
		wantErr     bool
		expectedUID string
	}{
		{
			name:        "Success Verify Valid Token",
			tokenString: validToken,
			wantErr:     false,
			expectedUID: "test-user-id",
		},
		{
			name:        "Invalid Token",
			tokenString: "invalid-token",
			wantErr:     true,
			expectedUID: "",
		},
		{
			name:        "Empty Token",
			tokenString: "",
			wantErr:     true,
			expectedUID: "",
		},
		{
			name:        "Malformed Token",
			tokenString: "header.payload.signature.extra",
			wantErr:     true,
			expectedUID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := VerifyToken(tt.tokenString)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
				assert.Equal(t, tt.expectedUID, claims.UserID)
			}
		})
	}
}

func TestTokenExpiration(t *testing.T) {
	// Set test JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "test-secret-key")

	// Test access token expiration (24 hours)
	accessToken, err := GenerateToken("test-user-id")
	assert.NoError(t, err)

	claims, err := VerifyToken(accessToken)
	assert.NoError(t, err)

	// Access token should expire in 24 hours
	expectedExpiry := time.Now().Add(24 * time.Hour)
	assert.True(t, claims.ExpiresAt.Time.After(expectedExpiry.Add(-time.Minute)))
	assert.True(t, claims.ExpiresAt.Time.Before(expectedExpiry.Add(time.Minute)))

	// Test refresh token expiration (7 days)
	refreshToken, err := GenerateRefreshToken("test-user-id")
	assert.NoError(t, err)

	refreshClaims, err := VerifyToken(refreshToken)
	assert.NoError(t, err)

	// Refresh token should expire in 7 days
	expectedRefreshExpiry := time.Now().Add(7 * 24 * time.Hour)
	assert.True(t, refreshClaims.ExpiresAt.Time.After(expectedRefreshExpiry.Add(-time.Minute)))
	assert.True(t, refreshClaims.ExpiresAt.Time.Before(expectedRefreshExpiry.Add(time.Minute)))
}

func TestJWTWithWrongSecret(t *testing.T) {
	// Set test JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "test-secret-key")

	// Generate token with one secret
	token, err := GenerateToken("test-user-id")
	assert.NoError(t, err)

	// Try to verify with different secret
	os.Setenv("JWT_SECRET", "different-secret")
	_, err = VerifyToken(token)
	assert.Error(t, err) // Should fail with different secret
}

func TestJWTEmptySecret(t *testing.T) {
	// Set empty JWT secret
	originalSecret := os.Getenv("JWT_SECRET")
	defer os.Setenv("JWT_SECRET", originalSecret)
	os.Setenv("JWT_SECRET", "")

	// Should fail to generate token with empty secret
	_, err := GenerateToken("test-user-id")
	assert.Error(t, err)
}
