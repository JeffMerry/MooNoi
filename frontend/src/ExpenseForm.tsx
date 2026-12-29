import { useState } from 'react'
import { api, type Expense, type Member } from './api'
import Choice from './Choice'
import ConfirmButton from './ConfirmButton'
import PageHeader from './PageHeader'
import PigCard from './PigCard'
import { toAmountText, toSatang } from './money'

type Props = {
  me: Member
  members: Member[]
  expense?: Expense // ถ้ามี คือแก้รายการเดิม
  onDone: (message: string) => void
  onCancel: () => void
}

export default function ExpenseForm({ me, members, expense, onDone, onCancel }: Props) {
  const [title, setTitle] = useState(expense?.title ?? '')
  const [amount, setAmount] = useState(expense ? toAmountText(expense.amountSatang) : '')
  const [payerId, setPayerId] = useState(expense?.payerId ?? me.id)
  const [participantIds, setParticipantIds] = useState(
    expense
      ? expense.shares.filter((s) => s.participating).map((s) => s.memberId)
      : members.map((m) => m.id),
  )
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  function toggle(id: number) {
    setParticipantIds((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]))
  }

  async function save() {
    const amountSatang = toSatang(amount)
    if (amountSatang === null) {
      setError('ใส่ยอดเงินเป็นตัวเลข เช่น 50 หรือ 50.25')
      return
    }

    setSaving(true)
    setError('')
    try {
      await api(expense ? `/api/expenses/${expense.id}` : '/api/expenses', {
        method: expense ? 'PUT' : 'POST',
        body: JSON.stringify({
          title,
          amountSatang,
          payerId,
          createdById: me.id,
          participantIds,
        }),
      })
      onDone(`บันทึก “${title.trim()}” แล้ว`)
    } catch (e) {
      setError((e as Error).message)
      setSaving(false)
    }
  }

  async function remove(id: number) {
    setSaving(true)
    setError('')
    try {
      await api(`/api/expenses/${id}`, { method: 'DELETE' })
      onDone(`ลบ “${expense?.title}” แล้ว`)
    } catch (e) {
      setError((e as Error).message)
      setSaving(false)
    }
  }

  return (
    <form
      className="mx-auto flex min-h-dvh max-w-md flex-col"
      onSubmit={(e) => {
        e.preventDefault()
        void save()
      }}
    >
      <PageHeader title={expense ? 'แก้รายการ' : 'เพิ่มรายการ'} onBack={onCancel} cancel />

      <div className="grid flex-1 content-start gap-6 px-5 py-4">
        <PigCard>
          <label className="flex items-baseline gap-3">
            <span className="sr-only">ยอดเงิน</span>
            <input
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              inputMode="decimal"
              autoComplete="off"
              autoFocus={!expense}
              placeholder="0"
              className={`w-full min-w-0 bg-transparent h-20 font-semibold caret-rose outline-none placeholder:text-white ${
                amount.length > 7 ? 'text-4xl' : 'text-6xl'
              }`}
            />
            <span className="text-xl">บาท</span>
          </label>
        </PigCard>

        <label className="grid gap-1">
          ค่าอะไร
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            autoComplete="off"
            enterKeyHint="done"
            placeholder="เช่น ข้าวเย็น"
            className="field"
          />
        </label>

        <fieldset>
          <legend className="mb-2">ใครจ่าย</legend>
          <div className="grid grid-cols-3 gap-2">
            {members.map((m) => (
              <Choice
                key={m.id}
                type="radio"
                group="payer"
                name={m.name}
                member={m}
                checked={payerId === m.id}
                onChange={() => setPayerId(m.id)}
              />
            ))}
          </div>
        </fieldset>

        <fieldset>
          <legend className="mb-2">หารกับใครบ้าง</legend>
          <div className="grid grid-cols-3 gap-2">
            {members.map((m) => (
              <Choice
                key={m.id}
                type="checkbox"
                name={m.name}
                member={m}
                checked={participantIds.includes(m.id)}
                onChange={() => toggle(m.id)}
              />
            ))}
          </div>
        </fieldset>

        {expense && (
          <ConfirmButton
            label="ลบรายการนี้"
            confirmLabel="แตะอีกครั้งเพื่อลบ"
            disabled={saving}
            onConfirm={() => void remove(expense.id)}
            className="btn-text text-rose"
          />
        )}
      </div>

      {/* sticky ทำให้ปุ่มบันทึกอยู่ในระยะนิ้วโป้งเสมอ */}
      <div className="pb-safe sticky bottom-0 grid gap-3 bg-milk px-5 pt-3">
        {error && (
          <p role="alert" className="text-rose">
            {error}
          </p>
        )}
        <button disabled={saving} className="btn btn-rose">
          {saving ? 'กำลังบันทึก...' : 'บันทึก'}
        </button>
      </div>
    </form>
  )
}
