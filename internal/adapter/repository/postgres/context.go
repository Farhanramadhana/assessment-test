package postgres

import (
	"context"

	"github.com/ovinsyah/ewallet/internal/adapter/repository/postgres/sqlc"
)

type txKey struct{}

// queriesFromContext returns the tx-scoped Queries stored by TxManager.WithinTx,
// falling back to the pool-scoped Queries when no transaction is active. This lets
// repositories work transparently both inside and outside a transaction without
// depending on pgx.Tx directly.
func queriesFromContext(ctx context.Context, pool *sqlc.Queries) *sqlc.Queries {
	if q, ok := ctx.Value(txKey{}).(*sqlc.Queries); ok {
		return q
	}
	return pool
}
