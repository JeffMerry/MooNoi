-- +goose Up
-- คนที่ออกจากห้องยังอยู่ในตาราง ประวัติเก่าจึงยังมีชื่อ
ALTER TABLE members ADD COLUMN removed_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE members DROP COLUMN removed_at;
