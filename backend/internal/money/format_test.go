package money

import "testing"

func TestBaht(t *testing.T) {
	for satang, want := range map[int64]string{
		0: "0.00", 5: "0.05", 1200: "12.00", 99999: "999.99",
		128750: "1,287.50", 100000000: "1,000,000.00",
	} {
		if got := Baht(satang); got != want {
			t.Errorf("Baht(%d) = %s, want %s", satang, got, want)
		}
	}
}
