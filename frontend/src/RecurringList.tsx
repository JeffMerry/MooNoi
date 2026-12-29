import type { ReactNode } from 'react'
import type { Member, Recurring } from './api'
import Coin from './Coin'
import Icon from './Icon'
import { formatBaht } from './money'
import PageHeader from './PageHeader'

type Props = {
  members: Member[]
  items: Recurring[]
  message: ReactNode
  onAdd: () => void
  onEdit: (id: number) => void
  onBack: () => void
}

export default function RecurringList({ members, items, message, onAdd, onEdit, onBack }: Props) {
  const memberOf = (id: number) => members.find((m) => m.id === id)

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col">
      <PageHeader title="ค่าประจำ" onBack={onBack} />

      <div className="grid flex-1 content-start gap-4 px-5">
        {message}
        {items.length === 0 && <p>เพิ่มค่าห้อง เน็ต น้ำ ไฟ ไว้ที่นี่ พอถึงวันแล้วจะขึ้นให้เองทุกเดือน</p>}
        <ul className="sheet divide-y-2 divide-milk empty:hidden">
          {items.map((item) => (
            <li key={item.id}>
              <button
                onClick={() => onEdit(item.id)}
                className="flex w-full items-center gap-3 py-3 text-left"
              >
                <Coin member={memberOf(item.payerId)} />
                <span className="min-w-0 flex-1">
                  <span className="flex items-baseline justify-between gap-4 text-lg">
                    <span className="min-w-0 break-words">{item.title}</span>
                    {item.amountSatang === null ? (
                      <span className="shrink-0 text-base text-soft">กรอกทุกเดือน</span>
                    ) : (
                      <span className="shrink-0 text-xl font-semibold">
                        {formatBaht(item.amountSatang)}
                      </span>
                    )}
                  </span>
                  <span className="block text-sm text-soft">
                    {memberOf(item.payerId)?.name} จ่ายทุกวันที่ {item.dayOfMonth} หารครบทุกคน
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
        {items.length > 0 && (
          <p className="text-center text-sm text-soft">แตะรายการเพื่อแก้หรือเลิกใช้</p>
        )}
      </div>

      <div className="pb-safe sticky bottom-0 grid bg-milk px-5 pt-3">
        <button onClick={onAdd} className="btn btn-rose">
          <Icon name="plus" />
          เพิ่มค่าประจำ
        </button>
      </div>
    </main>
  )
}
