CREATE TYPE transaction_type AS ENUM ('TOPUP', 'TRANSFER');
CREATE TYPE transaction_status AS ENUM ('SUCCESS', 'FAILED');

CREATE TABLE transactions (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type           transaction_type NOT NULL,
    status         transaction_status NOT NULL,
    from_wallet_id UUID NULL REFERENCES wallets(id),
    to_wallet_id   UUID NOT NULL REFERENCES wallets(id),
    amount         BIGINT NOT NULL CHECK (amount > 0),
    failure_reason VARCHAR(255) NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_from_wallet_id ON transactions(from_wallet_id);
CREATE INDEX idx_transactions_to_wallet_id ON transactions(to_wallet_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
