-- name: LockRoom :one
SELECT id FROM rooms WHERE id = @id FOR UPDATE;

-- name: CreateSettlement :one
INSERT INTO settlements (room_id, from_id, to_id, amount_satang)
VALUES (@room_id, @from_id, @to_id, @amount_satang)
RETURNING id;

-- name: DecideSettlement :one
UPDATE settlements
SET status = @status, decided_at = now()
WHERE id = @id AND room_id = @room_id AND to_id = @to_id AND status = 'PENDING'
RETURNING from_id, amount_satang;

-- name: LinkSettlementExpenses :exec
INSERT INTO settlement_expenses (settlement_id, expense_id)
SELECT @settlement_id, unnest(@expense_ids::bigint[]);
