-- +goose Up
CREATE TABLE recurring_expenses (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id       BIGINT NOT NULL REFERENCES rooms (id),
    title         TEXT NOT NULL,
    amount_satang BIGINT CHECK (amount_satang > 0),
    payer_id      BIGINT NOT NULL REFERENCES members (id),
    day_of_month  INT NOT NULL CHECK (day_of_month BETWEEN 1 AND 31),
    active        BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE expenses (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id       BIGINT NOT NULL REFERENCES rooms (id),
    title         TEXT NOT NULL,
    amount_satang BIGINT NOT NULL CHECK (amount_satang > 0),
    payer_id      BIGINT NOT NULL REFERENCES members (id),
    created_by_id BIGINT NOT NULL REFERENCES members (id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ,
    recurring_id  BIGINT REFERENCES recurring_expenses (id),
    period        DATE,
    UNIQUE (recurring_id, period),
    CHECK ((recurring_id IS NULL) = (period IS NULL))
);

CREATE TABLE expense_shares (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    expense_id    BIGINT NOT NULL REFERENCES expenses (id),
    member_id     BIGINT NOT NULL REFERENCES members (id),
    amount_satang BIGINT NOT NULL CHECK (amount_satang >= 0),
    UNIQUE (expense_id, member_id)
);

CREATE TABLE settlements (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id       BIGINT NOT NULL REFERENCES rooms (id),
    from_id       BIGINT NOT NULL REFERENCES members (id),
    to_id         BIGINT NOT NULL REFERENCES members (id),
    amount_satang BIGINT NOT NULL CHECK (amount_satang > 0),
    status        TEXT NOT NULL DEFAULT 'PENDING'
                  CHECK (status IN ('PENDING', 'CONFIRMED', 'REJECTED')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ,
    CHECK (from_id <> to_id)
);

CREATE UNIQUE INDEX one_pending_per_pair
    ON settlements (LEAST(from_id, to_id), GREATEST(from_id, to_id))
    WHERE status = 'PENDING';

-- +goose Down
DROP TABLE settlements;
DROP TABLE expense_shares;
DROP TABLE expenses;
DROP TABLE recurring_expenses;