package product

import (
	"context"
	"database/sql"
	"ecommerce/internal/domain"
	"errors"
	"github.com/gofiber/fiber/v2"
	"log"
	"math"
)

type Handler struct {
	ProductRepository Repository
}

func NewHandler(productRepository Repository) *Handler {
	return &Handler{
		ProductRepository: productRepository,
	}
}

func (p *Handler) GetAllProducts(c *fiber.Ctx) error {
	// query parameter
	cursor := int32(c.QueryInt("cursor", 0))
	limit := int32(c.QueryInt("limit", 2))
	name := c.Query("search", "")
	category := c.Query("category", "")
	minPrice := int64(c.QueryInt("min", 0))
	maxPrice := int64(c.QueryInt("max", math.MaxInt64))

	// get product data
	ctx := context.Background()
	data, err := p.ProductRepository.GetAllProducts(ctx, cursor, limit+1, name, category, minPrice, maxPrice)
	if err != nil {
		log.Printf("[Load Product] error: %v", err)
		return c.Status(500).JSON("Failed to load products")
	}

	// pagination
	var nextCursor int32
	var hasNext bool

	if len(data) > int(limit) {
		data = data[:limit]
		hasNext = true
		nextCursor = data[len(data)-1].ID
	}

	pagination := domain.Pagination{
		NextCursor: nextCursor,
		HasNext:    hasNext,
	}

	// product
	products := make([]domain.Product, len(data))
	for i := 0; i < len(data); i++ {
		products[i].Name = data[i].Name
		products[i].ID = data[i].ID
		products[i].Description = data[i].Description.String
		products[i].Slug = data[i].Slug
		products[i].Price = data[i].Price
		products[i].StockQuantity = data[i].StockQuantity
		products[i].SKU = data[i].Sku
		products[i].Categories.ID = data[i].ID_2
		products[i].Categories.Name = data[i].Name_2
		products[i].Categories.Slug = data[i].Slug_2
		products[i].ImageURL = data[i].ImageUrl.String

	}

	// product list
	productList := domain.ProductList{
		Product:    products,
		Pagination: pagination,
	}

	return c.JSON(productList)
}

func (p *Handler) GetProductSlug(c *fiber.Ctx) error {
	// path parameter
	slug := c.Params("slug")

	// get product data
	ctx := context.Background()
	data, err := p.ProductRepository.GetProductSlug(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Product not found",
			})
		}

		log.Printf("[Load Product] error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load product",
		})
	}
	// product
	product := domain.Product{
		Name:          data.Name,
		ID:            data.ID,
		Description:   data.Description.String,
		Slug:          data.Slug,
		Price:         data.Price,
		StockQuantity: data.StockQuantity,
		SKU:           data.Sku,
		Categories: domain.Categories{
			ID:   data.ID_2,
			Name: data.Name_2,
			Slug: data.Slug_2,
		},
		ImageURL: data.ImageUrl.String,
	}

	return c.JSON(product)
}

func (p *Handler) GetProductId(c *fiber.Ctx) error {
	// path parameter
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(500).JSON("Error in parameter")
	}

	// get product data
	ctx := context.Background()
	data, err := p.ProductRepository.GetProductId(ctx, int32(id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Product not found",
			})
		}

		log.Printf("[Load Product] error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load product",
		})
	}

	// product
	product := domain.Product{
		Name:          data.Name,
		ID:            data.ID,
		Description:   data.Description.String,
		Slug:          data.Slug,
		Price:         data.Price,
		StockQuantity: data.StockQuantity,
		SKU:           data.Sku,
		Categories: domain.Categories{
			ID:   data.ID_2,
			Name: data.Name_2,
			Slug: data.Slug_2,
		},
		ImageURL: data.ImageUrl.String,
	}

	return c.JSON(product)

}
