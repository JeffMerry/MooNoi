import { useState } from 'react'
import { api, type Member, type Recurring } from './api'
import Choice from './Choice'
import ConfirmButton from './ConfirmButton'
import { todayInMonth } from './dates'
import PageHeader from './PageHeader'
import { toAmountText, toSatang } from './money'

type Props = {
  me: Member
  members: Member[]
  item?: Recurring // ถ้ามี คือแก้ค่าประจำเดิม
  onDone: (message: string) => void
  onCancel: () => void
}

const days = Array.from({ length: 31 }, (_, i) => i + 1)

export default function RecurringForm({ me, members, item, onDone, onCancel }: Props) {
  const [title, setTitle] = useState(item?.title ?? '')
  const [fixed, setFixed] = useState(item ? item.amountSatang !== null : true)
  const [amount, setAmount] = useState(item?.amountSatang ? toAmountText(item.amountSatang) : '')
  const [payerId, setPayerId] = useState(item?.payerId ?? me.id)
  const [day, setDay] = useState(item?.dayOfMonth ?? 1)
  const [startChoice, setStartChoice] = useState<boolean | null>(null)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  // ถ้ายังไม่ได้เลือกเอง: วันครบกำหนดผ่านไปแล้วให้เริ่มเดือนหน้า
  const startNextMonth = startChoice ?? day < todayInMonth()

  async function send(path: string, init: RequestInit, done: string) {
    setSaving(true)
    setError('')
    try {
      await api(path, init)
      onDone(done)
    } catch (e) {
      setError((e as Error).message)
      setSaving(false)
    }
  }

  function save() {
    const amountSatang = fixed ? toSatang(amount) : null
    if (fixed && amountSatang === null) {
      setError('ใส่ยอดเงินเป็นตัวเลข เช่น 9000 หรือ 599.50')
      return
    }
    void send(
      item ? `/api/recurring/${item.id}` : '/api/recurring',
      {
        method: item ? 'PUT' : 'POST',
        body: JSON.stringify({ title, amountSatang, payerId, dayOfMonth: day, startNextMonth }),
      },
      `บันทึก “${title.trim()}” แล้ว`,
    )
  }

  return (
    <form
      className="mx-auto flex min-h-dvh max-w-md flex-col"
      onSubmit={(e) => {
        e.preventDefault()
        save()
      }}
    >
      <PageHeader title={item ? 'แก้ค่าประจำ' : 'เพิ่มค่าประจำ'} onBack={onCancel} cancel />

      <div className="grid flex-1 content-start gap-6 px-5 py-4">
        <label className="grid gap-1">
          ค่าอะไร
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            autoComplete="off"
            enterKeyHint="done"
            placeholder="เช่น ค่าห้อง"
            className="field"
          />
        </label>

        <fieldset>
          <legend className="mb-2">ยอดแต่ละเดือน</legend>
          <div className="grid grid-cols-2 gap-2">
            <Choice
              type="radio"
              group="fixed"
              name="เท่าเดิม"
              checked={fixed}
              onChange={() => setFixed(true)}
            />
            <Choice
              type="radio"
              group="fixed"
              name="เปลี่ยนทุกเดือน"
              checked={!fixed}
              onChange={() => setFixed(false)}
            />
          </div>
          {fixed ? (
            <label className="mt-2 flex items-baseline gap-3 rounded-2xl border-2 border-pig bg-white px-4 py-2 focus-within:outline-3 focus-within:outline-offset-2 focus-within:outline-rose">
              <span className="sr-only">ยอดเงิน</span>
              <input
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                inputMode="decimal"
                autoComplete="off"
                placeholder="0"
                className="w-full min-w-0 bg-transparent text-4xl font-semibold outline-none placeholder:text-pig"
              />
              <span className="text-xl">บาท</span>
            </label>
          ) : (
            <p className="mt-2 text-soft">พอถึงวัน หน้าหลักจะขึ้นช่องให้กรอกยอดของเดือนนั้น</p>
          )}
        </fieldset>

        <label className="grid gap-1">
          ถึงกำหนดทุกวันที่
          <select value={day} onChange={(e) => setDay(Number(e.target.value))} className="field">
            {days.map((d) => (
              <option key={d}>{d}</option>
            ))}
          </select>
          {day > 28 && <span className="text-soft">เดือนที่ไม่มีวันที่ {day} จะใช้วันสุดท้ายของเดือน</span>}
        </label>

        {!item && (
          <fieldset>
            <legend className="mb-2">เริ่มเมื่อไร</legend>
            <div className="grid grid-cols-2 gap-2">
              <Choice
                type="radio"
                group="start"
                name="เดือนนี้"
                checked={!startNextMonth}
                onChange={() => setStartChoice(false)}
              />
              <Choice
                type="radio"
                group="start"
                name="เดือนหน้า"
                checked={startNextMonth}
                onChange={() => setStartChoice(true)}
              />
            </div>
          </fieldset>
        )}

        <fieldset>
          <legend className="mb-2">ใครจ่าย (หารครบทุกคน)</legend>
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

        {item && (
          <>
            <p className="text-soft">การแก้มีผลกับเดือนที่ยังไม่ได้บันทึก รายการเก่าแก้ได้ในประวัติ</p>
            <ConfirmButton
              label="เลิกใช้ค่าประจำนี้"
              confirmLabel="แตะอีกครั้งเพื่อเลิกใช้"
              disabled={saving}
              onConfirm={() =>
                void send(
                  `/api/recurring/${item.id}`,
                  { method: 'DELETE' },
                  `เลิกใช้ “${item.title}” แล้ว`,
                )
              }
              className="btn-text text-rose"
            />
          </>
        )}
      </div>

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
