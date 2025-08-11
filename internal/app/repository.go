package app

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrItemNotFound = errors.New("item not found")
	ErrInvalidPage  = errors.New("invalid page parameters")
)

// InMemoryRepository implements ItemRepository using in-memory storage
type InMemoryRepository struct {
	mu    sync.RWMutex
	items map[string]*Item
	order []string // Maintain insertion order for consistent pagination
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		items: make(map[string]*Item),
		order: make([]string, 0),
	}
}

func (r *InMemoryRepository) Create(item *Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()
	item.UpdatedAt = item.CreatedAt

	r.items[item.ID] = item
	r.order = append(r.order, item.ID)

	return nil
}

func (r *InMemoryRepository) GetByID(id string) (*Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, exists := r.items[id]
	if !exists {
		return nil, ErrItemNotFound
	}

	// Return a copy to prevent external modifications
	itemCopy := *item
	return &itemCopy, nil
}

func (r *InMemoryRepository) Update(item *Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[item.ID]; !exists {
		return ErrItemNotFound
	}

	item.UpdatedAt = time.Now()
	r.items[item.ID] = item

	return nil
}

func (r *InMemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[id]; !exists {
		return ErrItemNotFound
	}

	delete(r.items, id)

	// Remove from order slice
	for i, orderID := range r.order {
		if orderID == id {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}

	return nil
}

func (r *InMemoryRepository) List(page, pageSize int) ([]*Item, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if page < 1 || pageSize < 1 {
		return nil, 0, ErrInvalidPage
	}

	totalCount := len(r.order)
	
	// Calculate start and end indices
	start := (page - 1) * pageSize
	if start >= totalCount {
		return []*Item{}, totalCount, nil
	}

	end := start + pageSize
	if end > totalCount {
		end = totalCount
	}

	// Get items in order
	items := make([]*Item, 0, end-start)
	for i := start; i < end; i++ {
		id := r.order[i]
		if item, exists := r.items[id]; exists {
			itemCopy := *item
			items = append(items, &itemCopy)
		}
	}

	return items, totalCount, nil
}

// SeedData adds some initial data for testing
func (r *InMemoryRepository) SeedData() {
	items := []*Item{
		{
			Name:        "Laptop",
			Description: "High-performance laptop for developers",
			Price:       1299.99,
		},
		{
			Name:        "Mechanical Keyboard",
			Description: "RGB mechanical keyboard with Cherry MX switches",
			Price:       149.99,
		},
		{
			Name:        "4K Monitor",
			Description: "27-inch 4K IPS monitor with HDR",
			Price:       499.99,
		},
		{
			Name:        "Wireless Mouse",
			Description: "Ergonomic wireless mouse with precision tracking",
			Price:       79.99,
		},
		{
			Name:        "USB-C Hub",
			Description: "7-in-1 USB-C hub with HDMI and ethernet",
			Price:       59.99,
		},
	}

	for _, item := range items {
		r.Create(item)
	}
}