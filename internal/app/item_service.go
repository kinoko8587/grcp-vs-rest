package app

import (
	"context"
	"errors"
)

// ItemService handles item CRUD operations (transport-agnostic)
type ItemService struct {
	repo ItemRepository
}

func NewItemService(repo ItemRepository) *ItemService {
	return &ItemService{
		repo: repo,
	}
}

// CreateItem creates a new item
func (s *ItemService) CreateItem(ctx context.Context, name, description string, price float64) (*Item, error) {
	if name == "" {
		return nil, errors.New("item name is required")
	}
	if price < 0 {
		return nil, errors.New("price cannot be negative")
	}

	item := &Item{
		Name:        name,
		Description: description,
		Price:       price,
	}

	if err := s.repo.Create(item); err != nil {
		return nil, err
	}

	return item, nil
}

// GetItem retrieves an item by ID
func (s *ItemService) GetItem(ctx context.Context, id string) (*Item, error) {
	if id == "" {
		return nil, errors.New("item ID is required")
	}

	return s.repo.GetByID(id)
}

// UpdateItem updates an existing item
func (s *ItemService) UpdateItem(ctx context.Context, id, name, description string, price float64) (*Item, error) {
	if id == "" {
		return nil, errors.New("item ID is required")
	}
	if name == "" {
		return nil, errors.New("item name is required")
	}
	if price < 0 {
		return nil, errors.New("price cannot be negative")
	}

	// Get existing item to preserve created_at
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	item := &Item{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		CreatedAt:   existing.CreatedAt,
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}

	return item, nil
}

// DeleteItem removes an item
func (s *ItemService) DeleteItem(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("item ID is required")
	}

	return s.repo.Delete(id)
}

// ListItems returns a paginated list of items
func (s *ItemService) ListItems(ctx context.Context, page, pageSize int) ([]*Item, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // Maximum page size
	}

	return s.repo.List(page, pageSize)
}