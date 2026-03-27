package service

import (
	"fmt"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/repository"
)

// ProductService contém as regras de negócio.
// Depende da interface, não da implementação concreta — facilita testes com mock.
type ProductService struct {
	repo repository.ProductRepository
}

// NewProductService cria um serviço com o repositório injetado.
func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// Create valida e cria um produto.
func (s *ProductService) Create(input model.CreateProductInput) (model.Product, error) {
	if err := input.Validate(); err != nil {
		return model.Product{}, fmt.Errorf("validation error: %w", err)
	}
	return s.repo.Create(input)
}

// GetByID busca um produto por ID.
func (s *ProductService) GetByID(id int) (model.Product, error) {
	if id <= 0 {
		return model.Product{}, fmt.Errorf("invalid id: %d", id)
	}
	return s.repo.GetByID(id)
}

// List retorna todos os produtos.
func (s *ProductService) List() ([]model.Product, error) {
	return s.repo.List()
}

// Update aplica atualizações parciais (PATCH).
func (s *ProductService) Update(id int, input model.UpdateProductInput) (model.Product, error) {
	if id <= 0 {
		return model.Product{}, fmt.Errorf("invalid id: %d", id)
	}
	if input.Price != nil && *input.Price < 0 {
		return model.Product{}, fmt.Errorf("price must be non-negative")
	}
	if input.Stock != nil && *input.Stock < 0 {
		return model.Product{}, fmt.Errorf("stock must be non-negative")
	}
	return s.repo.Update(id, input)
}

// Delete remove um produto por ID.
func (s *ProductService) Delete(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid id: %d", id)
	}
	return s.repo.Delete(id)
}
