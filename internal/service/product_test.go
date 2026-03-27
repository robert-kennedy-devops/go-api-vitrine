package service_test

import (
	"testing"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/repository"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/service"
)

func newService() *service.ProductService {
	return service.NewProductService(repository.NewMemoryRepository())
}

// --- Create ---

func TestCreate_Success(t *testing.T) {
	svc := newService()
	p, err := svc.Create(model.CreateProductInput{
		Name:  "Teclado Mecânico",
		Price: 350.00,
		Stock: 10,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if p.Name != "Teclado Mecânico" {
		t.Errorf("expected name %q, got %q", "Teclado Mecânico", p.Name)
	}
}

func TestCreate_EmptyName(t *testing.T) {
	svc := newService()
	_, err := svc.Create(model.CreateProductInput{Price: 10})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestCreate_NegativePrice(t *testing.T) {
	svc := newService()
	_, err := svc.Create(model.CreateProductInput{Name: "X", Price: -1})
	if err == nil {
		t.Fatal("expected validation error for negative price")
	}
}

func TestCreate_NegativeStock(t *testing.T) {
	svc := newService()
	_, err := svc.Create(model.CreateProductInput{Name: "X", Price: 10, Stock: -5})
	if err == nil {
		t.Fatal("expected validation error for negative stock")
	}
}

// --- GetByID ---

func TestGetByID_Found(t *testing.T) {
	svc := newService()
	created, _ := svc.Create(model.CreateProductInput{Name: "Mouse", Price: 80})

	p, err := svc.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, p.ID)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	svc := newService()
	_, err := svc.GetByID(999)
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestGetByID_InvalidID(t *testing.T) {
	svc := newService()
	_, err := svc.GetByID(0)
	if err == nil {
		t.Fatal("expected error for id=0")
	}
	_, err = svc.GetByID(-1)
	if err == nil {
		t.Fatal("expected error for id=-1")
	}
}

// --- List ---

func TestList_Empty(t *testing.T) {
	svc := newService()
	products, err := svc.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 0 {
		t.Errorf("expected 0 products, got %d", len(products))
	}
}

func TestList_MultipleProducts(t *testing.T) {
	svc := newService()
	for i := 0; i < 3; i++ {
		svc.Create(model.CreateProductInput{Name: "P", Price: 1})
	}
	products, err := svc.List()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(products) != 3 {
		t.Errorf("expected 3 products, got %d", len(products))
	}
}

// --- Update ---

func TestUpdate_Name(t *testing.T) {
	svc := newService()
	p, _ := svc.Create(model.CreateProductInput{Name: "Original", Price: 100})

	newName := "Atualizado"
	updated, err := svc.Update(p.ID, model.UpdateProductInput{Name: &newName})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Name != newName {
		t.Errorf("expected name %q, got %q", newName, updated.Name)
	}
	if updated.Price != 100 {
		t.Error("price should be unchanged")
	}
}

func TestUpdate_NegativePrice(t *testing.T) {
	svc := newService()
	p, _ := svc.Create(model.CreateProductInput{Name: "X", Price: 50})

	neg := -10.0
	_, err := svc.Update(p.ID, model.UpdateProductInput{Price: &neg})
	if err == nil {
		t.Fatal("expected error for negative price")
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := newService()
	name := "X"
	_, err := svc.Update(999, model.UpdateProductInput{Name: &name})
	if err == nil {
		t.Fatal("expected not found error")
	}
}

// --- Delete ---

func TestDelete_Success(t *testing.T) {
	svc := newService()
	p, _ := svc.Create(model.CreateProductInput{Name: "X", Price: 10})

	if err := svc.Delete(p.ID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err := svc.GetByID(p.ID)
	if err == nil {
		t.Fatal("expected product to be deleted")
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := newService()
	err := svc.Delete(999)
	if err == nil {
		t.Fatal("expected not found error")
	}
}

func TestDelete_InvalidID(t *testing.T) {
	svc := newService()
	err := svc.Delete(0)
	if err == nil {
		t.Fatal("expected error for id=0")
	}
}
