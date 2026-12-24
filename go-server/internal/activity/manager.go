package activity

import "sync"

const maxUsers = 3

// Manager keeps a concurrency-safe list of the most recently active IDs.
type Manager struct {
	mu   sync.Mutex
	ids  []string
}

// Add appends an ID and returns a snapshot containing at most the latest IDs.
func (m *Manager) Add(id string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ids = append(m.ids, id)
	if len(m.ids) > maxUsers {
		m.ids = append([]string(nil), m.ids[len(m.ids)-maxUsers:]...)
	}
	return append([]string(nil), m.ids...)
}
