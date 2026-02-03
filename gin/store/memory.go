package store

import (
	"sync"

	"go-web-perf/gin/models"
)

type MemoryStore struct {
	users  map[string]models.User
	orders []models.Order
	mu     sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users: map[string]models.User{
			"1": {ID: "1", Name: "Alice", Email: "alice@test.com"},
			"2": {ID: "2", Name: "Bob", Email: "bob@test.com"},
		},
		orders: make([]models.Order, 0, 1024),
	}
}

func (m *MemoryStore) GetUser(id string) (models.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	return u, ok
}

func (m *MemoryStore) CreateOrder(o models.Order) {
	m.mu.Lock()
	m.orders = append(m.orders, o)
	m.mu.Unlock()
}
