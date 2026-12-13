package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Item represents an inventory item stored in PostgreSQL.
type Item struct {
	ID    string  `json:"id" gorm:"type:uuid;primaryKey" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name  string  `json:"name" gorm:"type:varchar(255);not null" example:"Laptop"`
	Stock int     `json:"stock" gorm:"not null;default:0" example:"10"`
	Price float64 `json:"price" gorm:"not null" example:"999.99"`
}

// BeforeCreate assigns a UUID primary key if one was not provided.
func (i *Item) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.New().String()
	}
	return nil
}

// CreateItemRequest defines the JSON payload for creating a new inventory item.
type CreateItemRequest struct {
	Name  string   `json:"name" binding:"required" example:"Mechanical Keyboard"`
	Stock *int     `json:"stock" binding:"required,gte=0" example:"25"`
	Price *float64 `json:"price" binding:"required,gte=0" example:"129.99"`
}

// UpdateItemRequest defines the JSON payload for updating an existing inventory item.
type UpdateItemRequest struct {
	Name  *string  `json:"name" example:"Mechanical Keyboard Pro"`
	Stock *int     `json:"stock" binding:"omitempty,gte=0" example:"30"`
	Price *float64 `json:"price" binding:"omitempty,gte=0" example:"149.99"`
}

// PaginationMeta describes pagination details for list responses.
type PaginationMeta struct {
	Total      int64 `json:"total" example:"20"`
	Limit      int   `json:"limit" example:"10"`
	Offset     int   `json:"offset" example:"0"`
	Page       int   `json:"page" example:"1"`
	TotalPages int   `json:"total_pages" example:"2"`
}

// InventoryListResponse is the paginated response returned by GET /inventory.
type InventoryListResponse struct {
	Data       []Item         `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// ErrorResponse represents a JSON error payload.
type ErrorResponse struct {
	Error string `json:"error" example:"item not found"`
}

// DeleteResponse represents a JSON confirmation payload on deletion.
type DeleteResponse struct {
	Message string `json:"message" example:"Item deleted successfully"`
	ID      string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
}
