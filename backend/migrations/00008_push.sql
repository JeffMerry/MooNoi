-- +goose Up
-- เครื่องที่เปิดรับแจ้งเตือน หนึ่งเครื่องเปิดได้หลายห้อง
CREATE TABLE push_subscriptions (
    room_id    BIGINT NOT NULL REFERENCES rooms (id),
    member_id  BIGINT NOT NULL REFERENCES members (id),
    endpoint   TEXT NOT NULL,
    p256dh     TEXT NOT NULL,
    auth       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (room_id, endpoint)
);

-- ค่าประจำเดือนไหนเตือนไปแล้ว กันเตือนซ้ำ
CREATE TABLE recurring_reminders (
    recurring_id BIGINT NOT NULL REFERENCES recurring_expenses (id),
    period       DATE NOT NULL,
    PRIMARY KEY (recurring_id, period)
);

-- +goose Down
DROP TABLE recurring_reminders;
DROP TABLE push_subscriptions;
