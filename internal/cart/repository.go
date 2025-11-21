package cart

import (
	"context"
	"database/sql"
	"ecommerce/internal/db"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	GetOrCreateCart(ctx context.Context, tx pgx.Tx, userId int32) (int32, error)
	AddProductToCart(ctx context.Context, tx pgx.Tx, cartId int32, productId int32, qty int32, price int64) error
	GetAllItems(ctx context.Context, userId int32) ([]db.GetCartAllItemsRow, error)
	TotalAmount(ctx context.Context, userId int32) (int64, error)
	UpdateCartItem(ctx context.Context, tx pgx.Tx, cartId int32, productId int32, quantity int32) (db.UpdateCartItemRow, error)
	DeleteCartItem(ctx context.Context, tx pgx.Tx, cartId int32, productId int32) error
}

type RepositoryImpl struct {
	Q *db.Queries
}

func NewRepositoryImpl(q *db.Queries) Repository {
	return &RepositoryImpl{
		Q: q,
	}
}

func (r *RepositoryImpl) GetOrCreateCart(ctx context.Context, tx pgx.Tx, userId int32) (int32, error) {
	qtx := r.Q.WithTx(tx)
	cartId, err := qtx.GetCart(ctx, userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			cartId, err = qtx.InsertCart(ctx, userId)
			if err != nil {
				return -1, fmt.Errorf("failed to create cart: %w", err)
			}
		} else {
			log.Printf("failed to insert cart: %v", err)
			return -1, fmt.Errorf("failed to get cart: %w", err)
		}
	}
	return cartId, nil
}

func (r *RepositoryImpl) AddProductToCart(ctx context.Context, tx pgx.Tx, cartId int32, productId int32, qty int32, price int64) error {
	qtx := r.Q.WithTx(tx)
	cartItemId, err := qtx.GetCartItem(ctx, db.GetCartItemParams{
		ProductID: productId,
		CartID:    cartId,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = qtx.InsertProductCart(ctx, db.InsertProductCartParams{
				ProductID: productId,
				CartID:    cartId,
				Quantity:  qty,
				UnitPrice: price,
			})
			if err != nil {
				return fmt.Errorf("failed to add product to cart: %w", err)
			}
			return nil
		} else {
			return fmt.Errorf("failed to get cart item: %w", err)
		}

	}

	err = qtx.UpdateProductCart(ctx, db.UpdateProductCartParams{
		Quantity: qty,
		ID:       cartItemId,
	})
	if err != nil {
		return fmt.Errorf("failed to update product to existing cart: %w", err)
	}

	return nil

}

func (r *RepositoryImpl) GetAllItems(ctx context.Context, userId int32) ([]db.GetCartAllItemsRow, error) {
	data, err := r.Q.GetCartAllItems(ctx, userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return data, fmt.Errorf("users doesnt have a cart yet")
		}
		return data, fmt.Errorf("failed to get items: %w", err)
	}

	return data, nil
}

func (r *RepositoryImpl) TotalAmount(ctx context.Context, userId int32) (int64, error) {
	amount, err := r.Q.TotalAmount(ctx, userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return amount, fmt.Errorf("users doesnt have a cart yet")
		}
		return amount, fmt.Errorf("failed to get cart amount: %w", err)
	}
	return amount, nil
}

func (r *RepositoryImpl) UpdateCartItem(ctx context.Context, tx pgx.Tx, cartId int32, productId int32, quantity int32) (db.UpdateCartItemRow, error) {
	qtx := r.Q.WithTx(tx)
	cartItem, err := qtx.UpdateCartItem(ctx, db.UpdateCartItemParams{
		Quantity:  quantity,
		ProductID: productId,
		CartID:    cartId,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.UpdateCartItemRow{}, fmt.Errorf("product not found")
		}
		return db.UpdateCartItemRow{}, fmt.Errorf("failed to update item: %w", err)

	}

	return cartItem, nil
}

func (r *RepositoryImpl) DeleteCartItem(ctx context.Context, tx pgx.Tx, cartId int32, productId int32) error {
	qtx := r.Q.WithTx(tx)
	err := qtx.DeleteCartItem(ctx, db.DeleteCartItemParams{
		CartID:    cartId,
		ProductID: productId,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("product not found")
		}
		return fmt.Errorf("failed to delete item: %w", err)
	}

	return nil
}
