package sessions

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

// SessionAuth represents a session authentication service
type SessionAuth struct {
	tokens map[string]*TokenInfo
	mutex  *sync.RWMutex
}

// TokenInfo represents information about a token
type TokenInfo struct {
	SessionID string
	UserID    string
	ExpiresAt time.Time
}

// NewSessionAuth creates a new session authentication service
func NewSessionAuth() *SessionAuth {
	return &SessionAuth{
		tokens: make(map[string]*TokenInfo),
		mutex:  &sync.RWMutex{},
	}
}

func TestNewSessionAuth(t *testing.T) {
	// Test case 1: Create new session auth
	t.Run("NewSessionAuth", func(t *testing.T) {
		auth := NewSessionAuth()

		// Verify auth is created
		require.NotNil(t, auth)
		assert.NotNil(t, auth.tokens)
		assert.NotNil(t, auth.mutex)
	})
}

func TestSessionAuth_GenerateToken(t *testing.T) {
	// Test case 1: Generate token successfully
	t.Run("GenerateTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		token, err := auth.GenerateToken(sessionID, userID, expiry)

		// Verify token is generated
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Verify token is stored
		assert.Contains(t, auth.tokens, token)
		assert.Equal(t, sessionID, auth.tokens[token].SessionID)
		assert.Equal(t, userID, auth.tokens[token].UserID)
		assert.WithinDuration(t, time.Now().Add(expiry), auth.tokens[token].ExpiresAt, 1*time.Second)
	})

	// Test case 2: Generate token with empty session ID
	t.Run("GenerateTokenWithEmptySessionID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := ""
		userID := "test-user"
		expiry := 1 * time.Hour

		token, err := auth.GenerateToken(sessionID, userID, expiry)

		// Verify token generation fails
		require.Error(t, err)
		assert.Equal(t, "session ID cannot be empty", err.Error())
		assert.Empty(t, token)
		assert.Empty(t, auth.tokens)
	})

	// Test case 3: Generate token with empty user ID
	t.Run("GenerateTokenWithEmptyUserID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := ""
		expiry := 1 * time.Hour

		token, err := auth.GenerateToken(sessionID, userID, expiry)

		// Verify token generation fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.Empty(t, token)
		assert.Empty(t, auth.tokens)
	})

	// Test case 4: Generate token with zero expiry
	t.Run("GenerateTokenWithZeroExpiry", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 0 * time.Hour

		token, err := auth.GenerateToken(sessionID, userID, expiry)

		// Verify token generation fails
		require.Error(t, err)
		assert.Equal(t, "expiry duration must be positive", err.Error())
		assert.Empty(t, token)
		assert.Empty(t, auth.tokens)
	})
}

func TestSessionAuth_ValidateToken(t *testing.T) {
	// Test case 1: Validate token successfully
	t.Run("ValidateTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate token first
		token, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Validate token
		validSessionID, validUserID, err := auth.ValidateToken(token)

		// Verify token is valid
		require.NoError(t, err)
		assert.Equal(t, sessionID, validSessionID)
		assert.Equal(t, userID, validUserID)
	})

	// Test case 2: Validate non-existent token
	t.Run("ValidateNonExistentToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := "non-existent-token"

		validSessionID, validUserID, err := auth.ValidateToken(token)

		// Verify token validation fails
		require.Error(t, err)
		assert.Equal(t, "token not found: non-existent-token", err.Error())
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})

	// Test case 3: Validate empty token
	t.Run("ValidateEmptyToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := ""

		validSessionID, validUserID, err := auth.ValidateToken(token)

		// Verify token validation fails
		require.Error(t, err)
		assert.Equal(t, "token cannot be empty", err.Error())
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})

	// Test case 4: Validate expired token
	t.Run("ValidateExpiredToken", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := -1 * time.Hour // Expired

		// Generate token first
		token, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Validate token
		validSessionID, validUserID, err := auth.ValidateToken(token)

		// Verify token validation fails
		require.Error(t, err)
		assert.Equal(t, "token expired: "+token, err.Error())
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})
}

func TestSessionAuth_InvalidateToken(t *testing.T) {
	// Test case 1: Invalidate token successfully
	t.Run("InvalidateTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate token first
		token, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Invalidate token
		err = auth.InvalidateToken(token)

		// Verify token is invalidated
		require.NoError(t, err)
		assert.NotContains(t, auth.tokens, token)
	})

	// Test case 2: Invalidate non-existent token
	t.Run("InvalidateNonExistentToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := "non-existent-token"

		err := auth.InvalidateToken(token)

		// Verify token invalidation fails
		require.Error(t, err)
		assert.Equal(t, "token not found: non-existent-token", err.Error())
	})

	// Test case 3: Invalidate empty token
	t.Run("InvalidateEmptyToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := ""

		err := auth.InvalidateToken(token)

		// Verify token invalidation fails
		require.Error(t, err)
		assert.Equal(t, "token cannot be empty", err.Error())
	})
}

func TestSessionAuth_InvalidateAllTokensForSession(t *testing.T) {
	// Test case 1: Invalidate all tokens for session successfully
	t.Run("InvalidateAllTokensForSessionSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate multiple tokens for the same session
		token1, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token1)

		token2, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token2)

		token3, err := auth.GenerateToken("another-session", userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token3)

		// Invalidate all tokens for session
		count, err := auth.InvalidateAllTokensForSession(sessionID)

		// Verify tokens are invalidated
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.NotContains(t, auth.tokens, token1)
		assert.NotContains(t, auth.tokens, token2)
		assert.Contains(t, auth.tokens, token3) // Token for another session should still exist
	})

	// Test case 2: Invalidate all tokens for non-existent session
	t.Run("InvalidateAllTokensForNonExistentSession", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "non-existent-session-id"

		count, err := auth.InvalidateAllTokensForSession(sessionID)

		// Verify token invalidation fails
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	// Test case 3: Invalidate all tokens for session with empty session ID
	t.Run("InvalidateAllTokensForSessionWithEmptySessionID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := ""

		count, err := auth.InvalidateAllTokensForSession(sessionID)

		// Verify token invalidation fails
		require.Error(t, err)
		assert.Equal(t, "session ID cannot be empty", err.Error())
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_InvalidateAllTokensForUser(t *testing.T) {
	// Test case 1: Invalidate all tokens for user successfully
	t.Run("InvalidateAllTokensForUserSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		sessionID3 := "test-session-id-3"
		userID1 := "test-user-1"
		userID2 := "test-user-2"
		expiry := 1 * time.Hour

		// Generate multiple tokens for different users
		token1, err := auth.GenerateToken(sessionID1, userID1, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token1)

		token2, err := auth.GenerateToken(sessionID2, userID1, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token2)

		token3, err := auth.GenerateToken(sessionID3, userID2, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token3)

		// Invalidate all tokens for user
		count, err := auth.InvalidateAllTokensForUser(userID1)

		// Verify tokens are invalidated
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.NotContains(t, auth.tokens, token1)
		assert.NotContains(t, auth.tokens, token2)
		assert.Contains(t, auth.tokens, token3) // Token for another user should still exist
	})

	// Test case 2: Invalidate all tokens for non-existent user
	t.Run("InvalidateAllTokensForNonExistentUser", func(t *testing.T) {
		auth := NewSessionAuth()

		userID := "non-existent-user"

		count, err := auth.InvalidateAllTokensForUser(userID)

		// Verify token invalidation fails
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	// Test case 3: Invalidate all tokens for user with empty user ID
	t.Run("InvalidateAllTokensForUserWithEmptyUserID", func(t *testing.T) {
		auth := NewSessionAuth()

		userID := ""

		count, err := auth.InvalidateAllTokensForUser(userID)

		// Verify token invalidation fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_HasToken(t *testing.T) {
	// Test case 1: Has token successfully
	t.Run("HasTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate token first
		token, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Check if token exists
		hasToken := auth.HasToken(token)

		// Verify token exists
		assert.True(t, hasToken)
	})

	// Test case 2: Has non-existent token
	t.Run("HasNonExistentToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := "non-existent-token"

		hasToken := auth.HasToken(token)

		// Verify token does not exist
		assert.False(t, hasToken)
	})

	// Test case 3: Has empty token
	t.Run("HasEmptyToken", func(t *testing.T) {
		auth := NewSessionAuth()

		token := ""

		hasToken := auth.HasToken(token)

		// Verify token does not exist
		assert.False(t, hasToken)
	})
}

func TestSessionAuth_GetTokenCount(t *testing.T) {
	// Test case 1: Get token count successfully
	t.Run("GetTokenCountSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		sessionID3 := "test-session-id-3"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate multiple tokens
		_, err := auth.GenerateToken(sessionID1, userID, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID2, userID, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID3, userID, expiry)
		require.NoError(t, err)

		// Get token count
		count := auth.GetTokenCount()

		// Verify count is correct
		assert.Equal(t, 3, count)
	})

	// Test case 2: Get token count with empty auth
	t.Run("GetTokenCountWithEmptyAuth", func(t *testing.T) {
		auth := NewSessionAuth()

		count := auth.GetTokenCount()

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_GetTokenCountForSession(t *testing.T) {
	// Test case 1: Get token count for session successfully
	t.Run("GetTokenCountForSessionSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate multiple tokens for the same session
		_, err := auth.GenerateToken(sessionID1, userID, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID1, userID, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID2, userID, expiry)
		require.NoError(t, err)

		// Get token count for session
		count := auth.GetTokenCountForSession(sessionID1)

		// Verify count is correct
		assert.Equal(t, 2, count)
	})

	// Test case 2: Get token count for non-existent session
	t.Run("GetTokenCountForNonExistentSession", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "non-existent-session-id"

		count := auth.GetTokenCountForSession(sessionID)

		// Verify count is 0
		assert.Equal(t, 0, count)
	})

	// Test case 3: Get token count for session with empty session ID
	t.Run("GetTokenCountForSessionWithEmptySessionID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := ""

		count := auth.GetTokenCountForSession(sessionID)

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_GetTokenCountForUser(t *testing.T) {
	// Test case 1: Get token count for user successfully
	t.Run("GetTokenCountForUserSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		sessionID3 := "test-session-id-3"
		userID1 := "test-user-1"
		userID2 := "test-user-2"
		expiry := 1 * time.Hour

		// Generate multiple tokens for different users
		_, err := auth.GenerateToken(sessionID1, userID1, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID2, userID1, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID3, userID2, expiry)
		require.NoError(t, err)

		// Get token count for user
		count := auth.GetTokenCountForUser(userID1)

		// Verify count is correct
		assert.Equal(t, 2, count)
	})

	// Test case 2: Get token count for non-existent user
	t.Run("GetTokenCountForNonExistentUser", func(t *testing.T) {
		auth := NewSessionAuth()

		userID := "non-existent-user"

		count := auth.GetTokenCountForUser(userID)

		// Verify count is 0
		assert.Equal(t, 0, count)
	})

	// Test case 3: Get token count for user with empty user ID
	t.Run("GetTokenCountForUserWithEmptyUserID", func(t *testing.T) {
		auth := NewSessionAuth()

		userID := ""

		count := auth.GetTokenCountForUser(userID)

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_CleanupExpiredTokens(t *testing.T) {
	// Test case 1: Cleanup expired tokens successfully
	t.Run("CleanupExpiredTokensSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		sessionID3 := "test-session-id-3"
		userID := "test-user"
		expiredExpiry := -1 * time.Hour // Expired
		validExpiry := 1 * time.Hour     // Valid

		// Generate tokens with different expiry times
		expiredToken1, err := auth.GenerateToken(sessionID1, userID, expiredExpiry)
		require.NoError(t, err)
		require.NotEmpty(t, expiredToken1)

		expiredToken2, err := auth.GenerateToken(sessionID2, userID, expiredExpiry)
		require.NoError(t, err)
		require.NotEmpty(t, expiredToken2)

		validToken, err := auth.GenerateToken(sessionID3, userID, validExpiry)
		require.NoError(t, err)
		require.NotEmpty(t, validToken)

		// Cleanup expired tokens
		count, err := auth.CleanupExpiredTokens()

		// Verify expired tokens are cleaned up
		require.NoError(t, err)
		assert.Equal(t, 2, count)
		assert.NotContains(t, auth.tokens, expiredToken1)
		assert.NotContains(t, auth.tokens, expiredToken2)
		assert.Contains(t, auth.tokens, validToken) // Valid token should still exist
	})

	// Test case 2: Cleanup expired tokens with no expired tokens
	t.Run("CleanupExpiredTokensWithNoExpiredTokens", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour // Valid

		// Generate token
		token, err := auth.GenerateToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, token)

		// Cleanup expired tokens
		count, err := auth.CleanupExpiredTokens()

		// Verify no tokens are cleaned up
		require.NoError(t, err)
		assert.Equal(t, 0, count)
		assert.Contains(t, auth.tokens, token) // Token should still exist
	})

	// Test case 3: Cleanup expired tokens with empty auth
	t.Run("CleanupExpiredTokensWithEmptyAuth", func(t *testing.T) {
		auth := NewSessionAuth()

		// Cleanup expired tokens
		count, err := auth.CleanupExpiredTokens()

		// Verify no tokens are cleaned up
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})
}

func TestSessionAuth_Clear(t *testing.T) {
	// Test case 1: Clear auth successfully
	t.Run("ClearAuthSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID1 := "test-session-id-1"
		sessionID2 := "test-session-id-2"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate tokens
		_, err := auth.GenerateToken(sessionID1, userID, expiry)
		require.NoError(t, err)

		_, err = auth.GenerateToken(sessionID2, userID, expiry)
		require.NoError(t, err)

		// Clear auth
		auth.Clear()

		// Verify auth is cleared
		assert.Empty(t, auth.tokens)
	})

	// Test case 2: Clear empty auth
	t.Run("ClearEmptyAuth", func(t *testing.T) {
		auth := NewSessionAuth()

		// Clear auth
		auth.Clear()

		// Verify auth is still empty
		assert.Empty(t, auth.tokens)
	})
}

func TestSessionAuth_GenerateTokenString(t *testing.T) {
	// Test case 1: Generate token string successfully
	t.Run("GenerateTokenStringSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		tokenString, err := auth.generateTokenString()

		// Verify token string is generated
		require.NoError(t, err)
		require.NotEmpty(t, tokenString)
		assert.Len(t, tokenString, 64) // Token string should be 64 characters
	})
}

func TestSessionAuth_HashPassword(t *testing.T) {
	// Test case 1: Hash password successfully
	t.Run("HashPasswordSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		password := "test-password"

		hash, err := auth.HashPassword(password)

		// Verify password is hashed
		require.NoError(t, err)
		require.NotEmpty(t, hash)
		assert.NotEqual(t, password, hash) // Hash should not be the same as password
	})

	// Test case 2: Hash empty password
	t.Run("HashEmptyPassword", func(t *testing.T) {
		auth := NewSessionAuth()

		password := ""

		hash, err := auth.HashPassword(password)

		// Verify password hashing fails
		require.Error(t, err)
		assert.Equal(t, "password cannot be empty", err.Error())
		assert.Empty(t, hash)
	})
}

func TestSessionAuth_CheckPassword(t *testing.T) {
	// Test case 1: Check password successfully
	t.Run("CheckPasswordSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		password := "test-password"

		// Hash password first
		hash, err := auth.HashPassword(password)
		require.NoError(t, err)
		require.NotEmpty(t, hash)

		// Check password
		err = auth.CheckPassword(hash, password)

		// Verify password is correct
		require.NoError(t, err)
	})

	// Test case 2: Check incorrect password
	t.Run("CheckIncorrectPassword", func(t *testing.T) {
		auth := NewSessionAuth()

		password := "test-password"
		incorrectPassword := "incorrect-password"

		// Hash password first
		hash, err := auth.HashPassword(password)
		require.NoError(t, err)
		require.NotEmpty(t, hash)

		// Check incorrect password
		err = auth.CheckPassword(hash, incorrectPassword)

		// Verify password is incorrect
		require.Error(t, err)
		assert.Equal(t, bcrypt.ErrMismatchedHashAndPassword, err)
	})

	// Test case 3: Check password with empty hash
	t.Run("CheckPasswordWithEmptyHash", func(t *testing.T) {
		auth := NewSessionAuth()

		hash := ""
		password := "test-password"

		err := auth.CheckPassword(hash, password)

		// Verify password check fails
		require.Error(t, err)
		assert.Equal(t, "hash cannot be empty", err.Error())
	})

	// Test case 4: Check password with empty password
	t.Run("CheckPasswordWithEmptyPassword", func(t *testing.T) {
		auth := NewSessionAuth()

		hash := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi" // bcrypt hash of "secret"
		password := ""

		err := auth.CheckPassword(hash, password)

		// Verify password check fails
		require.Error(t, err)
		assert.Equal(t, "password cannot be empty", err.Error())
	})
}

func TestSessionAuth_GenerateJWTToken(t *testing.T) {
	// Test case 1: Generate JWT token successfully
	t.Run("GenerateJWTTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)

		// Verify JWT token is generated
		require.NoError(t, err)
		require.NotEmpty(t, tokenString)
	})

	// Test case 2: Generate JWT token with empty session ID
	t.Run("GenerateJWTTokenWithEmptySessionID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := ""
		userID := "test-user"
		expiry := 1 * time.Hour

		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)

		// Verify JWT token generation fails
		require.Error(t, err)
		assert.Equal(t, "session ID cannot be empty", err.Error())
		assert.Empty(t, tokenString)
	})

	// Test case 3: Generate JWT token with empty user ID
	t.Run("GenerateJWTTokenWithEmptyUserID", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := ""
		expiry := 1 * time.Hour

		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)

		// Verify JWT token generation fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.Empty(t, tokenString)
	})

	// Test case 4: Generate JWT token with zero expiry
	t.Run("GenerateJWTTokenWithZeroExpiry", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 0 * time.Hour

		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)

		// Verify JWT token generation fails
		require.Error(t, err)
		assert.Equal(t, "expiry duration must be positive", err.Error())
		assert.Empty(t, tokenString)
	})
}

func TestSessionAuth_ValidateJWTToken(t *testing.T) {
	// Test case 1: Validate JWT token successfully
	t.Run("ValidateJWTTokenSuccessfully", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := 1 * time.Hour

		// Generate JWT token first
		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, tokenString)

		// Validate JWT token
		validSessionID, validUserID, err := auth.ValidateJWTToken(tokenString)

		// Verify JWT token is valid
		require.NoError(t, err)
		assert.Equal(t, sessionID, validSessionID)
		assert.Equal(t, userID, validUserID)
	})

	// Test case 2: Validate invalid JWT token
	t.Run("ValidateInvalidJWTToken", func(t *testing.T) {
		auth := NewSessionAuth()

		tokenString := "invalid-jwt-token"

		validSessionID, validUserID, err := auth.ValidateJWTToken(tokenString)

		// Verify JWT token validation fails
		require.Error(t, err)
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})

	// Test case 3: Validate empty JWT token
	t.Run("ValidateEmptyJWTToken", func(t *testing.T) {
		auth := NewSessionAuth()

		tokenString := ""

		validSessionID, validUserID, err := auth.ValidateJWTToken(tokenString)

		// Verify JWT token validation fails
		require.Error(t, err)
		assert.Equal(t, "token cannot be empty", err.Error())
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})

	// Test case 4: Validate expired JWT token
	t.Run("ValidateExpiredJWTToken", func(t *testing.T) {
		auth := NewSessionAuth()

		sessionID := "test-session-id"
		userID := "test-user"
		expiry := -1 * time.Hour // Expired

		// Generate JWT token first
		tokenString, err := auth.GenerateJWTToken(sessionID, userID, expiry)
		require.NoError(t, err)
		require.NotEmpty(t, tokenString)

		// Validate JWT token
		validSessionID, validUserID, err := auth.ValidateJWTToken(tokenString)

		// Verify JWT token validation fails
		require.Error(t, err)
		assert.Empty(t, validSessionID)
		assert.Empty(t, validUserID)
	})
}