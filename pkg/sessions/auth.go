// Package sessions provides authentication and authorization functionality for sandbox sessions.
// It includes JWT-based authentication, session management, and middleware for protecting endpoints.
package sessions

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/mcp"
)

// AuthProvider defines the interface for authentication and authorization providers.
// Implementations of this interface handle user authentication, token generation and validation,
// and authorization checks for resources and actions.
type AuthProvider interface {
	// Authenticate validates user credentials and returns whether authentication was successful
	Authenticate(ctx context.Context, credentials map[string]string) (bool, error)
	// Authorize checks if a token is authorized to perform an action on a resource
	Authorize(ctx context.Context, token string, resource string, action string) (bool, error)
	// GenerateToken creates a new authentication token for a session with a specified time-to-live
	GenerateToken(ctx context.Context, sessionID string, ttl time.Duration) (string, error)
	// ValidateToken checks if a token is valid and returns the associated session ID
	ValidateToken(ctx context.Context, token string) (bool, string, error)
	// RevokeToken invalidates a token so it can no longer be used
	RevokeToken(ctx context.Context, token string) error
}

// JWTAuthProvider implements JWT (JSON Web Token) based authentication and authorization.
// It provides methods for generating, validating, and revoking JWT tokens for session authentication.
type JWTAuthProvider struct {
	config      *config.SandboxConfig    // Configuration for sandbox behavior
	logger      *logging.Logger          // Logger for authentication operations
	secretKey   string                  // Secret key for signing JWT tokens
	issuer      string                  // Issuer identifier for JWT tokens
	algorithm   string                  // Algorithm used for JWT token signatures
	tokens      map[string]*TokenInfo   // Map of token to token information
	mutex       sync.RWMutex            // Mutex for thread-safe access to tokens map
}

// TokenInfo represents information about a JWT token.
// This includes metadata about the token such as when it was created,
// when it expires, and whether it has been revoked.
type TokenInfo struct {
	Token      string            // The JWT token string
	SessionID  string            // ID of the session associated with the token
	ExpiresAt  time.Time         // Timestamp when the token expires
	CreatedAt  time.Time         // Timestamp when the token was created
	Revoked    bool              // Flag indicating whether the token has been revoked
	Metadata   map[string]string // Additional metadata associated with the token
}

// NewJWTAuthProvider creates a new JWT authentication provider with the provided configuration.
// It initializes the token store and sets up the JWT signing algorithm.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for authentication operations
//   - secretKey: Secret key for signing JWT tokens
//   - issuer: Issuer identifier for JWT tokens
//
// Returns:
//   - *JWTAuthProvider: A new JWT authentication provider instance
func NewJWTAuthProvider(cfg *config.SandboxConfig, logger *logging.Logger, secretKey, issuer string) *JWTAuthProvider {
	// Create a new JWT authentication provider instance
	ap := &JWTAuthProvider{
		config:    cfg,
		logger:    logger,
		secretKey: secretKey,
		issuer:    issuer,
		algorithm: "HS256", // HMAC-SHA256 algorithm for JWT signatures
		tokens:    make(map[string]*TokenInfo),
	}

	// TODO: Validate the secret key to ensure it's sufficiently secure
	// This should include checking the key length and entropy

	logger.Info("JWT authentication provider initialized successfully")
	return ap
}

// Authenticate validates user credentials against the configured authentication settings.
// This is a simple username/password authentication mechanism.
//
// Parameters:
//   - ctx: Context for the operation
//   - credentials: A map containing the user credentials (username and password)
//
// Returns:
//   - bool: True if authentication was successful, false otherwise
//   - error: Error if the authentication process fails
func (ap *JWTAuthProvider) Authenticate(ctx context.Context, credentials map[string]string) (bool, error) {
	ap.logger.Debugf("Authenticating user")

	// Extract username and password from the credentials map
	username, usernameExists := credentials["username"]
	password, passwordExists := credentials["password"]

	// Validate that both username and password are provided
	if !usernameExists || !passwordExists {
		return false, fmt.Errorf("missing username or password")
	}

	// TODO: Implement rate limiting to prevent brute force attacks
	// This should track failed attempts and temporarily lock accounts

	// Get the configured username and password from the configuration
	configuredUsername := ap.config.Auth.Username
	configuredPassword := ap.config.Auth.Password

	// Check if the provided credentials match the configured credentials
	// In a production environment, this should be replaced with a secure password hashing mechanism
	if username == configuredUsername && password == configuredPassword {
		ap.logger.Debugf("Authentication successful for user: %s", username)
		return true, nil
	}

	// Log a warning for failed authentication attempts
	ap.logger.Warnf("Authentication failed for user: %s", username)
	return false, nil
}

// Authorize checks if a token is authorized to perform an action on a resource.
// This validates the token and checks if the associated session is active and not expired.
//
// Parameters:
//   - ctx: Context for the operation
//   - token: The JWT token to authorize
//   - resource: The resource being accessed
//   - action: The action being performed on the resource
//
// Returns:
//   - bool: True if authorization was successful, false otherwise
//   - error: Error if the authorization process fails
func (ap *JWTAuthProvider) Authorize(ctx context.Context, token string, resource string, action string) (bool, error) {
	ap.logger.Debugf("Authorizing token for resource: %s, action: %s", resource, action)

	// Validate the token to ensure it's authentic and not expired
	valid, sessionID, err := ap.ValidateToken(ctx, token)
	if err != nil {
		return false, fmt.Errorf("failed to validate token: %w", err)
	}

	if !valid {
		return false, fmt.Errorf("invalid token")
	}

	// Get the session associated with the token
	session, err := GetDefaultSessionManager().GetSession(sessionID)
	if err != nil {
		return false, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is in an active state
	if session.State != SessionStateActive {
		return false, fmt.Errorf("session is not active")
	}

	// Check if the session has expired
	if time.Now().After(session.ExpiresAt) {
		return false, fmt.Errorf("session is expired")
	}

	// TODO: Implement more granular authorization based on resource and action
	// This should include role-based access control and permission checks
	// For now, just check if the session is active and not expired

	ap.logger.Debugf("Authorization successful for session: %s", sessionID)
	return true, nil
}

// GenerateToken creates a new JWT token for a session with the specified time-to-live.
// The token includes the session ID, issuer, creation time, expiration time, and token type.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to generate a token for
//   - ttl: Time-to-live for the token
//
// Returns:
//   - string: The generated JWT token
//   - error: Error if the token generation fails
func (ap *JWTAuthProvider) GenerateToken(ctx context.Context, sessionID string, ttl time.Duration) (string, error) {
	ap.logger.Debugf("Generating token for session: %s", sessionID)

	// Create the JWT payload with standard claims
	payload := map[string]interface{}{
		"sub":   sessionID,                   // Subject (session ID)
		"iss":   ap.issuer,                  // Issuer
		"iat":   time.Now().Unix(),          // Issued at (timestamp)
		"exp":   time.Now().Add(ttl).Unix(), // Expiration time (timestamp)
		"type":  "access",                   // Token type
	}

	// Marshal the payload to JSON
	payloadStr, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Create a signature for the payload using the secret key
	signature := ap.createSignature(payloadStr)

	// Construct the JWT token from the header, payload, and signature
	// Note: In a production implementation, the header should include the algorithm type
	token := fmt.Sprintf("%s.%s.%s",
		base64.URLEncoding.EncodeToString([]byte("header")),
		base64.URLEncoding.EncodeToString(payloadStr),
		signature,
	)

	// Create token information for tracking
	tokenInfo := &TokenInfo{
		Token:     token,
		SessionID: sessionID,
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
		Revoked:   false,
		Metadata:  make(map[string]string),
	}

	// Store the token information for later validation and revocation
	ap.mutex.Lock()
	ap.tokens[token] = tokenInfo
	ap.mutex.Unlock()

	ap.logger.Debugf("Generated token for session: %s", sessionID)
	return token, nil
}

// ValidateToken checks if a JWT token is valid and returns the associated session ID.
// This verifies the token signature, checks expiration, and ensures the token hasn't been revoked.
//
// Parameters:
//   - ctx: Context for the operation
//   - token: The JWT token to validate
//
// Returns:
//   - bool: True if the token is valid, false otherwise
//   - string: The session ID associated with the token (if valid)
//   - error: Error if the token validation fails
func (ap *JWTAuthProvider) ValidateToken(ctx context.Context, token string) (bool, string, error) {
	ap.logger.Debugf("Validating token")

	// Check if the token has been revoked
	ap.mutex.RLock()
	tokenInfo, exists := ap.tokens[token]
	if exists && tokenInfo.Revoked {
		ap.mutex.RUnlock()
		return false, "", fmt.Errorf("token has been revoked")
	}
	ap.mutex.RUnlock()

	// Parse the token into its three parts: header, payload, and signature
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false, "", fmt.Errorf("invalid token format")
	}

	// Decode the payload from base64
	payload, err := base64.URLEncoding.DecodeString(parts[1])
	if err != nil {
		return false, "", fmt.Errorf("failed to decode payload: %w", err)
	}

	// Parse the JSON payload into a map
	var payloadData map[string]interface{}
	if err := json.Unmarshal(payload, &payloadData); err != nil {
		return false, "", fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// Check if the token has expired
	exp, ok := payloadData["exp"].(float64)
	if !ok {
		return false, "", fmt.Errorf("missing expiration in token")
	}

	if time.Now().Unix() > int64(exp) {
		return false, "", fmt.Errorf("token has expired")
	}

	// Verify the token signature using the secret key
	signature := ap.createSignature(payload)
	if signature != parts[2] {
		return false, "", fmt.Errorf("invalid signature")
	}

	// Get the session ID from the token payload
	sessionID, ok := payloadData["sub"].(string)
	if !ok {
		return false, "", fmt.Errorf("missing session ID in token")
	}

	ap.logger.Debugf("Token validation successful for session: %s", sessionID)
	return true, sessionID, nil
}

// RevokeToken invalidates a token so it can no longer be used for authentication.
// This marks the token as revoked in the token store.
//
// Parameters:
//   - ctx: Context for the operation
//   - token: The JWT token to revoke
//
// Returns:
//   - error: Error if the token revocation fails
func (ap *JWTAuthProvider) RevokeToken(ctx context.Context, token string) error {
	ap.logger.Debugf("Revoking token")

	// Get the token information from the token store
	// We use a lock to ensure thread-safe access to the tokens map
	ap.mutex.Lock()
	defer ap.mutex.Unlock()

	tokenInfo, exists := ap.tokens[token]
	if !exists {
		return fmt.Errorf("token not found")
	}

	// Mark the token as revoked
	tokenInfo.Revoked = true

	ap.logger.Debugf("Token revoked")
	return nil
}

// createSignature creates a HMAC-SHA256 signature for the JWT payload.
// This signature is used to verify the integrity and authenticity of the token.
//
// Parameters:
//   - payload: The JWT payload to sign
//
// Returns:
//   - string: The base64-encoded signature
func (ap *JWTAuthProvider) createSignature(payload []byte) string {
	// Create a new HMAC with SHA256 using the secret key
	h := hmac.New(sha256.New, []byte(ap.secretKey))
	// Write the payload to the HMAC
	h.Write(payload)
	// Get the signature sum
	signature := h.Sum(nil)
	// Encode the signature as base64
	return base64.URLEncoding.EncodeToString(signature)
}

// AuthMiddleware is an HTTP middleware for authentication and authorization.
// It validates JWT tokens in the Authorization header and adds the session ID to the request context.
type AuthMiddleware struct {
	authProvider AuthProvider   // Authentication provider for token validation
	logger      *logging.Logger // Logger for authentication operations
}

// NewAuthMiddleware creates a new authentication middleware with the provided dependencies.
//
// Parameters:
//   - authProvider: Authentication provider for token validation
//   - logger: Logger for authentication operations
//
// Returns:
//   - *AuthMiddleware: A new authentication middleware instance
func NewAuthMiddleware(authProvider AuthProvider, logger *logging.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		authProvider: authProvider,
		logger:       logger,
	}
}

// Middleware returns the HTTP middleware function for authentication.
// This middleware checks for a valid JWT token in the Authorization header.
//
// Returns:
//   - func(http.Handler) http.Handler: The middleware function
func (am *AuthMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get the Authorization header from the request
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				am.respondWithError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			// Parse the Authorization header to extract the token
			// Expected format: "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				am.respondWithError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			token := parts[1]

			// Validate the token using the authentication provider
			valid, sessionID, err := am.authProvider.ValidateToken(r.Context(), token)
			if err != nil || !valid {
				am.respondWithError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			// Add the session ID to the request context for use by downstream handlers
			ctx := context.WithValue(r.Context(), "sessionID", sessionID)

			// Call the next handler in the chain with the updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// respondWithError sends an HTTP error response with a JSON body.
// This is used by the middleware to respond to authentication failures.
//
// Parameters:
//   - w: The HTTP response writer
//   - code: The HTTP status code to send
//   - message: The error message to include in the response
func (am *AuthMiddleware) respondWithError(w http.ResponseWriter, code int, message string) {
	// Set the Content-Type header to indicate JSON response
	w.Header().Set("Content-Type", "application/json")
	// Set the HTTP status code
	w.WriteHeader(code)

	// Create a JSON response with the error message
	response := map[string]interface{}{
		"success": false,
		"error":   message,
	}

	// Encode and send the response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		am.logger.Errorf("Failed to encode error response: %v", err)
	}
}

// SessionAuthManager manages authentication for sandbox sessions.
// It provides methods for authenticating sessions, validating tokens, and revoking tokens.
type SessionAuthManager struct {
	authProvider AuthProvider           // Authentication provider for token operations
	logger       *logging.Logger        // Logger for authentication operations
	sessions     map[string]*SessionAuth // Map of session ID to session authentication information
	mutex        sync.RWMutex          // Mutex for thread-safe access to sessions map
}

// SessionAuth represents authentication information for a sandbox session.
// This includes the session token, authentication status, and timestamps for tracking usage.
type SessionAuth struct {
	SessionID    string            // ID of the session
	Token        string            // Authentication token for the session
	Authenticated bool              // Flag indicating whether the session is authenticated
	ExpiresAt    time.Time         // Timestamp when the authentication expires
	CreatedAt    time.Time         // Timestamp when the authentication was created
	LastUsedAt   time.Time         // Timestamp when the authentication was last used
	Metadata     map[string]string // Additional metadata associated with the authentication
}

// NewSessionAuthManager creates a new session authentication manager with the provided dependencies.
//
// Parameters:
//   - authProvider: Authentication provider for token operations
//   - logger: Logger for authentication operations
//
// Returns:
//   - *SessionAuthManager: A new session authentication manager instance
func NewSessionAuthManager(authProvider AuthProvider, logger *logging.Logger) *SessionAuthManager {
	// Create a new session authentication manager instance
	sam := &SessionAuthManager{
		authProvider: authProvider,
		logger:       logger,
		sessions:     make(map[string]*SessionAuth),
	}

	logger.Info("Session authentication manager initialized successfully")
	return sam
}

// AuthenticateSession authenticates a session with the provided credentials.
// This validates the credentials and generates a token for the session.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to authenticate
//   - credentials: A map containing the user credentials (username and password)
//
// Returns:
//   - string: The authentication token for the session
//   - error: Error if the authentication fails
func (sam *SessionAuthManager) AuthenticateSession(ctx context.Context, sessionID string, credentials map[string]string) (string, error) {
	sam.logger.Debugf("Authenticating session: %s", sessionID)

	// Authenticate the credentials using the authentication provider
	valid, err := sam.authProvider.Authenticate(ctx, credentials)
	if err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}

	if !valid {
		return "", fmt.Errorf("invalid credentials")
	}

	// Generate a token for the session with a 24-hour expiration
	// TODO: Make the token expiration time configurable
	token, err := sam.authProvider.GenerateToken(ctx, sessionID, 24*time.Hour)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	// Create session authentication information
	sessionAuth := &SessionAuth{
		SessionID:    sessionID,
		Token:        token,
		Authenticated: true,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		CreatedAt:    time.Now(),
		LastUsedAt:   time.Now(),
		Metadata:     make(map[string]string),
	}

	// Store the session authentication information
	sam.mutex.Lock()
	sam.sessions[sessionID] = sessionAuth
	sam.mutex.Unlock()

	sam.logger.Infof("Authenticated session: %s", sessionID)
	return token, nil
}

// ValidateSessionToken validates a session token and updates the last used time.
// This checks if the token is valid and tracks when it was last used.
//
// Parameters:
//   - ctx: Context for the operation
//   - token: The session token to validate
//
// Returns:
//   - bool: True if the token is valid, false otherwise
//   - string: The session ID associated with the token (if valid)
//   - error: Error if the token validation fails
func (sam *SessionAuthManager) ValidateSessionToken(ctx context.Context, token string) (bool, string, error) {
	sam.logger.Debugf("Validating session token")

	// Validate the token using the authentication provider
	valid, sessionID, err := sam.authProvider.ValidateToken(ctx, token)
	if err != nil {
		return false, "", fmt.Errorf("token validation failed: %w", err)
	}

	if !valid {
		return false, "", fmt.Errorf("invalid token")
	}

	// Update the last used time for the session authentication
	sam.mutex.Lock()
	if sessionAuth, exists := sam.sessions[sessionID]; exists {
		sessionAuth.LastUsedAt = time.Now()
	}
	sam.mutex.Unlock()

	sam.logger.Debugf("Session token validation successful for session: %s", sessionID)
	return true, sessionID, nil
}

// RevokeSessionToken revokes a session token and removes the session authentication.
// This invalidates the token and cleans up the session authentication data.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to revoke the token for
//
// Returns:
//   - error: Error if the token revocation fails
func (sam *SessionAuthManager) RevokeSessionToken(ctx context.Context, sessionID string) error {
	sam.logger.Debugf("Revoking token for session: %s", sessionID)

	// Get the session authentication information
	sam.mutex.RLock()
	sessionAuth, exists := sam.sessions[sessionID]
	sam.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session auth not found: %s", sessionID)
	}

	// Revoke the token using the authentication provider
	if err := sam.authProvider.RevokeToken(ctx, sessionAuth.Token); err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	// Remove the session authentication information
	sam.mutex.Lock()
	delete(sam.sessions, sessionID)
	sam.mutex.Unlock()

	sam.logger.Infof("Revoked token for session: %s", sessionID)
	return nil
}

// IsSessionAuthenticated checks if a session is currently authenticated.
// This verifies that the session exists, is marked as authenticated, and has not expired.
//
// Parameters:
//   - sessionID: ID of the session to check
//
// Returns:
//   - bool: True if the session is authenticated, false otherwise
func (sam *SessionAuthManager) IsSessionAuthenticated(sessionID string) bool {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sam.mutex.RLock()
	defer sam.mutex.RUnlock()

	// Check if the session authentication information exists
	sessionAuth, exists := sam.sessions[sessionID]
	if !exists {
		return false
	}

	// Check if the session is authenticated and has not expired
	return sessionAuth.Authenticated && time.Now().Before(sessionAuth.ExpiresAt)
}

// GetSessionAuth retrieves the authentication information for a session.
// This returns the session authentication data if it exists.
//
// Parameters:
//   - sessionID: ID of the session to get authentication information for
//
// Returns:
//   - *SessionAuth: The session authentication information if found
//   - error: Error if the session authentication information is not found
func (sam *SessionAuthManager) GetSessionAuth(sessionID string) (*SessionAuth, error) {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sam.mutex.RLock()
	defer sam.mutex.RUnlock()

	// Retrieve the session authentication information
	sessionAuth, exists := sam.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session auth not found: %s", sessionID)
	}

	return sessionAuth, nil
}

// UpdateSessionAuthMetadata updates the metadata for a session authentication.
// This is used to store additional information about the session authentication.
//
// Parameters:
//   - sessionID: ID of the session to update metadata for
//   - metadata: A map of key-value pairs to update in the metadata
//
// Returns:
//   - error: Error if the metadata update fails
func (sam *SessionAuthManager) UpdateSessionAuthMetadata(sessionID string, metadata map[string]string) error {
	sam.logger.Debugf("Updating metadata for session: %s", sessionID)

	// Get the session authentication information
	sam.mutex.Lock()
	defer sam.mutex.Unlock()

	sessionAuth, exists := sam.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session auth not found: %s", sessionID)
	}

	// TODO: Validate the metadata to ensure it doesn't contain sensitive information
	// This should include filtering out keys that could expose system details

	// Update the metadata with the provided key-value pairs
	for k, v := range metadata {
		sessionAuth.Metadata[k] = v
	}

	sam.logger.Debugf("Updated metadata for session: %s", sessionID)
	return nil
}

// CleanupExpiredAuths removes expired session authentications from the session store.
// This should be called periodically to clean up resources and prevent memory leaks.
func (sam *SessionAuthManager) CleanupExpiredAuths() {
	sam.logger.Debugf("Cleaning up expired session authentications")

	// Get the current time for comparison
	now := time.Now()
	cleaned := 0

	// Iterate through all session authentications and remove expired ones
	sam.mutex.Lock()
	for sessionID, sessionAuth := range sam.sessions {
		if now.After(sessionAuth.ExpiresAt) {
			delete(sam.sessions, sessionID)
			cleaned++
		}
	}
	sam.mutex.Unlock()

	// Log the number of cleaned session authentications if any were found
	if cleaned > 0 {
		sam.logger.Infof("Cleaned up %d expired session authentications", cleaned)
	}
}

// GetAuthenticatedSessionCount returns the number of currently authenticated sessions.
// This counts sessions that are marked as authenticated and have not expired.
//
// Returns:
//   - int: The number of authenticated sessions
func (sam *SessionAuthManager) GetAuthenticatedSessionCount() int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sam.mutex.RLock()
	defer sam.mutex.RUnlock()

	// Count the number of authenticated sessions that have not expired
	count := 0
	now := time.Now()
	for _, sessionAuth := range sam.sessions {
		if sessionAuth.Authenticated && now.Before(sessionAuth.ExpiresAt) {
			count++
		}
	}

	return count
}

// StartCleanupRoutine starts a background goroutine that periodically cleans up expired session authentications.
// This runs automatically to prevent resource leaks from expired authentications.
//
// Parameters:
//   - interval: The interval at which to run the cleanup routine
func (sam *SessionAuthManager) StartCleanupRoutine(interval time.Duration) {
	// Create a ticker that triggers cleanup at the specified interval
	ticker := time.NewTicker(interval)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range ticker.C {
			sam.CleanupExpiredAuths()
		}
	}()
}

// defaultSessionManager is a global instance of the session manager.
// This allows for easy access to the session manager from other packages.
var defaultSessionManager *SessionManager

// GetDefaultSessionManager returns the default session manager instance.
// This provides a convenient way to access the session manager without passing it around.
//
// Returns:
//   - *SessionManager: The default session manager instance
func GetDefaultSessionManager() *SessionManager {
	return defaultSessionManager
}

// SetDefaultSessionManager sets the default session manager instance.
// This should be called during application initialization to set up the session manager.
//
// Parameters:
//   - sessionManager: The session manager instance to set as the default
func SetDefaultSessionManager(sessionManager *SessionManager) {
	defaultSessionManager = sessionManager
}