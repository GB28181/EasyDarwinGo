package rtsp

import (
	"fmt"
	"sync"
)

// UserProvider abstracts user credential lookup for RTSP authentication.
type UserProvider interface {
	// GetPassword returns the plaintext password for the given username.
	// Returns an error if the user does not exist.
	GetPassword(username string) (string, error)
}

// MockUserProvider is an in-memory user store for development and testing.
type MockUserProvider struct {
	mu    sync.RWMutex
	users map[string]string // username → password (plaintext)
}

// NewMockUserProvider creates a mock provider with default admin user.
func NewMockUserProvider() *MockUserProvider {
	return &MockUserProvider{
		users: map[string]string{
			"admin": "admin",
		},
	}
}

// GetPassword implements UserProvider.
func (m *MockUserProvider) GetPassword(username string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	pwd, ok := m.users[username]
	if !ok {
		return "", fmt.Errorf("user %q not found", username)
	}
	return pwd, nil
}

// AddUser adds or updates a user in the mock store.
func (m *MockUserProvider) AddUser(username, password string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[username] = password
}

// RemoveUser removes a user from the mock store.
func (m *MockUserProvider) RemoveUser(username string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.users, username)
}

// authProvider is the package-level user provider used by CheckAuth.
// Defaults to RedisUserProvider for production persistence.
// Falls back to MockUserProvider if Redis is unavailable.
var authProvider UserProvider = NewRedisUserProvider()

// SetUserProvider replaces the default user provider.
func SetUserProvider(p UserProvider) {
	authProvider = p
}
