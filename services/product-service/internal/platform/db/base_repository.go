package db

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	dberrors "github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxManager interface {
	ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error
}

var _ TxManager = (*Repository)(nil)

type Repository struct {
	pool *pgxpool.Pool
}

type RepositoryDeps struct {
	Pool *pgxpool.Pool
}

func NewRepository(deps RepositoryDeps) *Repository {
	return &Repository{
		pool: deps.Pool,
	}
}

func (r *Repository) ExecTx(ctx context.Context, fn func(q sqlc.Querier) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return dberrors.HandleDBError(err)
	}
	defer tx.Rollback(ctx)

	if err := fn(sqlc.New(tx)); err != nil {
		return dberrors.HandleDBError(err)
	}
	return dberrors.HandleDBError(tx.Commit(ctx))
}
