-- +goose Up
-- รหัสเชิญ 8 ตัว ไม่มี 0 O 1 I L ที่อ่านสับสน
ALTER TABLE rooms ADD COLUMN invite_code TEXT;
UPDATE rooms SET invite_code = (
    SELECT string_agg(substr('23456789ABCDEFGHJKMNPQRSTUVWXYZ', 1 + floor(random() * 31)::int, 1), '')
    FROM generate_series(1, 8)
    WHERE rooms.id IS NOT NULL
);
ALTER TABLE rooms ALTER COLUMN invite_code SET NOT NULL;
ALTER TABLE rooms ADD CONSTRAINT rooms_invite_code_key UNIQUE (invite_code);
ALTER TABLE rooms ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE rooms DROP COLUMN created_at;
ALTER TABLE rooms DROP COLUMN invite_code;
