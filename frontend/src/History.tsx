import { useState, type ReactNode } from 'react'
import type { Balance, Expense, Member, Settlement, Share } from './api'
import Coin from './Coin'
import { formatDay, isToday } from './dates'
import { formatBaht } from './money'
import Icon from './Icon'
import PageHeader from './PageHeader'
import { paidFor } from './paidFor'
import PigCard from './PigCard'

type Props = {
  me: Member
  members: Member[]
  expenses: Expense[]
  settlements: Settlement[]
  balances: Balance[]
  withId?: number // ถ้ามี แสดงเฉพาะที่มาของยอดระหว่างฉันกับคนนี้
  message: ReactNode
  onAction: (path: string, body: object, done: string) => Promise<void>
  onEdit: (expenseId: number) => void
  onBack: () => void
}

const statusText = {
  PENDING: 'รอยืนยัน ยังไม่หักยอด',
  CONFIRMED: 'ได้รับแล้ว',
  REJECTED: 'ยังไม่ได้รับ ไม่หักยอด',
}

type Item = { at: string } & (
  { kind: 'expense'; e: Expense } | { kind: 'settlement'; s: Settlement }
)

export default function History(props: Props) {
  const { me, members, balances, withId, message, onAction, onEdit, onBack } = props
  const [busy, setBusy] = useState(false)
  const memberOf = (id: number) => members.find((m) => m.id === id)
  const nameOf = (id: number) => memberOf(id)?.name ?? '?'

  // ส่วนของคนที่ไม่ได้จ่าย ในรายการที่อีกคนในคู่จ่าย
  function pairShare(e: Expense) {
    const debtorId = e.payerId === me.id ? withId : e.payerId === withId ? me.id : undefined
    const share = e.shares.find((s) => s.memberId === debtorId)
    return share && share.amountSatang > 0 ? share : undefined
  }

  const inPair = (s: Settlement) =>
    (s.fromId === me.id && s.toId === withId) || (s.fromId === withId && s.toId === me.id)

  const expenses = withId ? props.expenses.filter(pairShare) : props.expenses
  const settlements = withId ? props.settlements.filter(inPair) : props.settlements

  const items: Item[] = [
    ...expenses.map((e) => ({ kind: 'expense' as const, at: e.createdAt, e })),
    ...settlements.map((s) => ({ kind: 'settlement' as const, at: s.createdAt, s })),
  ].sort((a, b) => Date.parse(b.at) - Date.parse(a.at))

  // แบ่งเป็นวัน รายการเรียงใหม่ไปเก่าอยู่แล้ว วันเดียวกันจึงติดกัน
  const days: { day: string; items: Item[] }[] = []
  for (const item of items) {
    const day = formatDay(new Date(item.at))
    const last = days.at(-1)
    if (last?.day === day) last.items.push(item)
    else days.push({ day, items: [item] })
  }

  const balance = balances.find(
    (b) => (b.fromId === me.id && b.toId === withId) || (b.fromId === withId && b.toId === me.id),
  )

  async function pay(e: Expense, share: Share) {
    setBusy(true)
    await onAction(
      '/api/settlements',
      { fromId: me.id, toId: e.payerId, amountSatang: share.amountSatang, expenseId: e.id },
      `แจ้ง ${nameOf(e.payerId)} แล้วว่าจ่าย “${e.title}” แล้ว`,
    )
    setBusy(false)
  }

  // ทำไมบางรายการที่ฉันยังไม่จ่ายถึงไม่มีปุ่ม
  const blocked =
    balance?.fromId === me.id &&
    expenses.some((e) => {
      const share = pairShare(e)
      return share?.memberId === me.id && share.payment === 'UNPAID' && !share.payable
    })
  const waiting = settlements.some((s) => s.status === 'PENDING')

  function row(item: Item) {
    if (item.kind === 'settlement') {
      const { s } = item
      return (
        <li key={`s${s.id}`} className="flex items-center gap-3 py-3">
          <Coin member={memberOf(s.fromId)} />
          <Line
            title={`${nameOf(s.fromId)} โอนให้ ${nameOf(s.toId)}`}
            satang={s.amountSatang}
            dim={s.status !== 'CONFIRMED'}
          >
            {statusText[s.status]}
            {s.expenseIds.length > 0 && (
              <span className="block break-words">{paidFor(s, props.expenses)}</span>
            )}
          </Line>
        </li>
      )
    }

    const { e } = item
    const share = withId ? pairShare(e) : undefined
    const canPay = share?.payable && share.memberId === me.id
    const locked = e.shares.some((x) => memberOf(x.memberId)?.removed)
    const names = e.shares.filter((x) => x.participating).map((x) => nameOf(x.memberId))
    return (
      <li key={`e${e.id}`} className={canPay ? 'pb-3' : undefined}>
        <button
          disabled={locked}
          onClick={() => onEdit(e.id)}
          className="flex w-full items-center gap-3 py-3 text-left"
        >
          <Coin member={memberOf(e.payerId)} />
          <Line title={e.title} satang={share ? share.amountSatang : e.amountSatang}>
            {share
              ? `ส่วนของ ${nameOf(share.memberId)} จาก ${formatBaht(e.amountSatang)} บาทที่ ${nameOf(e.payerId)} จ่าย`
              : `${nameOf(e.payerId)} จ่าย หารกับ ${names.join(', ')}`}
            {share && share.payment === 'PENDING' && <span className="block">รอยืนยัน</span>}
            {share?.payment === 'PAID' && (
              <span className="flex items-center gap-1 text-leaf">
                <Icon name="check" className="size-4" />
                จ่ายแล้ว
              </span>
            )}
            {locked && <span className="block">มีคนออกจากห้องแล้ว แก้ไม่ได้</span>}
          </Line>
        </button>
        {canPay && (
          <button
            disabled={busy}
            onClick={() => pay(e, share)}
            aria-label={`จ่าย ${e.title} แล้ว`}
            className="btn btn-line ml-14 min-h-12 text-base"
          >
            จ่ายรายการนี้แล้ว
          </button>
        )}
      </li>
    )
  }

  return (
    <main className="mx-auto min-h-dvh max-w-md">
      <PageHeader title={withId ? `ฉันกับ ${nameOf(withId)}` : 'ประวัติ'} onBack={onBack} />

      <div className="pb-safe grid gap-5 px-5">
        {message}

        {withId && (
          <PigCard>
            {balance ? (
              <>
                <p className="text-lg">
                  {balance.fromId === me.id
                    ? `ฉันต้องจ่าย ${nameOf(withId)}`
                    : `${nameOf(withId)} ต้องจ่ายฉัน`}
                </p>
                <p className="text-5xl font-semibold">
                  {formatBaht(balance.amountSatang)}{' '}
                  <span className="text-lg font-normal">บาท</span>
                </p>
              </>
            ) : (
              <p className="py-3 text-2xl font-medium">ไม่ค้างกัน</p>
            )}
          </PigCard>
        )}

        {withId && blocked && (
          <p className="text-soft">
            {waiting
              ? `รอ ${nameOf(withId)} ยืนยันยอดก่อน ถึงจะจ่ายรายการอื่นได้`
              : 'รายการที่ไม่มีปุ่มจ่าย มากกว่ายอดค้างหลังหักลบกันแล้ว ให้จ่ายยอดรวมจากหน้าหลัก'}
          </p>
        )}

        {items.length === 0 && <p className="text-soft">ยังไม่มีรายการ เพิ่มรายการแรกได้ที่หน้าหลัก</p>}

        {days.map(({ day, items }) => (
          <section key={day}>
            <h2 className="mb-2 px-1 font-medium">{isToday(day) ? 'วันนี้' : day}</h2>
            <ul className="sheet divide-y-2 divide-milk">{items.map(row)}</ul>
          </section>
        ))}

        {expenses.length > 0 && (
          <p className="text-center text-sm text-soft">แตะรายการเพื่อแก้หรือลบ</p>
        )}
      </div>
    </main>
  )
}

type LineProps = { title: string; satang: number; dim?: boolean; children: ReactNode }

function Line({ title, satang, dim, children }: LineProps) {
  return (
    <span className="min-w-0 flex-1">
      <span
        className={`flex items-baseline justify-between gap-3 text-lg leading-snug ${dim ? 'text-soft' : ''}`}
      >
        <span className="min-w-0 break-words">{title}</span>
        <span className="shrink-0 text-xl font-semibold">{formatBaht(satang)}</span>
      </span>
      <span className="block text-sm text-soft">{children}</span>
    </span>
  )
}
