package money

import (
	"errors"
	"maps"
	"testing"
)

func TestSplit50BahtBy3(t *testing.T) {
	got, err := Split(5000, 1, []int64{1, 2, 3})
	if err != nil {
		t.Fatalf("ไม่ควรมี error: %v", err)
	}

	want := map[int64]int64{1: 1668, 2: 1666, 3: 1666}

	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSplitNoParticipants(t *testing.T) {
	_, err := Split(5000, 1, []int64{})
	if !errors.Is(err, ErrNoParticipants) {
		t.Errorf("got %v, want %v", err, ErrNoParticipants)
	}
}

func TestSplitSumEqualsAmount(t *testing.T) {
	for _, amount := range []int64{1, 2, 100, 5000, 9999, 500000} {
		shares, err := Split(amount, 1, []int64{1, 2, 3})
		if err != nil {
			t.Fatalf("ยอด %d: %v", amount, err)
		}

		var sum int64
		for _, s := range shares {
			sum += s
		}
		if sum != amount {
			t.Errorf("ยอด %d: รวมได้ %d", amount, sum)
		}
	}
}
