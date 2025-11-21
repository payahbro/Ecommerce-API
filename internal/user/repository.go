package user

import (
	"context"
	"ecommerce/internal/db"
)

type Repository interface {
	RegisterUser(ctx context.Context, param db.RegisterUserParams) error
	LoginUser(ctx context.Context, param string) (db.LoginUserRow, error)
	GetUser(ctx context.Context, param int32) (db.GetUserRow, error)
}

type RepositoryImpl struct {
	Q *db.Queries
}

func NewRepositoryImpl(q *db.Queries) Repository {
	return &RepositoryImpl{Q: q}
}

func (p *RepositoryImpl) RegisterUser(ctx context.Context, param db.RegisterUserParams) error {

	return p.Q.RegisterUser(ctx, param)

}

func (p *RepositoryImpl) LoginUser(ctx context.Context, param string) (db.LoginUserRow, error) {
	return p.Q.LoginUser(ctx, param)
}

func (p *RepositoryImpl) GetUser(ctx context.Context, param int32) (db.GetUserRow, error) {
	return p.Q.GetUser(ctx, param)
}
