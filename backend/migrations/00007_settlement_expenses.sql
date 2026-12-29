-- +goose Up
-- การโอนครั้งหนึ่งจ่ายรายการไหนไปบ้าง ใช้ตอนจ่ายแยกทีละรายการ
CREATE TABLE settlement_expenses (
    settlement_id BIGINT NOT NULL REFERENCES settlements (id),
    expense_id    BIGINT NOT NULL REFERENCES expenses (id),
    PRIMARY KEY (settlement_id, expense_id)
);

-- การโอนก่อนหน้านี้จ่ายเต็มยอดเสมอ จึงถือว่าจ่ายทุกรายการของคู่นั้นที่มีอยู่ก่อนแล้ว
INSERT INTO settlement_expenses (settlement_id, expense_id)
SELECT t.id, e.id
FROM settlements t
JOIN expenses e ON e.room_id = t.room_id AND e.created_at <= t.created_at
JOIN expense_shares s ON s.expense_id = e.id AND s.amount_satang > 0
WHERE t.status <> 'REJECTED'
  AND ((e.payer_id = t.to_id AND s.member_id = t.from_id)
    OR (e.payer_id = t.from_id AND s.member_id = t.to_id));

-- +goose Down
DROP TABLE settlement_expenses;
