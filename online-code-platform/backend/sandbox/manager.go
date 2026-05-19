package sandbox

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Sandbox struct {
	ID        string
	CreatedAt time.Time
	Language  string
	Code      string
}

type Manager struct {
	sandboxes map[string]*Sandbox
	mu        sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		sandboxes: make(map[string]*Sandbox),
	}
}

func (m *Manager) CreateSandbox() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := uuid.New().String()
	m.sandboxes[id] = &Sandbox{
		ID:        id,
		CreatedAt: time.Now(),
		Language:  "python",
	}

	return id
}

func (m *Manager) GetSandbox(id string) (*Sandbox, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sandbox, exists := m.sandboxes[id]
	return sandbox, exists
}

func (m *Manager) UpdateSandboxCode(id, code string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if sandbox, exists := m.sandboxes[id]; exists {
		sandbox.Code = code
		return true
	}
	return false
}

func (m *Manager) UpdateSandboxLanguage(id, language string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if sandbox, exists := m.sandboxes[id]; exists {
		sandbox.Language = language
		return true
	}
	return false
}

func (m *Manager) RemoveSandbox(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sandboxes, id)
}

func (m *Manager) CleanupOldSandboxes(maxAge time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for id, sandbox := range m.sandboxes {
		if sandbox.CreatedAt.Before(cutoff) {
			delete(m.sandboxes, id)
		}
	}
}

func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.sandboxes)
}
