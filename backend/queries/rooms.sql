-- name: GetRoom :one
SELECT id, name, invite_code FROM rooms WHERE id = @id;

-- name: GetRoomByInviteCode :one
SELECT id, name, secret_token FROM rooms WHERE invite_code = @invite_code;

-- name: CreateRoom :one
INSERT INTO rooms (name, secret_token, invite_code)
VALUES (@name, @secret_token, @invite_code)
RETURNING id;

-- name: RenameRoom :exec
UPDATE rooms SET name = @name WHERE id = @id;

-- name: ChangeRoomCode :execrows
-- เช็ก token เดิมด้วย ถ้าสองเครื่องกดเปลี่ยนพร้อมกันจะสำเร็จเครื่องเดียว
UPDATE rooms SET secret_token = @new_token, invite_code = @invite_code
WHERE id = @id AND secret_token = @old_token;
