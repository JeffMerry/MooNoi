package api

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"moonoi/internal/db"
	"moonoi/internal/money"
	"moonoi/internal/recurring"
)

const dailyHour = 9 // 9 โมงเช้าเวลาไทย ไม่ปลุกใครกลางดึก

// nextDaily คืนเวลารอบถัดไปหลัง now
func nextDaily(now time.Time) time.Time {
	now = now.In(recurring.Bangkok)
	next := time.Date(now.Year(), now.Month(), now.Day(), dailyHour, 0, 0, 0, recurring.Bangkok)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// runDaily ตรวจค่าประจำทุกห้องวันละครั้ง ทำซ้ำได้โดยไม่เตือนซ้ำ
// จึงตรวจตอนเปิด server ด้วย เผื่อเครื่องปิดอยู่ตอน 9 โมง
func (s *server) runDaily(ctx context.Context) {
	if hour := s.now().In(recurring.Bangkok).Hour(); hour >= dailyHour && hour < 21 {
		s.remindAll(ctx)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(nextDaily(time.Now()))):
			s.remindAll(ctx)
		}
	}
}

func (s *server) remindAll(ctx context.Context) {
	rooms, err := db.New(s.db).ListRoomsWithRecurring(ctx)
	if err != nil {
		log.Println("ตรวจค่าประจำไม่สำเร็จ:", err)
		return
	}
	for _, roomID := range rooms {
		notices, err := s.remindRoom(ctx, roomID)
		if err != nil {
			log.Println("ตรวจค่าประจำไม่สำเร็จ:", err)
			continue // ห้องอื่นยังต้องได้เตือน
		}
		s.notify(roomID, notices)
	}
}

// remindRoom บันทึกค่าประจำที่ถึงกำหนด แล้วคืนแจ้งเตือนของเดือนนี้ที่ยังไม่เคยส่ง
func (s *server) remindRoom(ctx context.Context, roomID int64) ([]notice, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if _, err := q.LockRoom(ctx, roomID); err != nil {
		return nil, err
	}
	items, err := s.syncRoom(ctx, q, roomID)
	if err != nil {
		return nil, err
	}

	period := recurring.Period(s.now())
	byMember := make(map[int64]string) // คนหนึ่งได้ข้อความเดียว ถึงจะมีหลายบิลในวันเดียว
	add := func(memberID int64, text string) {
		if byMember[memberID] != "" {
			byMember[memberID] += "\n"
		}
		byMember[memberID] += text
	}
	for _, item := range items {
		title := item.Title + " " + recurring.MonthName(period)
		date := pgtype.Date{Time: period, Valid: true}
		shares, err := q.ListRecurringShares(ctx, db.ListRecurringSharesParams{
			RecurringID: pgtype.Int8{Int64: item.ID, Valid: true}, Period: date,
		})
		if err != nil {
			return nil, err
		}
		missing := len(item.MissingPeriods) > 0 &&
			item.MissingPeriods[len(item.MissingPeriods)-1] == period.Format(time.DateOnly)
		// ยอดที่กรอกเองแจ้งไปแล้วตอนมีคนกรอก
		fixed := item.AmountSatang != nil && len(shares) > 0
		if !missing && !fixed {
			continue
		}
		marked, err := q.MarkReminded(ctx, db.MarkRemindedParams{RecurringID: item.ID, Period: date})
		if err != nil {
			return nil, err
		}
		if marked == 0 {
			continue
		}
		if missing {
			add(item.PayerID, "ถึงกำหนด "+title+" แล้ว เข้ามากรอกยอดได้เลย")
			continue
		}
		for _, share := range shares {
			if share.MemberID != share.PayerID && share.AmountSatang > 0 {
				add(share.MemberID, "ถึงกำหนด "+title+" แล้ว ส่วนของคุณ "+money.Baht(share.AmountSatang)+" บาท")
			}
		}
	}

	var notices []notice
	for memberID, text := range byMember {
		notices = append(notices, notice{memberID, text})
	}
	return notices, tx.Commit(ctx)
}
