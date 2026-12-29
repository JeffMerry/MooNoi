-- name: SavePushSubscription :exec
INSERT INTO push_subscriptions (room_id, member_id, endpoint, p256dh, auth)
VALUES (@room_id, @member_id, @endpoint, @p256dh, @auth)
ON CONFLICT (room_id, endpoint) DO UPDATE
SET member_id = excluded.member_id, p256dh = excluded.p256dh, auth = excluded.auth;

-- name: IsPushOn :one
SELECT EXISTS (
    SELECT 1 FROM push_subscriptions
    WHERE room_id = @room_id AND endpoint = @endpoint AND member_id = @member_id
);

-- name: CountPushSubscriptions :one
SELECT count(*) FROM push_subscriptions WHERE room_id = @room_id;

-- name: ListPushTargets :many
SELECT s.member_id, s.endpoint, s.p256dh, s.auth
FROM push_subscriptions s
JOIN members m ON m.id = s.member_id AND m.removed_at IS NULL
WHERE s.room_id = @room_id AND s.member_id = ANY(@member_ids::bigint[]);

-- name: DeletePushSubscription :exec
DELETE FROM push_subscriptions WHERE room_id = @room_id AND endpoint = @endpoint;

-- name: DeleteDeadEndpoint :exec
DELETE FROM push_subscriptions WHERE endpoint = @endpoint;

-- name: DeleteMemberPush :exec
DELETE FROM push_subscriptions WHERE member_id = @member_id;

-- name: DeleteRoomPush :exec
DELETE FROM push_subscriptions WHERE room_id = @room_id;

-- name: ListRoomsWithRecurring :many
SELECT DISTINCT room_id FROM recurring_expenses WHERE active ORDER BY room_id;

-- name: MarkReminded :execrows
INSERT INTO recurring_reminders (recurring_id, period) VALUES (@recurring_id, @period)
ON CONFLICT DO NOTHING;

-- name: ListRecurringShares :many
SELECT e.payer_id, s.member_id, s.amount_satang
FROM expenses e
JOIN expense_shares s ON s.expense_id = e.id
WHERE e.recurring_id = @recurring_id AND e.period = @period AND e.deleted_at IS NULL
ORDER BY s.member_id;
