package product

import (
	"context"
	"ecommerce/internal/db"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository interface {
	GetAllProducts(ctx context.Context, cursor int32, limit int32, name string, category string, minPrice int64, maxPrice int64) ([]db.GetAllProductsRow, error)
	GetProductSlug(ctx context.Context, slug string) (db.GetProductSlugRow, error)
	GetProductId(ctx context.Context, id int32) (db.GetProductIdRow, error)
	GetProductStock(ctx context.Context, tx pgx.Tx, id int32) (db.GetProductStockRow, error)
}

type RepositoryImpl struct {
	Q *db.Queries
}

func NewRepositoryImpl(q *db.Queries) Repository {
	return &RepositoryImpl{Q: q}
}

func (p *RepositoryImpl) GetAllProducts(ctx context.Context, cursor int32, limit int32, name string, category string, minPrice int64, maxPrice int64) ([]db.GetAllProductsRow, error) {
	arg := db.GetAllProductsParams{
		ID: cursor,
		Column2: pgtype.Text{
			String: name,
			Valid:  true,
		},
		Column3: pgtype.Text{
			String: category,
			Valid:  true,
		},
		Column4: minPrice,
		Column5: maxPrice,
		Limit:   limit,
	}

	return p.Q.GetAllProducts(ctx, arg)

}

func (p *RepositoryImpl) GetProductSlug(ctx context.Context, slug string) (db.GetProductSlugRow, error) {
	return p.Q.GetProductSlug(ctx, slug)
}

func (p *RepositoryImpl) GetProductId(ctx context.Context, id int32) (db.GetProductIdRow, error) {
	return p.Q.GetProductId(ctx, id)
}

func (p *RepositoryImpl) GetProductStock(ctx context.Context, tx pgx.Tx, id int32) (db.GetProductStockRow, error) {
	qtx := p.Q.WithTx(tx)
	data, err := qtx.GetProductStock(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return data, fmt.Errorf("product stock not found")
		}
		return data, fmt.Errorf("failed to get product stock: %w", err)
	}
	return data, nil
}
