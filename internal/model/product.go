package model

import (
	"errors"
	"time"
)

// Product representa um produto no sistema.
type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductInput é o payload de criação de produto.
type CreateProductInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

// UpdateProductInput é o payload de atualização de produto.
type UpdateProductInput struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	Stock       *int     `json:"stock"`
}

// Validate valida os campos obrigatórios de criação.
func (i CreateProductInput) Validate() error {
	if i.Name == "" {
		return errors.New("name is required")
	}
	if i.Price < 0 {
		return errors.New("price must be non-negative")
	}
	if i.Stock < 0 {
		return errors.New("stock must be non-negative")
	}
	return nil
}
