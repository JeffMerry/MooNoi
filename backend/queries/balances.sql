-- name: ListExpenseShares :many
SELECT e.id AS expense_id, e.payer_id, s.member_id, s.amount_satang, s.participating
FROM expenses e
JOIN expense_shares s ON s.expense_id = e.id
WHERE e.room_id = @room_id AND e.deleted_at IS NULL
ORDER BY e.id, s.member_id;

-- name: ListSettlements :many
SELECT id, from_id, to_id, amount_satang, status, created_at
FROM settlements
WHERE room_id = @room_id
ORDER BY id;
