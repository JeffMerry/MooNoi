-- +goose Up
-- คนจ่ายที่ไม่ได้ร่วมหารก็มีแถวส่วนหาร (รับเศษ) จึงต้องจำแยกว่าใครร่วมหารจริง
ALTER TABLE expense_shares ADD COLUMN participating BOOLEAN NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE expense_shares DROP COLUMN participating;
