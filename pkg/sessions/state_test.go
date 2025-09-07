package sessions

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Session represents a sandbox session
type Session struct {
	ID           string
	UserID       string
	Language     string
	Token        string
	ContainerID  string
	Status       SessionStatus
	CreatedAt    time.Time
	LastActivity time.Time
}

// SessionStatus represents the status of a session
type SessionStatus string

const (
	SessionStatusActive   SessionStatus = "active"
	SessionStatusInactive SessionStatus = "inactive"
)

func TestNewSessionState(t *testing.T) {
	// Test case 1: Create new session state
	t.Run("NewSessionState", func(t *testing.T) {
		state := NewSessionState()

		// Verify state is created
		require.NotNil(t, state)
		assert.NotNil(t, state.sessions)
		assert.NotNil(t, state.mutex)
	})
}

func TestSessionState_AddSession(t *testing.T) {
	// Test case 1: Add session successfully
	t.Run("AddSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		err := state.AddSession(session)

		// Verify session is added
		require.NoError(t, err)
		assert.Contains(t, state.sessions, "test-session-id")
		assert.Equal(t, session, state.sessions["test-session-id"])

		// Verify session is indexed by user
		assert.Contains(t, state.userSessions["test-user"], "test-session-id")

		// Verify session is indexed by language
		assert.Contains(t, state.languageSessions["python"], "test-session-id")

		// Verify session is indexed by status
		assert.Contains(t, state.statusSessions[SessionStatusActive], "test-session-id")
	})

	// Test case 2: Add session with duplicate ID
	t.Run("AddSessionWithDuplicateID", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "test-session-id", // Same ID
			UserID:   "another-user",
			Language: "javascript",
			Token:    "another-token",
			Status:   SessionStatusActive,
		}

		// Add first session
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		// Try to add second session with same ID
		err2 := state.AddSession(session2)

		// Verify second addition fails
		require.Error(t, err2)
		assert.Equal(t, "session already exists: test-session-id", err2.Error())

		// Verify original session is preserved
		assert.Equal(t, session1, state.sessions["test-session-id"])
		assert.Contains(t, state.userSessions["test-user"], "test-session-id")
		assert.NotContains(t, state.userSessions["another-user"], "test-session-id")
	})

	// Test case 3: Add session with nil session
	t.Run("AddSessionWithNilSession", func(t *testing.T) {
		state := NewSessionState()

		var session *Session = nil

		err := state.AddSession(session)

		// Verify addition fails
		require.Error(t, err)
		assert.Equal(t, "session cannot be nil", err.Error())
		assert.Empty(t, state.sessions)
	})
}

func TestSessionState_RemoveSession(t *testing.T) {
	// Test case 1: Remove session successfully
	t.Run("RemoveSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Remove session
		err = state.RemoveSession("test-session-id")

		// Verify session is removed
		require.NoError(t, err)
		assert.NotContains(t, state.sessions, "test-session-id")

		// Verify session is removed from user index
		assert.NotContains(t, state.userSessions["test-user"], "test-session-id")

		// Verify session is removed from language index
		assert.NotContains(t, state.languageSessions["python"], "test-session-id")

		// Verify session is removed from status index
		assert.NotContains(t, state.statusSessions[SessionStatusActive], "test-session-id")
	})

	// Test case 2: Remove non-existent session
	t.Run("RemoveNonExistentSession", func(t *testing.T) {
		state := NewSessionState()

		err := state.RemoveSession("non-existent-session-id")

		// Verify removal fails
		require.Error(t, err)
		assert.Equal(t, "session not found: non-existent-session-id", err.Error())
	})
}

func TestSessionState_GetSession(t *testing.T) {
	// Test case 1: Get session successfully
	t.Run("GetSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get session
		retrievedSession, err := state.GetSession("test-session-id")

		// Verify session is retrieved
		require.NoError(t, err)
		require.NotNil(t, retrievedSession)
		assert.Equal(t, session, retrievedSession)
	})

	// Test case 2: Get non-existent session
	t.Run("GetNonExistentSession", func(t *testing.T) {
		state := NewSessionState()

		retrievedSession, err := state.GetSession("non-existent-session-id")

		// Verify retrieval fails
		require.Error(t, err)
		assert.Equal(t, "session not found: non-existent-session-id", err.Error())
		assert.Nil(t, retrievedSession)
	})
}

func TestSessionState_GetAllSessions(t *testing.T) {
	// Test case 1: Get all sessions successfully
	t.Run("GetAllSessionsSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		// Get all sessions
		sessions := state.GetAllSessions()

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, session1, sessions["session1"])
		assert.Equal(t, session2, sessions["session2"])
	})

	// Test case 2: Get all sessions with empty state
	t.Run("GetAllSessionsWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		sessions := state.GetAllSessions()

		// Verify sessions are empty
		assert.Empty(t, sessions)
	})
}

func TestSessionState_GetSessionsByUser(t *testing.T) {
	// Test case 1: Get sessions by user successfully
	t.Run("GetSessionsByUserSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user1",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get sessions by user
		sessions := state.GetSessionsByUser("user1")

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, session1, sessions["session1"])
		assert.Equal(t, session3, sessions["session3"])
	})

	// Test case 2: Get sessions by non-existent user
	t.Run("GetSessionsByNonExistentUser", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get sessions by non-existent user
		sessions := state.GetSessionsByUser("non-existent-user")

		// Verify sessions are empty
		assert.Empty(t, sessions)
	})
}

func TestSessionState_GetSessionsByLanguage(t *testing.T) {
	// Test case 1: Get sessions by language successfully
	t.Run("GetSessionsByLanguageSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "python",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get sessions by language
		sessions := state.GetSessionsByLanguage("python")

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, session1, sessions["session1"])
		assert.Equal(t, session3, sessions["session3"])
	})

	// Test case 2: Get sessions by non-existent language
	t.Run("GetSessionsByNonExistentLanguage", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get sessions by non-existent language
		sessions := state.GetSessionsByLanguage("non-existent-language")

		// Verify sessions are empty
		assert.Empty(t, sessions)
	})
}

func TestSessionState_GetSessionsByStatus(t *testing.T) {
	// Test case 1: Get sessions by status successfully
	t.Run("GetSessionsByStatusSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get sessions by status
		sessions := state.GetSessionsByStatus(SessionStatusActive)

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, session1, sessions["session1"])
		assert.Equal(t, session3, sessions["session3"])
	})

	// Test case 2: Get sessions by non-existent status
	t.Run("GetSessionsByNonExistentStatus", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get sessions by non-existent status
		sessions := state.GetSessionsByStatus("non-existent-status")

		// Verify sessions are empty
		assert.Empty(t, sessions)
	})
}

func TestSessionState_UpdateSession(t *testing.T) {
	// Test case 1: Update session successfully
	t.Run("UpdateSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Update session
		updatedSession := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusInactive, // Changed status
		}

		err = state.UpdateSession(updatedSession)

		// Verify session is updated
		require.NoError(t, err)
		assert.Equal(t, SessionStatusInactive, state.sessions["test-session-id"].Status)

		// Verify session is removed from old status index
		assert.NotContains(t, state.statusSessions[SessionStatusActive], "test-session-id")

		// Verify session is added to new status index
		assert.Contains(t, state.statusSessions[SessionStatusInactive], "test-session-id")
	})

	// Test case 2: Update non-existent session
	t.Run("UpdateNonExistentSession", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "non-existent-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		err := state.UpdateSession(session)

		// Verify update fails
		require.Error(t, err)
		assert.Equal(t, "session not found: non-existent-session-id", err.Error())
	})

	// Test case 3: Update session with changed user ID
	t.Run("UpdateSessionWithChangedUserID", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Update session with changed user ID
		updatedSession := &Session{
			ID:       "test-session-id",
			UserID:   "another-user", // Changed user ID
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		err = state.UpdateSession(updatedSession)

		// Verify session is updated
		require.NoError(t, err)
		assert.Equal(t, "another-user", state.sessions["test-session-id"].UserID)

		// Verify session is removed from old user index
		assert.NotContains(t, state.userSessions["test-user"], "test-session-id")

		// Verify session is added to new user index
		assert.Contains(t, state.userSessions["another-user"], "test-session-id")
	})

	// Test case 4: Update session with changed language
	t.Run("UpdateSessionWithChangedLanguage", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Update session with changed language
		updatedSession := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "javascript", // Changed language
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		err = state.UpdateSession(updatedSession)

		// Verify session is updated
		require.NoError(t, err)
		assert.Equal(t, "javascript", state.sessions["test-session-id"].Language)

		// Verify session is removed from old language index
		assert.NotContains(t, state.languageSessions["python"], "test-session-id")

		// Verify session is added to new language index
		assert.Contains(t, state.languageSessions["javascript"], "test-session-id")
	})
}

func TestSessionState_HasSession(t *testing.T) {
	// Test case 1: Has session successfully
	t.Run("HasSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Add session first
		err := state.AddSession(session)
		require.NoError(t, err)

		// Check if session exists
		hasSession := state.HasSession("test-session-id")

		// Verify session exists
		assert.True(t, hasSession)
	})

	// Test case 2: Has non-existent session
	t.Run("HasNonExistentSession", func(t *testing.T) {
		state := NewSessionState()

		// Check if session exists
		hasSession := state.HasSession("non-existent-session-id")

		// Verify session does not exist
		assert.False(t, hasSession)
	})
}

func TestSessionState_GetSessionCount(t *testing.T) {
	// Test case 1: Get session count successfully
	t.Run("GetSessionCountSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get session count
		count := state.GetSessionCount()

		// Verify count is correct
		assert.Equal(t, 3, count)
	})

	// Test case 2: Get session count with empty state
	t.Run("GetSessionCountWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		count := state.GetSessionCount()

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionState_GetSessionCountByUser(t *testing.T) {
	// Test case 1: Get session count by user successfully
	t.Run("GetSessionCountByUserSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user1",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get session count by user
		count := state.GetSessionCountByUser("user1")

		// Verify count is correct
		assert.Equal(t, 2, count)
	})

	// Test case 2: Get session count by non-existent user
	t.Run("GetSessionCountByNonExistentUser", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get session count by non-existent user
		count := state.GetSessionCountByUser("non-existent-user")

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionState_GetSessionCountByLanguage(t *testing.T) {
	// Test case 1: Get session count by language successfully
	t.Run("GetSessionCountByLanguageSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "python",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get session count by language
		count := state.GetSessionCountByLanguage("python")

		// Verify count is correct
		assert.Equal(t, 2, count)
	})

	// Test case 2: Get session count by non-existent language
	t.Run("GetSessionCountByNonExistentLanguage", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get session count by non-existent language
		count := state.GetSessionCountByLanguage("non-existent-language")

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionState_GetSessionCountByStatus(t *testing.T) {
	// Test case 1: Get session count by status successfully
	t.Run("GetSessionCountByStatusSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get session count by status
		count := state.GetSessionCountByStatus(SessionStatusActive)

		// Verify count is correct
		assert.Equal(t, 2, count)
	})

	// Test case 2: Get session count by non-existent status
	t.Run("GetSessionCountByNonExistentStatus", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		// Add session
		err := state.AddSession(session)
		require.NoError(t, err)

		// Get session count by non-existent status
		count := state.GetSessionCountByStatus("non-existent-status")

		// Verify count is 0
		assert.Equal(t, 0, count)
	})
}

func TestSessionState_Clear(t *testing.T) {
	// Test case 1: Clear state successfully
	t.Run("ClearStateSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		// Clear state
		state.Clear()

		// Verify state is cleared
		assert.Empty(t, state.sessions)
		assert.Empty(t, state.userSessions)
		assert.Empty(t, state.languageSessions)
		assert.Empty(t, state.statusSessions)
	})

	// Test case 2: Clear empty state
	t.Run("ClearEmptyState", func(t *testing.T) {
		state := NewSessionState()

		// Clear state
		state.Clear()

		// Verify state is still empty
		assert.Empty(t, state.sessions)
		assert.Empty(t, state.userSessions)
		assert.Empty(t, state.languageSessions)
		assert.Empty(t, state.statusSessions)
	})
}

func TestSessionState_GetSessionIDs(t *testing.T) {
	// Test case 1: Get session IDs successfully
	t.Run("GetSessionIDsSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get session IDs
		ids := state.GetSessionIDs()

		// Verify IDs are retrieved
		require.Len(t, ids, 3)
		assert.Contains(t, ids, "session1")
		assert.Contains(t, ids, "session2")
		assert.Contains(t, ids, "session3")
	})

	// Test case 2: Get session IDs with empty state
	t.Run("GetSessionIDsWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		ids := state.GetSessionIDs()

		// Verify IDs are empty
		assert.Empty(t, ids)
	})
}

func TestSessionState_GetUserIDs(t *testing.T) {
	// Test case 1: Get user IDs successfully
	t.Run("GetUserIDsSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user1",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get user IDs
		ids := state.GetUserIDs()

		// Verify IDs are retrieved
		require.Len(t, ids, 2)
		assert.Contains(t, ids, "user1")
		assert.Contains(t, ids, "user2")
	})

	// Test case 2: Get user IDs with empty state
	t.Run("GetUserIDsWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		ids := state.GetUserIDs()

		// Verify IDs are empty
		assert.Empty(t, ids)
	})
}

func TestSessionState_GetLanguageNames(t *testing.T) {
	// Test case 1: Get language names successfully
	t.Run("GetLanguageNamesSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "python",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get language names
		names := state.GetLanguageNames()

		// Verify names are retrieved
		require.Len(t, names, 2)
		assert.Contains(t, names, "python")
		assert.Contains(t, names, "javascript")
	})

	// Test case 2: Get language names with empty state
	t.Run("GetLanguageNamesWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		names := state.GetLanguageNames()

		// Verify names are empty
		assert.Empty(t, names)
	})
}

func TestSessionState_GetStatusValues(t *testing.T) {
	// Test case 1: Get status values successfully
	t.Run("GetStatusValuesSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session1 := &Session{
			ID:       "session1",
			UserID:   "user1",
			Language: "python",
			Token:    "token1",
			Status:   SessionStatusActive,
		}

		session2 := &Session{
			ID:       "session2",
			UserID:   "user2",
			Language: "javascript",
			Token:    "token2",
			Status:   SessionStatusInactive,
		}

		session3 := &Session{
			ID:       "session3",
			UserID:   "user3",
			Language: "go",
			Token:    "token3",
			Status:   SessionStatusActive,
		}

		// Add sessions
		err1 := state.AddSession(session1)
		require.NoError(t, err1)

		err2 := state.AddSession(session2)
		require.NoError(t, err2)

		err3 := state.AddSession(session3)
		require.NoError(t, err3)

		// Get status values
		values := state.GetStatusValues()

		// Verify values are retrieved
		require.Len(t, values, 2)
		assert.Contains(t, values, SessionStatusActive)
		assert.Contains(t, values, SessionStatusInactive)
	})

	// Test case 2: Get status values with empty state
	t.Run("GetStatusValuesWithEmptyState", func(t *testing.T) {
		state := NewSessionState()

		values := state.GetStatusValues()

		// Verify values are empty
		assert.Empty(t, values)
	})
}

func TestSessionState_indexSession(t *testing.T) {
	// Test case 1: Index session successfully
	t.Run("IndexSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Index session
		state.indexSession(session)

		// Verify session is indexed by user
		assert.Contains(t, state.userSessions["test-user"], "test-session-id")

		// Verify session is indexed by language
		assert.Contains(t, state.languageSessions["python"], "test-session-id")

		// Verify session is indexed by status
		assert.Contains(t, state.statusSessions[SessionStatusActive], "test-session-id")
	})
}

func TestSessionState_unindexSession(t *testing.T) {
	// Test case 1: Unindex session successfully
	t.Run("UnindexSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Index session first
		state.indexSession(session)

		// Unindex session
		state.unindexSession(session)

		// Verify session is unindexed by user
		assert.NotContains(t, state.userSessions["test-user"], "test-session-id")

		// Verify session is unindexed by language
		assert.NotContains(t, state.languageSessions["python"], "test-session-id")

		// Verify session is unindexed by status
		assert.NotContains(t, state.statusSessions[SessionStatusActive], "test-session-id")
	})
}

func TestSessionState_reindexSession(t *testing.T) {
	// Test case 1: Reindex session successfully
	t.Run("ReindexSessionSuccessfully", func(t *testing.T) {
		state := NewSessionState()

		session := &Session{
			ID:       "test-session-id",
			UserID:   "test-user",
			Language: "python",
			Token:    "test-token",
			Status:   SessionStatusActive,
		}

		// Index session first
		state.indexSession(session)

		// Update session
		updatedSession := &Session{
			ID:       "test-session-id",
			UserID:   "another-user", // Changed user ID
			Language: "javascript",  // Changed language
			Token:    "test-token",
			Status:   SessionStatusInactive, // Changed status
		}

		// Reindex session
		state.reindexSession(session, updatedSession)

		// Verify session is unindexed from old indices
		assert.NotContains(t, state.userSessions["test-user"], "test-session-id")
		assert.NotContains(t, state.languageSessions["python"], "test-session-id")
		assert.NotContains(t, state.statusSessions[SessionStatusActive], "test-session-id")

		// Verify session is indexed with new indices
		assert.Contains(t, state.userSessions["another-user"], "test-session-id")
		assert.Contains(t, state.languageSessions["javascript"], "test-session-id")
		assert.Contains(t, state.statusSessions[SessionStatusInactive], "test-session-id")
	})
}