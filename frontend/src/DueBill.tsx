import { useState } from 'react'
import type { Member, Recurring } from './api'
import { formatMonth } from './dates'
import { toSatang } from './money'

type Props = {
  me: Member
  payerName: string
  item: Recurring
  period: string
  onAction: (path: string, body: object, done: string) => Promise<void>
}

// บิลที่ถึงกำหนดแล้วแต่ยอดเปลี่ยนทุกเดือน เช่น ค่าน้ำ ค่าไฟ
export default function DueBill({ me, payerName, item, period, onAction }: Props) {
  const [amount, setAmount] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)
  const title = `${item.title} ${formatMonth(period)}`

  async function save() {
    const amountSatang = toSatang(amount)
    if (amountSatang === null) {
      setError('ใส่ยอดเงินเป็นตัวเลข เช่น 350 หรือ 350.50')
      return
    }
    setError('')
    setSaving(true)
    await onAction(
      `/api/recurring/${item.id}/record`,
      { period, amountSatang, createdById: me.id },
      `บันทึก “${title}” แล้ว`,
    )
    setSaving(false)
  }

  return (
    <form
      className="py-3"
      onSubmit={(e) => {
        e.preventDefault()
        void save()
      }}
    >
      <label>
        <span className="text-lg font-medium">{title}</span>{' '}
        <span className="block text-sm text-soft">{payerName} จ่าย หารครบทุกคน</span>
        <span className="mt-2 flex gap-2">
          <input
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            inputMode="decimal"
            autoComplete="off"
            placeholder="ยอดเงิน (บาท)"
            className="field"
          />
          <button disabled={saving} className="btn btn-ink shrink-0 text-base">
            บันทึก
          </button>
        </span>
      </label>
      {error && (
        <p role="alert" className="mt-1 text-rose">
          {error}
        </p>
      )}
    </form>
  )
}
