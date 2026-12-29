-- name: ListRecurring :many
SELECT id, title, amount_satang, payer_id, day_of_month, start_period
FROM recurring_expenses
WHERE room_id = @room_id AND active
ORDER BY id;

-- name: ListRecordedPeriods :many
-- รวมรายการที่ลบแล้วด้วย ลบแล้วจึงไม่ถูกสร้างใหม่ในเดือนเดิม
SELECT recurring_id, period FROM expenses
WHERE room_id = @room_id AND recurring_id IS NOT NULL;

-- name: CreateRecurring :one
INSERT INTO recurring_expenses (room_id, title, amount_satang, payer_id, day_of_month, start_period)
VALUES (@room_id, @title, sqlc.narg(amount_satang), @payer_id, @day_of_month, @start_period)
RETURNING id;

-- name: UpdateRecurring :execrows
UPDATE recurring_expenses
SET title = @title, amount_satang = sqlc.narg(amount_satang), payer_id = @payer_id, day_of_month = @day_of_month
WHERE id = @id AND room_id = @room_id AND active;

-- name: DeactivateRecurring :execrows
UPDATE recurring_expenses SET active = false
WHERE id = @id AND room_id = @room_id AND active;

-- name: CreateExpenseFromRecurring :one
INSERT INTO expenses (room_id, title, amount_satang, payer_id, created_by_id, recurring_id, period)
VALUES (@room_id, @title, @amount_satang, @payer_id, @created_by_id, @recurring_id, @period)
RETURNING id;
