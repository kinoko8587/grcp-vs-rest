package app

import "time"

// Item represents a product/item in the system
type Item struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ItemRepository defines the interface for item storage operations
type ItemRepository interface {
	Create(item *Item) error
	GetByID(id string) (*Item, error)
	Update(item *Item) error
	Delete(id string) error
	List(page, pageSize int) ([]*Item, int, error) // returns items, total count, error
}