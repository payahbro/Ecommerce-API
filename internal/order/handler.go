package order

import (
	"context"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	OrderRepository Repository
	DbPool          *pgxpool.Pool
}

func NewHandler(orderRepository Repository, dbPool *pgxpool.Pool) *Handler {
	return &Handler{
		OrderRepository: orderRepository,
		DbPool:          dbPool,
	}
}

func (h *Handler) Checkout(c *fiber.Ctx) error {
	// 1
	userId := c.Locals("user_id").(int)

	body := new(domain.Checkout)
	if err := c.BodyParser(body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"Msg": err.Error()})
	}

	err := domain.Validate.Struct(body)
	if err != nil {
		return c.Status(400).JSON(domain.ValidateError{
			Message: "Input isn't valid",
			Error:   domain.FormatValidateError(err),
		})
	}

	// 2
	checkoutResponse := new(domain.CheckoutResponse)
	ctx := context.Background()
	err = runInTx(ctx, h.DbPool, func(tx pgx.Tx) error {
		// 3
		items, err := h.OrderRepository.GetCartItem(ctx, tx, int32(userId))
		if err != nil {
			return err
		}

		// 4
		var totalAmount int64
		for i := 0; i < len(items); i++ {
			product, err := h.OrderRepository.GetProductForUpdate(ctx, tx, items[i].ProductID)
			if err != nil {
				return err
			}

			if product.StockQuantity < items[i].Quantity {
				return fmt.Errorf("insufficient stock for product ‘%s’, remaining stock: %d", product.Name, product.StockQuantity)
			}

			// 5
			totalAmount += items[i].UnitPrice * int64(items[i].Quantity)

		}

		// 6
		orderNumber := fmt.Sprintf("ORD-%s-%d-%d", time.Now().Format("20060102"), userId, time.Now().Unix())
		order, err := h.OrderRepository.CreateOrder(ctx, tx, db.CreateOrderParams{
			UserID:          int32(userId),
			OrderNumber:     orderNumber,
			TotalAmount:     totalAmount,
			ShippingAddress: body.ShippingAddress,
		})
		if err != nil {
			return err
		}

		// 7
		for i := 0; i < len(items); i++ {
			_, err := h.OrderRepository.CreateOrderItem(ctx, tx, db.CreateOrderItemParams{
				OrderID:     order.ID,
				ProductID:   items[i].ProductID,
				ProductName: items[i].ProductName,
				Quantity:    items[i].Quantity,
				UnitPrice:   items[i].UnitPrice,
				TotalPrice:  items[i].UnitPrice * int64(items[i].Quantity),
			})
			if err != nil {
				return err
			}

			err = h.OrderRepository.UpdateProductStock(ctx, tx, db.UpdateProductStockParams{
				StockQuantity: items[i].Quantity,
				ID:            items[i].ProductID,
			})
			if err != nil {
				return err
			}
		}

		// 8
		err = h.OrderRepository.ClearCartItem(ctx, tx, items[0].CartID)
		if err != nil {
			return err
		}

		checkoutResponse.OrderID = order.ID
		checkoutResponse.OrderNumber = orderNumber
		checkoutResponse.Status = "ok"
		checkoutResponse.TotalAmount = totalAmount
		checkoutResponse.ShippingAddress = body.ShippingAddress
		checkoutResponse.CreatedAt = timestampToTime(order.CreatedAt)

		// 9
		return nil
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"Msg": err.Error()})
	}

	// 10
	return c.Status(fiber.StatusOK).JSON(checkoutResponse)
}

func (h *Handler) GetOrder(c *fiber.Ctx) error {
	// 1
	userId := c.Locals("user_id").(int)

	// 2
	order, err := h.OrderRepository.GetOrder(c.Context(), int32(userId))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"Msg": err.Error()})
	}

	// 3
	orderResponse := make([]domain.OrderResponse, len(order))
	for i := 0; i < len(order); i++ {
		orderResponse[i].ID = order[i].ID
		orderResponse[i].OrderNumber = order[i].OrderNumber
		orderResponse[i].ShippingAddress = order[i].ShippingAddress
		if order[i].Status.Valid {
			orderResponse[i].Status = string(order[i].Status.OrderStatus)
		} else {
			orderResponse[i].Status = "pending"
		}
		orderResponse[i].TotalAmount = order[i].TotalAmount
		orderResponse[i].CreatedAt = timestampToTime(order[i].CreatedAt)
	}

	// 4
	return c.Status(fiber.StatusOK).JSON(orderResponse)

}

func (h *Handler) GetOrderById(c *fiber.Ctx) error {
	// 1
	userId := c.Locals("user_id").(int)

	// 2
	orderId, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"Msg": err.Error()})
	}

	// 3
	orderItem, err := h.OrderRepository.GetOrderById(c.Context(), int32(userId), int32(orderId))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"Msg": err.Error()})
	}

	// 4
	orderDetail := new(domain.OrderDetailResponse)
	orderDetail.ID = orderItem[0].ID
	orderDetail.OrderNumber = orderItem[0].OrderNumber
	if orderItem[0].Status.Valid {
		orderDetail.Status = string(orderItem[0].Status.OrderStatus)
	} else {
		orderDetail.Status = "pending"
	}
	orderDetail.TotalAmount = orderItem[0].TotalAmount
	orderDetail.Notes = orderItem[0].Notes.String
	orderDetail.Items = make([]domain.ItemResponse, len(orderItem))
	orderDetail.CreatedAt = timestampToTime(orderItem[0].CreatedAt)

	for i := 0; i < len(orderItem); i++ {
		orderDetail.Items[i].ProductID = orderItem[i].ProductID
		orderDetail.Items[i].ProductName = orderItem[i].ProductName
		orderDetail.Items[i].Quantity = orderItem[i].Quantity
		orderDetail.Items[i].UnitPrice = orderItem[i].UnitPrice
		orderDetail.Items[i].TotalPrice = orderItem[i].TotalPrice
	}

	return c.Status(fiber.StatusOK).JSON(orderDetail)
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

func timestampToTime(ts pgtype.Timestamp) time.Time {
	if ts.Valid {
		return ts.Time
	}
	return time.Time{} // or return an error
}
