// แปลงข้อความเช่น "50" หรือ "1,250.25" เป็นสตางค์ ถ้ารูปแบบผิดคืน null
// แยกบาทกับสตางค์จากข้อความโดยตรง เพราะ 1.15 * 100 ใน JavaScript ไม่ได้ 115 พอดี
export function toSatang(text: string): number | null {
  const match = /^(\d+)(?:\.(\d{1,2}))?$/.exec(text.trim().replaceAll(',', ''))
  if (!match) return null
  return Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'))
}

export function formatBaht(satang: number): string {
  return (satang / 100).toLocaleString('th-TH', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

// ข้อความสำหรับใส่ในช่องแก้ยอด เช่น 5000 เป็น "50" และ 5025 เป็น "50.25"
export function toAmountText(satang: number): string {
  return (satang / 100).toFixed(2).replace(/\.00$/, '')
}
