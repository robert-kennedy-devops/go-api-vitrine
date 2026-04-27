package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/robert-kennedy-devops/go-api-vitrine/internal/middleware"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/model"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/repository"
	"github.com/robert-kennedy-devops/go-api-vitrine/internal/service"
)

// ProductHandler expõe os endpoints HTTP de produtos.
type ProductHandler struct {
	svc *service.ProductService
}

// NewProductHandler cria o handler com o serviço injetado.
func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// RegisterRoutes registra as rotas no grupo fornecido.
// Read operations (GET) are public; write operations (POST, PATCH, DELETE)
// require API key authentication.
func (h *ProductHandler) RegisterRoutes(g *echo.Group) {
	auth := middleware.APIKeyAuth()

	// Public read operations
	g.GET("", h.List)
	g.GET("/:id", h.GetByID)

	// Protected write operations
	g.POST("", h.Create, auth)
	g.PATCH("/:id", h.Update, auth)
	g.DELETE("/:id", h.Delete, auth)
}

// List godoc
// @Summary     Lista todos os produtos
// @Tags        products
// @Produce     json
// @Success     200 {array}  model.Product
// @Router      /products [get]
func (h *ProductHandler) List(c echo.Context) error {
	products, err := h.svc.List()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if products == nil {
		products = []model.Product{}
	}
	return c.JSON(http.StatusOK, products)
}

// Create godoc
// @Summary     Cria um produto
// @Tags        products
// @Accept      json
// @Produce     json
// @Param       body body     model.CreateProductInput true "Dados do produto"
// @Success     201  {object} model.Product
// @Failure     400  {object} map[string]string
// @Router      /products [post]
func (h *ProductHandler) Create(c echo.Context) error {
	var input model.CreateProductInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	product, err := h.svc.Create(input)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, product)
}

// GetByID godoc
// @Summary     Busca produto por ID
// @Tags        products
// @Produce     json
// @Param       id  path     int true "ID do produto"
// @Success     200 {object} model.Product
// @Failure     404 {object} map[string]string
// @Router      /products/{id} [get]
func (h *ProductHandler) GetByID(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a positive integer")
	}
	product, err := h.svc.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, product)
}

// Update godoc
// @Summary     Atualiza campos de um produto (PATCH parcial)
// @Tags        products
// @Accept      json
// @Produce     json
// @Param       id   path     int                      true "ID do produto"
// @Param       body body     model.UpdateProductInput true "Campos a atualizar"
// @Success     200  {object} model.Product
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Router      /products/{id} [patch]
func (h *ProductHandler) Update(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a positive integer")
	}
	var input model.UpdateProductInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	product, err := h.svc.Update(id, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, product)
}

// Delete godoc
// @Summary     Remove um produto
// @Tags        products
// @Param       id  path int true "ID do produto"
// @Success     204
// @Failure     404 {object} map[string]string
// @Router      /products/{id} [delete]
func (h *ProductHandler) Delete(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "id must be a positive integer")
	}
	if err := h.svc.Delete(id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "product not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

func parseID(c echo.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
