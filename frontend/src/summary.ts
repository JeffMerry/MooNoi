import type { Balance, Member, Settlement } from './api'
import { formatDay } from './dates'
import { formatBaht } from './money'

// ข้อความสำหรับวางในกลุ่ม IG (ไม่ใส่ลิงก์ห้อง เพราะใครมีลิงก์ก็เข้าได้)
export function buildSummary(balances: Balance[], pending: Settlement[], members: Member[]) {
  const nameOf = (id: number) => members.find((m) => m.id === id)?.name ?? '?'
  const lines = [`สรุปยอดค้าง ${formatDay(new Date())}`]

  for (const b of balances) {
    lines.push(`${nameOf(b.fromId)} ต้องจ่าย ${nameOf(b.toId)} ${formatBaht(b.amountSatang)} บาท`)
  }
  if (balances.length === 0) lines.push('ไม่มีใครค้างใคร')

  if (pending.length > 0) {
    lines.push('', 'รอยืนยันรับเงิน (ยังไม่หักจากยอดข้างบน)')
    for (const s of pending) {
      lines.push(`${nameOf(s.fromId)} โอนให้ ${nameOf(s.toId)} ${formatBaht(s.amountSatang)} บาท`)
    }
  }
  return lines.join('\n')
}
