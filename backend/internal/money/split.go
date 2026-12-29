package money

import "errors"

var (
	ErrInvalidAmount        = errors.New("ยอดเงินต้องมากกว่า 0")
	ErrNoParticipants       = errors.New("ต้องมีคนร่วมหารอย่างน้อย 1 คน")
	ErrDuplicateParticipant = errors.New("มีคนร่วมหารซ้ำกัน")
)

// Split หารยอดเงินเเละคืนส่วนของเเต่ละคน
// คนอื่นปัดลง ส่วนคนจ่ายรับเศษไว้
func Split(amount int64, payerID int64, participantIDs []int64) (map[int64]int64, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if len(participantIDs) == 0 {
		return nil, ErrNoParticipants
	}

	seen := make(map[int64]bool)
	for _, id := range participantIDs {
		if seen[id] {
			return nil, ErrDuplicateParticipant
		}
		seen[id] = true
	}

	base := amount / int64(len(participantIDs))
	shares := make(map[int64]int64)
	rest := amount

	for _, id := range participantIDs {
		if id == payerID {
			continue
		}
		shares[id] = base
		rest -= base
	}

	shares[payerID] = rest
	return shares, nil
}
