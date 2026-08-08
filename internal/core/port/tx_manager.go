package port

import "context"

// TxManager implements the Unit-of-Work pattern: it opens a single DB transaction,
// makes it available to repositories via ctx, and commits/rolls back based on fn's
// returned error. Services depend only on this interface, never on a concrete driver.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
