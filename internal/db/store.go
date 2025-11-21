package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Q      *Queries
	DbPool *pgxpool.Pool
}

func NewStore(q *Queries, dbPool *pgxpool.Pool) *Store {
	return &Store{
		Q:      q,
		DbPool: dbPool,
	}
}

func (s *Store) ExecTx(ctx context.Context, fn func(qtx *Queries) error) error {
	tx, err := s.DbPool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := s.Q.WithTx(tx)

	err = fn(qtx)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
