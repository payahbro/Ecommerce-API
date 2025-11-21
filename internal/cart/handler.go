package cart

import (
	"context"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	"ecommerce/internal/product"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	CartRepository    Repository
	ProductRepository product.Repository
	DbPool            *pgxpool.Pool
}

func NewHandler(cartRepository Repository, productRepository product.Repository, dbPool *pgxpool.Pool) *Handler {
	return &Handler{
		CartRepository:    cartRepository,
		ProductRepository: productRepository,
		DbPool:            dbPool,
	}
}

func (p *Handler) AddItem(c *fiber.Ctx) error {
	// userId
	userId := c.Locals("user_id").(int)

	// request body
	body := new(domain.AddCartItem)
	if err := c.BodyParser(body); err != nil {
		return c.Status(400).JSON(domain.Info{MSG: "Invalid request"})
	}

	err := domain.Validate.Struct(body)
	if err != nil {
		return c.Status(400).JSON(domain.ValidateError{
			Message: "Input isn't valid",
			Error:   domain.FormatValidateError(err),
		})
	}

	ctx := context.Background()
	err = runInTx(ctx, p.DbPool, func(tx pgx.Tx) error {
		// stock product
		data, err := p.ProductRepository.GetProductStock(ctx, tx, int32(body.ProductId))
		if err != nil {
			return err
		}

		if body.Quantity > int(data.StockQuantity) {
			return fmt.Errorf("product stock quantity that you requested is greater than stock quantity")
		}

		// Get or create cart
		cartId, err := p.CartRepository.GetOrCreateCart(ctx, tx, int32(userId))
		if err != nil {
			return err
		}

		// Add product to cart
		err = p.CartRepository.AddProductToCart(ctx, tx, cartId, int32(body.ProductId), int32(body.Quantity), data.Price)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"Msg": "Added to Cart!"})
}

func (p *Handler) GetCartAllItem(c *fiber.Ctx) error {
	userId := c.Locals("user_id").(int)

	ctx := context.Background()
	data, err := p.CartRepository.GetAllItems(ctx, int32(userId))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	amount, err := p.CartRepository.TotalAmount(ctx, int32(userId))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	cartItems := make([]domain.CartItem, len(data))
	for i := 0; i < len(data); i++ {
		cartItems[i].Products.ID = data[i].ProductID
		cartItems[i].Products.Name = data[i].ProductName
		cartItems[i].Quantity = data[i].Quantity
		cartItems[i].UnitPrice = data[i].UnitPrice
		cartItems[i].TotalPrice = data[i].TotalPrice
	}

	carts := domain.Cart{
		CartId:      data[0].Cart,
		Items:       cartItems,
		TotalAmount: amount,
	}

	return c.JSON(carts)
}

func (p *Handler) UpdateItem(c *fiber.Ctx) error {
	userId := c.Locals("user_id").(int)

	productId, err := c.ParamsInt("productId")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	body := new(domain.UpdateCartItem)
	if err := c.BodyParser(body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := domain.Validate.Struct(body); err != nil {
		return c.Status(400).JSON(domain.ValidateError{
			Message: "Input isn't valid",
			Error:   domain.FormatValidateError(err),
		})
	}

	var cartItem db.UpdateCartItemRow
	ctx := context.Background()
	err = runInTx(ctx, p.DbPool, func(tx pgx.Tx) error {
		// get cart id
		cartId, err := p.CartRepository.GetOrCreateCart(ctx, tx, int32(userId))
		if err != nil {
			return err
		}
		// check stock
		stock, err := p.ProductRepository.GetProductStock(ctx, tx, int32(productId))
		if err != nil {
			return err
		}

		if body.Quantity > int(stock.StockQuantity) {
			return fmt.Errorf("product stock quantity that you requested is greater than stock quantity")
		}
		// update
		item, err := p.CartRepository.UpdateCartItem(ctx, tx, cartId, int32(productId), int32(body.Quantity))
		if err != nil {
			return err
		}

		cartItem = item

		return nil
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(cartItem)

}

func (p *Handler) DeleteItem(c *fiber.Ctx) error {
	userId := c.Locals("user_id").(int)

	productId, err := c.ParamsInt("productId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid productId"})
	}

	ctx := context.Background()
	err = runInTx(ctx, p.DbPool, func(tx pgx.Tx) error {
		cartId, err := p.CartRepository.GetOrCreateCart(ctx, tx, int32(userId))
		if err != nil {
			return err
		}

		err = p.CartRepository.DeleteCartItem(ctx, tx, cartId, int32(productId))
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"Msg": "Deleted item"})
}

func runInTx(ctx context.Context, dbPool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := dbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = fn(tx)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
