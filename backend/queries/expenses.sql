-- name: CreateExpense :one
INSERT INTO expenses (room_id, title, amount_satang, payer_id, created_by_id)
VALUES (@room_id, @title, @amount_satang, @payer_id, @created_by_id)
RETURNING id;

-- name: CreateExpenseShare :exec
INSERT INTO expense_shares (expense_id, member_id, amount_satang, participating)
VALUES (@expense_id, @member_id, @amount_satang, @participating);

-- name: ListExpenses :many
SELECT id, title, amount_satang, payer_id, created_at
FROM expenses
WHERE room_id = @room_id AND deleted_at IS NULL
ORDER BY id;

-- name: UpdateExpense :execrows
UPDATE expenses
SET title = @title, amount_satang = @amount_satang, payer_id = @payer_id
WHERE id = @id AND room_id = @room_id AND deleted_at IS NULL;

-- name: DeleteExpenseShares :exec
DELETE FROM expense_shares WHERE expense_id = @expense_id;

-- name: SoftDeleteExpense :execrows
UPDATE expenses SET deleted_at = now()
WHERE id = @id AND room_id = @room_id AND deleted_at IS NULL;
