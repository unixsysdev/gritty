package sessions

import (
	"context"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
)

// Language represents a programming language configuration
type Language struct {
	Name        string
	Version     string
	Description string
}

// LanguageConfig represents a language configuration
type LanguageConfig struct {
	Name        string
	Version     string
	Description string
}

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

// SessionOptions represents options for creating a session
type SessionOptions struct {
	Timeout    time.Duration
	AutoRemove bool
	EnvVars    map[string]string
}

// MockDockerClient implements the DockerClient interface for testing
type MockDockerClient struct {
	mock.Mock
}

func (m *MockDockerClient) CreateContainer(ctx context.Context, config *docker.ContainerConfig) (string, error) {
	args := m.Called(ctx, config)
	return args.String(0), args.Error(1)
}

func (m *MockDockerClient) StartContainer(ctx context.Context, containerID string) error {
	args := m.Called(ctx, containerID)
	return args.Error(0)
}

func (m *MockDockerClient) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockDockerClient) RestartContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockDockerClient) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := m.Called(ctx, containerID, force)
	return args.Error(0)
}

func (m *MockDockerClient) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockDockerClient) ListContainers(ctx context.Context, all bool, filters filters.Args) ([]types.Container, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockDockerClient) GetContainerLogs(ctx context.Context, containerID string, options types.ContainerLogsOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, containerID, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockDockerClient) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockDockerClient) ExecCreate(ctx context.Context, containerID string, config types.ExecConfig) (string, error) {
	args := m.Called(ctx, containerID, config)
	return args.String(0), args.Error(1)
}

func (m *MockDockerClient) ExecStart(ctx context.Context, execID string, config types.ExecStartCheck) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockDockerClient) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockDockerClient) ExecResize(ctx context.Context, execID string, height, width int) error {
	args := m.Called(ctx, execID, height, width)
	return args.Error(0)
}

func (m *MockDockerClient) BuildImage(ctx context.Context, dockerfile io.Reader, options types.ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, dockerfile, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockDockerClient) PullImage(ctx context.Context, ref string, options types.ImagePullOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, ref, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockDockerClient) RemoveImage(ctx context.Context, imageID string, options types.ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockDockerClient) InspectImage(ctx context.Context, imageID string) (types.ImageInspect, error) {
	args := m.Called(ctx, imageID)
	return args.Get(0).(types.ImageInspect), args.Error(1)
}

func (m *MockDockerClient) ListImages(ctx context.Context, all bool, filters filters.Args) ([]image.Summary, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]image.Summary), args.Error(1)
}

func (m *MockDockerClient) TagImage(ctx context.Context, imageID, ref string) error {
	args := m.Called(ctx, imageID, ref)
	return args.Error(0)
}

func (m *MockDockerClient) PruneImages(ctx context.Context, filters filters.Args) (types.ImagesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.ImagesPruneReport), args.Error(1)
}

func (m *MockDockerClient) CreateVolume(ctx context.Context, options volume.CreateOptions) (types.Volume, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockDockerClient) InspectVolume(ctx context.Context, volumeID string) (types.Volume, error) {
	args := m.Called(ctx, volumeID)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockDockerClient) ListVolumes(ctx context.Context, filters filters.Args) (volume.VolumesListOKBody, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(volume.VolumesListOKBody), args.Error(1)
}

func (m *MockDockerClient) RemoveVolume(ctx context.Context, volumeID string, force bool) error {
	args := m.Called(ctx, volumeID, force)
	return args.Error(0)
}

func (m *MockDockerClient) PruneVolumes(ctx context.Context, filters filters.Args) (types.VolumesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.VolumesPruneReport), args.Error(1)
}

func (m *MockDockerClient) CreateNetwork(ctx context.Context, options network.CreateOptions) (string, string, error) {
	args := m.Called(ctx, options)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockDockerClient) InspectNetwork(ctx context.Context, networkID string) (types.NetworkResource, error) {
	args := m.Called(ctx, networkID)
	return args.Get(0).(types.NetworkResource), args.Error(1)
}

func (m *MockDockerClient) ListNetworks(ctx context.Context, filters filters.Args) ([]types.NetworkResource, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockDockerClient) RemoveNetwork(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockDockerClient) PruneNetworks(ctx context.Context, filters filters.Args) (types.NetworksPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.NetworksPruneReport), args.Error(1)
}

func (m *MockDockerClient) GetInfo(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockDockerClient) GetVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockDockerClient) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockDockerClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockLanguageRegistry implements the LanguageRegistry interface for testing
type MockLanguageRegistry struct {
	mock.Mock
}

func (m *MockLanguageRegistry) GetLanguage(name string) (*Language, error) {
	args := m.Called(name)
	return args.Get(0).(*Language), args.Error(1)
}

func (m *MockLanguageRegistry) GetAllLanguages() map[string]*Language {
	args := m.Called()
	return args.Get(0).(map[string]*Language)
}

func (m *MockLanguageRegistry) HasLanguage(name string) bool {
	args := m.Called(name)
	return args.Bool(0)
}

func (m *MockLanguageRegistry) GetLanguageNames() []string {
	args := m.Called()
	return args.Get(0).([]string)
}

func (m *MockLanguageRegistry) GetLanguageByExtension(extension string) (*Language, error) {
	args := m.Called(extension)
	return args.Get(0).(*Language), args.Error(1)
}

func (m *MockLanguageRegistry) GetLanguageNamesByExtensions(extensions []string) map[string]string {
	args := m.Called(extensions)
	return args.Get(0).(map[string]string)
}

func (m *MockLanguageRegistry) RegisterLanguage(language *Language) error {
	args := m.Called(language)
	return args.Error(0)
}

func (m *MockLanguageRegistry) UnregisterLanguage(name string) error {
	args := m.Called(name)
	return args.Error(0)
}

func (m *MockLanguageRegistry) LoadLanguagesFromConfigs(configs map[string]*LanguageConfig) error {
	args := m.Called(configs)
	return args.Error(0)
}

func (m *MockLanguageRegistry) ValidateLanguage(language *Language) error {
	args := m.Called(language)
	return args.Error(0)
}

// MockSessionAuth implements the SessionAuth interface for testing
type MockSessionAuth struct {
	mock.Mock
}

func (m *MockSessionAuth) Authenticate(token string) (string, error) {
	args := m.Called(token)
	return args.String(0), args.Error(1)
}

func (m *MockSessionAuth) GenerateToken(userID string) (string, error) {
	args := m.Called(userID)
	return args.String(0), args.Error(1)
}

func (m *MockSessionAuth) ValidateToken(token string) (string, error) {
	args := m.Called(token)
	return args.String(0), args.Error(1)
}

func (m *MockSessionAuth) RevokeToken(token string) error {
	args := m.Called(token)
	return args.Error(0)
}

func (m *MockSessionAuth) RevokeAllTokens(userID string) error {
	args := m.Called(userID)
	return args.Error(0)
}

func TestNewSessionManager(t *testing.T) {
	// Test case 1: Create new session manager
	t.Run("NewSessionManager", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := NewSessionManager(mockDockerClient, mockLanguageRegistry, mockSessionAuth)

		// Verify manager is created
		require.NotNil(t, manager)
		assert.Equal(t, mockDockerClient, manager.dockerClient)
		assert.Equal(t, mockLanguageRegistry, manager.languageRegistry)
		assert.Equal(t, mockSessionAuth, manager.sessionAuth)
		assert.NotNil(t, manager.sessions)
		assert.NotNil(t, manager.mutex)
		assert.NotNil(t, manager.logger)
	})
}

func TestSessionManager_CreateSession(t *testing.T) {
	// Test case 1: Create session successfully
	t.Run("CreateSessionSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "test-user"
		language := "python"
		options := &SessionOptions{
			Timeout: 30 * time.Minute,
		}

		languageObj := &Language{
			Name:        "python",
			Version:     "3.9",
			Description: "Python language",
		}

		mockLanguageRegistry.On("GetLanguage", language).
			Return(languageObj, nil)

		mockSessionAuth.On("GenerateToken", userID).
			Return("test-token", nil)

		// Mock container creation
		containerID := "test-container-id"
		mockDockerClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockDockerClient.On("StartContainer", ctx, containerID).
			Return(nil)

		session, err := manager.CreateSession(ctx, userID, language, options)

		// Verify session is created
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.Equal(t, userID, session.UserID)
		assert.Equal(t, language, session.Language)
		assert.Equal(t, containerID, session.ContainerID)
		assert.Equal(t, "test-token", session.Token)
		assert.Equal(t, SessionStatusActive, session.Status)
		assert.NotNil(t, session.CreatedAt)
		assert.NotNil(t, session.LastActivity)

		// Verify session is added to manager
		assert.Contains(t, manager.sessions, session.ID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Create session with invalid language
	t.Run("CreateSessionWithInvalidLanguage", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "test-user"
		language := "invalid-language"
		options := &SessionOptions{
			Timeout: 30 * time.Minute,
		}

		mockLanguageRegistry.On("GetLanguage", language).
			Return(nil, fmt.Errorf("language not found: %s", language))

		session, err := manager.CreateSession(ctx, userID, language, options)

		// Verify session creation fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("language not found: %s", language), err)
		assert.Nil(t, session)

		// Verify no session is added to manager
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 3: Create session with token generation error
	t.Run("CreateSessionWithTokenGenerationError", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "test-user"
		language := "python"
		options := &SessionOptions{
			Timeout: 30 * time.Minute,
		}

		languageObj := &Language{
			Name:        "python",
			Version:     "3.9",
			Description: "Python language",
		}

		mockLanguageRegistry.On("GetLanguage", language).
			Return(languageObj, nil)

		mockSessionAuth.On("GenerateToken", userID).
			Return("", fmt.Errorf("failed to generate token"))

		session, err := manager.CreateSession(ctx, userID, language, options)

		// Verify session creation fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("failed to generate token"), err)
		assert.Nil(t, session)

		// Verify no session is added to manager
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 4: Create session with container creation error
	t.Run("CreateSessionWithContainerCreationError", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "test-user"
		language := "python"
		options := &SessionOptions{
			Timeout: 30 * time.Minute,
		}

		languageObj := &Language{
			Name:        "python",
			Version:     "3.9",
			Description: "Python language",
		}

		mockLanguageRegistry.On("GetLanguage", language).
			Return(languageObj, nil)

		mockSessionAuth.On("GenerateToken", userID).
			Return("test-token", nil)

		// Mock container creation with error
		mockDockerClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", fmt.Errorf("failed to create container"))

		session, err := manager.CreateSession(ctx, userID, language, options)

		// Verify session creation fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("failed to create container"), err)
		assert.Nil(t, session)

		// Verify no session is added to manager
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSession(t *testing.T) {
	// Test case 1: Get session successfully
	t.Run("GetSessionSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: make(map[string]*Session{
				"test-session-id": {
					ID:       "test-session-id",
					UserID:   "test-user",
					Language: "python",
					Token:    "test-token",
					Status:   SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		session, err := manager.GetSession(sessionID)

		// Verify session is retrieved
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.Equal(t, "test-session-id", session.ID)
		assert.Equal(t, "test-user", session.UserID)
		assert.Equal(t, "python", session.Language)
		assert.Equal(t, "test-token", session.Token)
		assert.Equal(t, SessionStatusActive, session.Status)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get non-existent session
	t.Run("GetNonExistentSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		sessionID := "non-existent-session-id"

		session, err := manager.GetSession(sessionID)

		// Verify session retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("session not found: %s", sessionID), err)
		assert.Nil(t, session)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSessionByToken(t *testing.T) {
	// Test case 1: Get session by token successfully
	t.Run("GetSessionByTokenSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: make(map[string]*Session{
				"test-session-id": {
					ID:       "test-session-id",
					UserID:   "test-user",
					Language: "python",
					Token:    "test-token",
					Status:   SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		token := "test-token"
		userID := "test-user"

		mockSessionAuth.On("ValidateToken", token).
			Return(userID, nil)

		session, err := manager.GetSessionByToken(token)

		// Verify session is retrieved
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.Equal(t, "test-session-id", session.ID)
		assert.Equal(t, "test-user", session.UserID)
		assert.Equal(t, "python", session.Language)
		assert.Equal(t, "test-token", session.Token)
		assert.Equal(t, SessionStatusActive, session.Status)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get session by invalid token
	t.Run("GetSessionByInvalidToken", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: make(map[string]*Session{
				"test-session-id": {
					ID:       "test-session-id",
					UserID:   "test-user",
					Language: "python",
					Token:    "test-token",
					Status:   SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		token := "invalid-token"

		mockSessionAuth.On("ValidateToken", token).
			Return("", fmt.Errorf("invalid token"))

		session, err := manager.GetSessionByToken(token)

		// Verify session retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("invalid token"), err)
		assert.Nil(t, session)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 3: Get session by token with no matching session
	t.Run("GetSessionByTokenWithNoMatchingSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		token := "test-token"
		userID := "test-user"

		mockSessionAuth.On("ValidateToken", token).
			Return(userID, nil)

		session, err := manager.GetSessionByToken(token)

		// Verify session retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("session not found for user: %s", userID), err)
		assert.Nil(t, session)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetAllSessions(t *testing.T) {
	// Test case 1: Get all sessions successfully
	t.Run("GetAllSessionsSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:       "session1",
					UserID:   "user1",
					Language: "python",
					Token:    "token1",
					Status:   SessionStatusActive,
				},
				"session2": {
					ID:       "session2",
					UserID:   "user2",
					Language: "javascript",
					Token:    "token2",
					Status:   SessionStatusInactive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessions := manager.GetAllSessions()

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, "session1", sessions["session1"].ID)
		assert.Equal(t, "session2", sessions["session2"].ID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get all sessions with empty sessions
	t.Run("GetAllSessionsWithEmptySessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		sessions := manager.GetAllSessions()

		// Verify sessions are empty
		assert.Empty(t, sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSessionsByUser(t *testing.T) {
	// Test case 1: Get sessions by user successfully
	t.Run("GetSessionsByUserSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:       "session1",
					UserID:   "user1",
					Language: "python",
					Token:    "token1",
					Status:   SessionStatusActive,
				},
				"session2": {
					ID:       "session2",
					UserID:   "user2",
					Language: "javascript",
					Token:    "token2",
					Status:   SessionStatusInactive,
				},
				"session3": {
					ID:       "session3",
					UserID:   "user1",
					Language: "go",
					Token:    "token3",
					Status:   SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		userID := "user1"

		sessions := manager.GetSessionsByUser(userID)

		// Verify sessions are retrieved
		require.Len(t, sessions, 2)
		assert.Equal(t, "session1", sessions[0].ID)
		assert.Equal(t, "session3", sessions[1].ID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get sessions by user with no matching sessions
	t.Run("GetSessionsByUserWithNoMatchingSessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:       "session1",
					UserID:   "user1",
					Language: "python",
					Token:    "token1",
					Status:   SessionStatusActive,
				},
				"session2": {
					ID:       "session2",
					UserID:   "user2",
					Language: "javascript",
					Token:    "token2",
					Status:   SessionStatusInactive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		userID := "user3"

		sessions := manager.GetSessionsByUser(userID)

		// Verify sessions are empty
		assert.Empty(t, sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 3: Get sessions by user with empty sessions
	t.Run("GetSessionsByUserWithEmptySessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		userID := "user1"

		sessions := manager.GetSessionsByUser(userID)

		// Verify sessions are empty
		assert.Empty(t, sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_CloseSession(t *testing.T) {
	// Test case 1: Close session successfully
	t.Run("CloseSessionSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:          "test-session-id",
					UserID:      "test-user",
					Language:    "python",
					Token:       "test-token",
					ContainerID: "test-container-id",
					Status:      SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()
		sessionID := "test-session-id"

		// Mock container stop
		mockDockerClient.On("StopContainer", ctx, "test-container-id", time.Second*10).
			Return(nil)

		// Mock container removal
		mockDockerClient.On("RemoveContainer", ctx, "test-container-id", true).
			Return(nil)

		// Mock token revocation
		mockSessionAuth.On("RevokeToken", "test-token").
			Return(nil)

		err := manager.CloseSession(ctx, sessionID)

		// Verify session is closed
		require.NoError(t, err)

		// Verify session is removed from manager
		assert.NotContains(t, manager.sessions, sessionID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Close non-existent session
	t.Run("CloseNonExistentSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		sessionID := "non-existent-session-id"

		err := manager.CloseSession(ctx, sessionID)

		// Verify session closing fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("session not found: %s", sessionID), err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 3: Close session with container stop error
	t.Run("CloseSessionWithContainerStopError", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:          "test-session-id",
					UserID:      "test-user",
					Language:    "python",
					Token:       "test-token",
					ContainerID: "test-container-id",
					Status:      SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()
		sessionID := "test-session-id"

		// Mock container stop with error
		mockDockerClient.On("StopContainer", ctx, "test-container-id", time.Second*10).
			Return(fmt.Errorf("failed to stop container"))

		// Mock container removal (should still be called even if stop fails)
		mockDockerClient.On("RemoveContainer", ctx, "test-container-id", true).
			Return(nil)

		// Mock token revocation (should still be called even if stop fails)
		mockSessionAuth.On("RevokeToken", "test-token").
			Return(nil)

		err := manager.CloseSession(ctx, sessionID)

		// Verify session closing fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("failed to stop container"), err)

		// Verify session is still removed from manager
		assert.NotContains(t, manager.sessions, sessionID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_CloseAllSessions(t *testing.T) {
	// Test case 1: Close all sessions successfully
	t.Run("CloseAllSessionsSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:          "session1",
					UserID:      "user1",
					Language:    "python",
					Token:       "token1",
					ContainerID: "container1",
					Status:      SessionStatusActive,
				},
				"session2": {
					ID:          "session2",
					UserID:      "user2",
					Language:    "javascript",
					Token:       "token2",
					ContainerID: "container2",
					Status:      SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()

		// Mock container stops
		mockDockerClient.On("StopContainer", ctx, "container1", time.Second*10).
			Return(nil)
		mockDockerClient.On("StopContainer", ctx, "container2", time.Second*10).
			Return(nil)

		// Mock container removals
		mockDockerClient.On("RemoveContainer", ctx, "container1", true).
			Return(nil)
		mockDockerClient.On("RemoveContainer", ctx, "container2", true).
			Return(nil)

		// Mock token revocations
		mockSessionAuth.On("RevokeToken", "token1").
			Return(nil)
		mockSessionAuth.On("RevokeToken", "token2").
			Return(nil)

		err := manager.CloseAllSessions(ctx)

		// Verify all sessions are closed
		require.NoError(t, err)

		// Verify sessions are removed from manager
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Close all sessions with empty sessions
	t.Run("CloseAllSessionsWithEmptySessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()

		err := manager.CloseAllSessions(ctx)

		// Verify closing is successful even with no sessions
		require.NoError(t, err)

		// Verify sessions are still empty
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_CloseSessionsByUser(t *testing.T) {
	// Test case 1: Close sessions by user successfully
	t.Run("CloseSessionsByUserSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:          "session1",
					UserID:      "user1",
					Language:    "python",
					Token:       "token1",
					ContainerID: "container1",
					Status:      SessionStatusActive,
				},
				"session2": {
					ID:          "session2",
					UserID:      "user2",
					Language:    "javascript",
					Token:       "token2",
					ContainerID: "container2",
					Status:      SessionStatusActive,
				},
				"session3": {
					ID:          "session3",
					UserID:      "user1",
					Language:    "go",
					Token:       "token3",
					ContainerID: "container3",
					Status:      SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "user1"

		// Mock container stops for user1's sessions
		mockDockerClient.On("StopContainer", ctx, "container1", time.Second*10).
			Return(nil)
		mockDockerClient.On("StopContainer", ctx, "container3", time.Second*10).
			Return(nil)

		// Mock container removals for user1's sessions
		mockDockerClient.On("RemoveContainer", ctx, "container1", true).
			Return(nil)
		mockDockerClient.On("RemoveContainer", ctx, "container3", true).
			Return(nil)

		// Mock token revocations for user1's sessions
		mockSessionAuth.On("RevokeToken", "token1").
			Return(nil)
		mockSessionAuth.On("RevokeToken", "token3").
			Return(nil)

		err := manager.CloseSessionsByUser(ctx, userID)

		// Verify user's sessions are closed
		require.NoError(t, err)

		// Verify user's sessions are removed from manager
		assert.NotContains(t, manager.sessions, "session1")
		assert.NotContains(t, manager.sessions, "session3")
		assert.Contains(t, manager.sessions, "session2") // Should still exist

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Close sessions by user with no matching sessions
	t.Run("CloseSessionsByUserWithNoMatchingSessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:          "session1",
					UserID:      "user1",
					Language:    "python",
					Token:       "token1",
					ContainerID: "container1",
					Status:      SessionStatusActive,
				},
				"session2": {
					ID:          "session2",
					UserID:      "user2",
					Language:    "javascript",
					Token:       "token2",
					ContainerID: "container2",
					Status:      SessionStatusActive,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()
		userID := "user3"

		err := manager.CloseSessionsByUser(ctx, userID)

		// Verify closing is successful even with no matching sessions
		require.NoError(t, err)

		// Verify sessions are unchanged
		assert.Len(t, manager.sessions, 2)
		assert.Contains(t, manager.sessions, "session1")
		assert.Contains(t, manager.sessions, "session2")

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_UpdateSessionActivity(t *testing.T) {
	// Test case 1: Update session activity successfully
	t.Run("UpdateSessionActivitySuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		// Create a session with an old last activity time
		oldTime := time.Now().Add(-1 * time.Hour)
		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:            "test-session-id",
					UserID:        "test-user",
					Language:      "python",
					Token:         "test-token",
					Status:        SessionStatusActive,
					CreatedAt:     oldTime,
					LastActivity:  oldTime,
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		err := manager.UpdateSessionActivity(sessionID)

		// Verify session activity is updated
		require.NoError(t, err)

		// Verify last activity time is updated
		assert.True(t, manager.sessions[sessionID].LastActivity.After(oldTime))

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Update activity for non-existent session
	t.Run("UpdateActivityForNonExistentSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		sessionID := "non-existent-session-id"

		err := manager.UpdateSessionActivity(sessionID)

		// Verify activity update fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("session not found: %s", sessionID), err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_CleanupExpiredSessions(t *testing.T) {
	// Test case 1: Cleanup expired sessions successfully
	t.Run("CleanupExpiredSessionsSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		// Create sessions with different last activity times
		expiredTime := time.Now().Add(-2 * time.Hour)
		activeTime := time.Now().Add(-30 * time.Minute)
		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"expired-session": {
					ID:           "expired-session",
					UserID:       "user1",
					Language:     "python",
					Token:        "token1",
					ContainerID:  "container1",
					Status:       SessionStatusActive,
					LastActivity: expiredTime,
				},
				"active-session": {
					ID:           "active-session",
					UserID:       "user2",
					Language:     "javascript",
					Token:        "token2",
					ContainerID:  "container2",
					Status:       SessionStatusActive,
					LastActivity: activeTime,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()
		timeout := 1 * time.Hour // Sessions older than 1 hour should be cleaned up

		// Mock container stop for expired session
		mockDockerClient.On("StopContainer", ctx, "container1", time.Second*10).
			Return(nil)

		// Mock container removal for expired session
		mockDockerClient.On("RemoveContainer", ctx, "container1", true).
			Return(nil)

		// Mock token revocation for expired session
		mockSessionAuth.On("RevokeToken", "token1").
			Return(nil)

		err := manager.CleanupExpiredSessions(ctx, timeout)

		// Verify cleanup is successful
		require.NoError(t, err)

		// Verify expired session is removed
		assert.NotContains(t, manager.sessions, "expired-session")
		assert.Contains(t, manager.sessions, "active-session") // Should still exist

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Cleanup expired sessions with empty sessions
	t.Run("CleanupExpiredSessionsWithEmptySessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		ctx := context.Background()
		timeout := 1 * time.Hour

		err := manager.CleanupExpiredSessions(ctx, timeout)

		// Verify cleanup is successful even with no sessions
		require.NoError(t, err)

		// Verify sessions are still empty
		assert.Empty(t, manager.sessions)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSessionCount(t *testing.T) {
	// Test case 1: Get session count successfully
	t.Run("GetSessionCountSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:     "session1",
					UserID: "user1",
				},
				"session2": {
					ID:     "session2",
					UserID: "user2",
				},
				"session3": {
					ID:     "session3",
					UserID: "user3",
				},
			},
			mutex: &sync.RWMutex{},
		}

		count := manager.GetSessionCount()

		// Verify session count is retrieved
		assert.Equal(t, 3, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get session count with empty sessions
	t.Run("GetSessionCountWithEmptySessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		count := manager.GetSessionCount()

		// Verify session count is 0
		assert.Equal(t, 0, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSessionCountByUser(t *testing.T) {
	// Test case 1: Get session count by user successfully
	t.Run("GetSessionCountByUserSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:     "session1",
					UserID: "user1",
				},
				"session2": {
					ID:     "session2",
					UserID: "user2",
				},
				"session3": {
					ID:     "session3",
					UserID: "user1",
				},
			},
			mutex: &sync.RWMutex{},
		}

		userID := "user1"

		count := manager.GetSessionCountByUser(userID)

		// Verify session count is retrieved
		assert.Equal(t, 2, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get session count by user with no matching sessions
	t.Run("GetSessionCountByUserWithNoMatchingSessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:     "session1",
					UserID: "user1",
				},
				"session2": {
					ID:     "session2",
					UserID: "user2",
				},
			},
			mutex: &sync.RWMutex{},
		}

		userID := "user3"

		count := manager.GetSessionCountByUser(userID)

		// Verify session count is 0
		assert.Equal(t, 0, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_GetSessionCountByLanguage(t *testing.T) {
	// Test case 1: Get session count by language successfully
	t.Run("GetSessionCountByLanguageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:       "session1",
					Language: "python",
				},
				"session2": {
					ID:       "session2",
					Language: "javascript",
				},
				"session3": {
					ID:       "session3",
					Language: "python",
				},
			},
			mutex: &sync.RWMutex{},
		}

		language := "python"

		count := manager.GetSessionCountByLanguage(language)

		// Verify session count is retrieved
		assert.Equal(t, 2, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Get session count by language with no matching sessions
	t.Run("GetSessionCountByLanguageWithNoMatchingSessions", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"session1": {
					ID:       "session1",
					Language: "python",
				},
				"session2": {
					ID:       "session2",
					Language: "javascript",
				},
			},
			mutex: &sync.RWMutex{},
		}

		language := "go"

		count := manager.GetSessionCountByLanguage(language)

		// Verify session count is 0
		assert.Equal(t, 0, count)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_HasSession(t *testing.T) {
	// Test case 1: Has session successfully
	t.Run("HasSessionSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:     "test-session-id",
					UserID: "test-user",
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		hasSession := manager.HasSession(sessionID)

		// Verify session exists
		assert.True(t, hasSession)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Has non-existent session
	t.Run("HasNonExistentSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		sessionID := "non-existent-session-id"

		hasSession := manager.HasSession(sessionID)

		// Verify session does not exist
		assert.False(t, hasSession)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionManager_ValidateSession(t *testing.T) {
	// Test case 1: Validate valid session
	t.Run("ValidateValidSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:            "test-session-id",
					UserID:        "test-user",
					Language:      "python",
					Token:         "test-token",
					Status:        SessionStatusActive,
					LastActivity:  time.Now(),
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		isValid := manager.ValidateSession(sessionID)

		// Verify session is valid
		assert.True(t, isValid)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 2: Validate non-existent session
	t.Run("ValidateNonExistentSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions:         make(map[string]*Session),
			mutex:            &sync.RWMutex{},
		}

		sessionID := "non-existent-session-id"

		isValid := manager.ValidateSession(sessionID)

		// Verify session is invalid
		assert.False(t, isValid)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 3: Validate inactive session
	t.Run("ValidateInactiveSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:           "test-session-id",
					UserID:       "test-user",
					Language:     "python",
					Token:        "test-token",
					Status:       SessionStatusInactive,
					LastActivity: time.Now(),
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		isValid := manager.ValidateSession(sessionID)

		// Verify session is invalid
		assert.False(t, isValid)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})

	// Test case 4: Validate expired session
	t.Run("ValidateExpiredSession", func(t *testing.T) {
		mockDockerClient := new(MockDockerClient)
		mockLanguageRegistry := new(MockLanguageRegistry)
		mockSessionAuth := new(MockSessionAuth)

		manager := &SessionManager{
			dockerClient:     mockDockerClient,
			languageRegistry: mockLanguageRegistry,
			sessionAuth:      mockSessionAuth,
			sessions: map[string]*Session{
				"test-session-id": {
					ID:            "test-session-id",
					UserID:        "test-user",
					Language:      "python",
					Token:         "test-token",
					Status:        SessionStatusActive,
					LastActivity:  time.Now().Add(-2 * time.Hour), // Expired
				},
			},
			mutex: &sync.RWMutex{},
		}

		sessionID := "test-session-id"

		isValid := manager.ValidateSession(sessionID)

		// Verify session is invalid
		assert.False(t, isValid)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
		mockLanguageRegistry.AssertExpectations(t)
		mockSessionAuth.AssertExpectations(t)
	})
}

func TestSessionString(t *testing.T) {
	// Test case 1: Get string representation of session
	t.Run("GetStringRepresentationOfSession", func(t *testing.T) {
		session := &Session{
			ID:           "test-session-id",
			UserID:       "test-user",
			Language:     "python",
			Token:        "test-token",
			ContainerID:  "test-container-id",
			Status:       SessionStatusActive,
			CreatedAt:    time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			LastActivity: time.Date(2023, 1, 1, 12, 30, 0, 0, time.UTC),
		}

		str := session.String()

		// Verify string representation
		assert.Contains(t, str, "test-session-id")
		assert.Contains(t, str, "test-user")
		assert.Contains(t, str, "python")
		assert.Contains(t, str, "test-container-id")
		assert.Contains(t, str, "active")
		assert.Contains(t, str, "2023-01-01 12:00:00")
		assert.Contains(t, str, "2023-01-01 12:30:00")
	})
}

func TestSessionOptionsString(t *testing.T) {
	// Test case 1: Get string representation of session options
	t.Run("GetStringRepresentationOfSessionOptions", func(t *testing.T) {
		options := &SessionOptions{
			Timeout:    30 * time.Minute,
			AutoRemove: true,
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
		}

		str := options.String()

		// Verify string representation
		assert.Contains(t, str, "30m0s")
		assert.Contains(t, str, "true")
		assert.Contains(t, str, "ENV1=value1")
		assert.Contains(t, str, "ENV2=value2")
	})
}