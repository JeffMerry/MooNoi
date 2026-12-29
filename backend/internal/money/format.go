package money

import (
	"fmt"
	"strconv"
)

// Baht แปลงสตางค์เป็นข้อความบาท เช่น 128750 เป็น "1,287.50"
func Baht(satang int64) string {
	baht := strconv.FormatInt(satang/100, 10)
	for i := len(baht) - 3; i > 0; i -= 3 {
		baht = baht[:i] + "," + baht[i:]
	}
	return fmt.Sprintf("%s.%02d", baht, satang%100)
}
