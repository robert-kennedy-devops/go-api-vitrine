package main

import (
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/handler"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/repository"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/service"
)

func main() {
	// Repositório: usa PostgreSQL se DATABASE_URL estiver definido,
	// caso contrário usa memória (útil para desenvolvimento local).
	var repo repository.ProductRepository
	dsn := os.Getenv("DATABASE_URL")
	if dsn != "" {
		pgRepo, err := repository.NewPostgresRepository(dsn)
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
		repo = pgRepo
		log.Println("storage: PostgreSQL")
	} else {
		repo = repository.NewMemoryRepository()
		log.Println("storage: in-memory (set DATABASE_URL to use PostgreSQL)")
	}

	svc := service.NewProductService(repo)
	h := handler.NewProductHandler(svc)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Rotas de produtos
	products := e.Group("/products")
	h.RegisterRoutes(products)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server listening on :%s", port)
	log.Fatal(e.Start(":" + port))
}
