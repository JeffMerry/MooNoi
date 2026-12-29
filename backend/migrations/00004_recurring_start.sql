-- +goose Up
-- เดือนแรกที่เริ่มคิดค่าประจำ (เก็บเป็นวันที่ 1 ของเดือน)
ALTER TABLE recurring_expenses ADD COLUMN start_period DATE NOT NULL
    DEFAULT date_trunc('month', now() AT TIME ZONE 'Asia/Bangkok')::date;

-- +goose Down
ALTER TABLE recurring_expenses DROP COLUMN start_period;
