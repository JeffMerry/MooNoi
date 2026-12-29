-- +goose Up
INSERT INTO rooms (name, secret_token, invite_code)
VALUES ('หอหมูน้อย', 'dev-token', 'DEVDEV22')
ON CONFLICT (secret_token) DO UPDATE SET invite_code = 'DEVDEV22';

INSERT INTO members (room_id, name)
SELECT r.id, m.name
FROM rooms r
CROSS JOIN (VALUES ('เอ'), ('บี'), ('ซี')) AS m (name)
WHERE r.secret_token = 'dev-token'
ON CONFLICT (room_id, name) DO NOTHING;