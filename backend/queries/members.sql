-- name: ListMembers :many
-- รวมคนที่ออกไปแล้ว ดูจาก removed_at
SELECT id, name, removed_at FROM members
WHERE room_id = @room_id
ORDER BY id;

-- name: CountActiveMembers :one
SELECT count(*) FROM members
WHERE room_id = @room_id AND id = ANY(@member_ids::bigint[]) AND removed_at IS NULL;

-- name: CreateMember :one
INSERT INTO members (room_id, name) VALUES (@room_id, @name) RETURNING id;

-- name: RenameMember :exec
UPDATE members SET name = @name WHERE id = @id AND room_id = @room_id;

-- name: SetMemberRemoved :exec
UPDATE members SET removed_at = CASE WHEN @removed::bool THEN now() END
WHERE id = @id AND room_id = @room_id;

-- name: ListRemovedInExpense :many
SELECT m.name FROM members m
JOIN expenses e ON e.id = @expense_id AND e.room_id = m.room_id
WHERE m.removed_at IS NOT NULL AND (
    m.id = e.payer_id
    OR EXISTS (SELECT 1 FROM expense_shares s WHERE s.expense_id = e.id AND s.member_id = m.id)
)
ORDER BY m.id;
