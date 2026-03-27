package repository

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
)

// PostgresRepository implementa ProductRepository usando PostgreSQL.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository abre a conexão e valida o schema.
func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Create(input model.CreateProductInput) (model.Product, error) {
	const q = `
		INSERT INTO products (name, description, price, stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		RETURNING id, name, description, price, stock, created_at, updated_at`

	var p model.Product
	now := time.Now().UTC()
	err := r.db.QueryRow(q, input.Name, input.Description, input.Price, input.Stock, now).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *PostgresRepository) GetByID(id int) (model.Product, error) {
	const q = `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM products WHERE id = $1`

	var p model.Product
	err := r.db.QueryRow(q, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return model.Product{}, ErrNotFound
	}
	return p, err
}

func (r *PostgresRepository) List() ([]model.Product, error) {
	const q = `
		SELECT id, name, description, price, stock, created_at, updated_at
		FROM products ORDER BY id`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) Update(id int, input model.UpdateProductInput) (model.Product, error) {
	existing, err := r.GetByID(id)
	if err != nil {
		return model.Product{}, err
	}

	if input.Name != nil {
		existing.Name = *input.Name
	}
	if input.Description != nil {
		existing.Description = *input.Description
	}
	if input.Price != nil {
		existing.Price = *input.Price
	}
	if input.Stock != nil {
		existing.Stock = *input.Stock
	}

	const q = `
		UPDATE products
		SET name=$1, description=$2, price=$3, stock=$4, updated_at=$5
		WHERE id=$6
		RETURNING id, name, description, price, stock, created_at, updated_at`

	var p model.Product
	now := time.Now().UTC()
	err = r.db.QueryRow(q, existing.Name, existing.Description, existing.Price, existing.Stock, now, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *PostgresRepository) Delete(id int) error {
	const q = `DELETE FROM products WHERE id = $1`
	res, err := r.db.Exec(q, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
