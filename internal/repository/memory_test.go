package repository_test

import (
	"testing"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/repository"
)

func TestMemory_CreateAndGet(t *testing.T) {
	repo := repository.NewMemoryRepository()

	p, err := repo.Create(model.CreateProductInput{Name: "Notebook", Price: 3500, Stock: 5})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if p.ID == 0 {
		t.Fatal("expected non-zero ID")
	}

	got, err := repo.GetByID(p.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Notebook" {
		t.Errorf("expected %q, got %q", "Notebook", got.Name)
	}
}

func TestMemory_IDsIncrement(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p1, _ := repo.Create(model.CreateProductInput{Name: "A", Price: 1})
	p2, _ := repo.Create(model.CreateProductInput{Name: "B", Price: 2})
	if p2.ID <= p1.ID {
		t.Errorf("expected p2.ID > p1.ID, got %d <= %d", p2.ID, p1.ID)
	}
}

func TestMemory_GetNotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()
	_, err := repo.GetByID(99)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemory_UpdatePartial(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p, _ := repo.Create(model.CreateProductInput{Name: "Old", Price: 100, Stock: 10})

	newName := "New"
	updated, err := repo.Update(p.ID, model.UpdateProductInput{Name: &newName})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "New" {
		t.Errorf("expected %q, got %q", "New", updated.Name)
	}
	if updated.Price != 100 {
		t.Error("price should not have changed")
	}
	if updated.Stock != 10 {
		t.Error("stock should not have changed")
	}
}

func TestMemory_Delete(t *testing.T) {
	repo := repository.NewMemoryRepository()
	p, _ := repo.Create(model.CreateProductInput{Name: "X", Price: 1})

	if err := repo.Delete(p.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.Delete(p.ID); err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound on second delete, got %v", err)
	}
}

func TestMemory_ListEmpty(t *testing.T) {
	repo := repository.NewMemoryRepository()
	list, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("expected empty, got %d", len(list))
	}
}

func TestMemory_ConcurrentCreates(t *testing.T) {
	repo := repository.NewMemoryRepository()
	done := make(chan struct{})
	for i := 0; i < 50; i++ {
		go func() {
			repo.Create(model.CreateProductInput{Name: "X", Price: 1})
			done <- struct{}{}
		}()
	}
	for i := 0; i < 50; i++ {
		<-done
	}
	list, _ := repo.List()
	if len(list) != 50 {
		t.Errorf("expected 50 products after concurrent inserts, got %d", len(list))
	}
}
