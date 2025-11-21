package order

import (
	"context"
	"ecommerce/internal/db"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	GetCartItem(ctx context.Context, tx pgx.Tx, userId int32) ([]db.GetCartItemByUserIdForOrderRow, error)
	GetProductForUpdate(ctx context.Context, tx pgx.Tx, productId int32) (db.GetProductForUpdateRow, error)
	CreateOrder(ctx context.Context, tx pgx.Tx, params db.CreateOrderParams) (db.CreateOrderRow, error)
	CreateOrderItem(ctx context.Context, tx pgx.Tx, params db.CreateOrderItemParams) (int32, error)
	UpdateProductStock(ctx context.Context, tx pgx.Tx, params db.UpdateProductStockParams) error
	ClearCartItem(ctx context.Context, tx pgx.Tx, cartId int32) error
	GetOrder(ctx context.Context, userId int32) ([]db.GetOrderRow, error)
	GetOrderById(ctx context.Context, userId int32, orderId int32) ([]db.GetOrderDetailsRow, error)
}

type RepositoryImpl struct {
	Q *db.Queries
}

func NewRepositoryImpl(q *db.Queries) Repository {
	return &RepositoryImpl{
		Q: q,
	}
}

func (r *RepositoryImpl) GetCartItem(ctx context.Context, tx pgx.Tx, userId int32) ([]db.GetCartItemByUserIdForOrderRow, error) {
	qtx := r.Q.WithTx(tx)
	data, err := qtx.GetCartItemByUserIdForOrder(ctx, userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []db.GetCartItemByUserIdForOrderRow{}, fmt.Errorf("your cart is empty: %w", err)
		}
		return []db.GetCartItemByUserIdForOrderRow{}, fmt.Errorf("failed to get cartItem by userId: %w", err)
	}
	return data, nil
}

func (r *RepositoryImpl) GetProductForUpdate(ctx context.Context, tx pgx.Tx, productId int32) (db.GetProductForUpdateRow, error) {
	qtx := r.Q.WithTx(tx)
	data, err := qtx.GetProductForUpdate(ctx, productId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.GetProductForUpdateRow{}, fmt.Errorf("product not found: %w", err)
		}
		return db.GetProductForUpdateRow{}, fmt.Errorf("failed to get product: %w", err)
	}
	return data, nil
}

func (r *RepositoryImpl) CreateOrder(ctx context.Context, tx pgx.Tx, params db.CreateOrderParams) (db.CreateOrderRow, error) {
	qtx := r.Q.WithTx(tx)
	data, err := qtx.CreateOrder(ctx, params)
	if err != nil {
		return db.CreateOrderRow{}, fmt.Errorf("failed to create order: %w", err)
	}
	return data, nil
}

func (r *RepositoryImpl) CreateOrderItem(ctx context.Context, tx pgx.Tx, params db.CreateOrderItemParams) (int32, error) {
	qtx := r.Q.WithTx(tx)
	data, err := qtx.CreateOrderItem(ctx, params)
	if err != nil {
		fmt.Printf("CreateOrderItem error: %+v\n", err)
		return int32(-1), fmt.Errorf("failed to create orderItem: %w", err)
	}
	return data, nil
}

func (r *RepositoryImpl) UpdateProductStock(ctx context.Context, tx pgx.Tx, params db.UpdateProductStockParams) error {
	qtx := r.Q.WithTx(tx)
	err := qtx.UpdateProductStock(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to update product stock: %w", err)
	}
	return nil
}

func (r *RepositoryImpl) ClearCartItem(ctx context.Context, tx pgx.Tx, cartId int32) error {
	qtx := r.Q.WithTx(tx)
	err := qtx.ClearCartItem(ctx, cartId)
	if err != nil {
		return fmt.Errorf("failed to clear cart item: %w", err)
	}

	return nil
}

func (r *RepositoryImpl) GetOrder(ctx context.Context, userId int32) ([]db.GetOrderRow, error) {
	data, err := r.Q.GetOrder(ctx, userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []db.GetOrderRow{}, fmt.Errorf("order not found: %w", err)
		}
		return []db.GetOrderRow{}, fmt.Errorf("failed to get order: %w", err)
	}
	return data, nil
}

func (r *RepositoryImpl) GetOrderById(ctx context.Context, userId int32, orderId int32) ([]db.GetOrderDetailsRow, error) {
	data, err := r.Q.GetOrderDetails(ctx, db.GetOrderDetailsParams{
		ID:     orderId,
		UserID: userId,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []db.GetOrderDetailsRow{}, fmt.Errorf("order not found: %w", err)
		}
		return []db.GetOrderDetailsRow{}, fmt.Errorf("failed to get order: %w", err)
	}

	return data, nil
}
