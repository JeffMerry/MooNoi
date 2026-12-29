import type { Expense, Settlement } from './api'

// บอกว่าการโอนนี้เป็นค่าอะไร คืนค่าว่างถ้าไม่รู้ เช่นรายการถูกลบไปแล้ว
export function paidFor(s: Settlement, expenses: Expense[]) {
  if (s.expenseIds.length > 1) return `รวม ${s.expenseIds.length} รายการ`
  return expenses.find((e) => e.id === s.expenseIds[0])?.title ?? ''
}
