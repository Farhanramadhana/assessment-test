package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ovinsyah/ewallet/internal/adapter/repository/postgres/sqlc"
)

// TxManager implements port.TxManager on top of a pgx connection pool.
type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx) // no-op once committed
	}()

	txCtx := context.WithValue(ctx, txKey{}, sqlc.New(tx))

	if err := fn(txCtx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
