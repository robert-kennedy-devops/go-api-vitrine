package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
)

// ErrNotFound é retornado quando o recurso não existe.
var ErrNotFound = errors.New("product not found")

// ProductRepository define o contrato de persistência.
// Permite trocar a implementação (memória → PostgreSQL) sem alterar service ou handler.
type ProductRepository interface {
	Create(input model.CreateProductInput) (model.Product, error)
	GetByID(id int) (model.Product, error)
	List() ([]model.Product, error)
	Update(id int, input model.UpdateProductInput) (model.Product, error)
	Delete(id int) error
}

// MemoryRepository implementa ProductRepository em memória.
// Usada em testes e como fallback sem banco configurado.
type MemoryRepository struct {
	mu       sync.RWMutex
	products map[int]model.Product
	nextID   int
}

// NewMemoryRepository cria um repositório em memória.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		products: make(map[int]model.Product),
		nextID:   1,
	}
}

func (r *MemoryRepository) Create(input model.CreateProductInput) (model.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	p := model.Product{
		ID:          r.nextID,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.products[r.nextID] = p
	r.nextID++
	return p, nil
}

func (r *MemoryRepository) GetByID(id int) (model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[id]
	if !ok {
		return model.Product{}, ErrNotFound
	}
	return p, nil
}

func (r *MemoryRepository) List() ([]model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]model.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}
	return list, nil
}

func (r *MemoryRepository) Update(id int, input model.UpdateProductInput) (model.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.products[id]
	if !ok {
		return model.Product{}, ErrNotFound
	}

	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Description != nil {
		p.Description = *input.Description
	}
	if input.Price != nil {
		p.Price = *input.Price
	}
	if input.Stock != nil {
		p.Stock = *input.Stock
	}
	p.UpdatedAt = time.Now().UTC()

	r.products[id] = p
	return p, nil
}

func (r *MemoryRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.products[id]; !ok {
		return ErrNotFound
	}
	delete(r.products, id)
	return nil
}
