import { useState, type ReactNode } from 'react'
import type { Balance, Expense, Member, Recurring, RoomInfo, Settlement } from './api'
import Coin from './Coin'
import ConfirmButton from './ConfirmButton'
import CopyButton from './CopyButton'
import DueBill from './DueBill'
import Icon, { type IconName } from './Icon'
import InviteCard from './InviteCard'
import { formatBaht } from './money'
import { paidFor } from './paidFor'
import PigCard from './PigCard'
import { buildSummary } from './summary'
import type { View } from './view'

type Props = {
  me: Member
  room: RoomInfo
  balances: Balance[]
  expenses: Expense[]
  pending: Settlement[]
  recurring: Recurring[]
  message: ReactNode
  onOpen: (view: View) => void
  onAction: (path: string, body: object, done: string) => Promise<void>
}

export default function Home({
  me,
  room,
  balances,
  expenses,
  pending,
  recurring,
  message,
  onOpen,
  onAction,
}: Props) {
  const { members } = room
  const [busy, setBusy] = useState(false)

  async function act(path: string, body: object, done: string) {
    setBusy(true)
    await onAction(path, body, done)
    setBusy(false)
  }

  const memberOf = (id: number) => members.find((m) => m.id === id)
  const nameOf = (id: number) => memberOf(id)?.name ?? '?'
  const iOwe = balances.filter((b) => b.fromId === me.id)
  const owedToMe = balances.filter((b) => b.toId === me.id)
  const toConfirm = pending.filter((s) => s.toId === me.id)
  const waiting = pending.filter((s) => s.fromId === me.id)
  const dueBills = recurring.flatMap((item) =>
    item.missingPeriods.map((period) => ({ item, period })),
  )
  const hasPending = (id: number) =>
    pending.some(
      (s) => (s.fromId === me.id && s.toId === id) || (s.toId === me.id && s.fromId === id),
    )

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col">
      <header className="flex items-center gap-3 px-5 pt-3 pb-1">
        <h1 className="shrink-0">
          <img src="/wordmark.png" alt="MooNoi" width={600} height={118} className="h-auto w-36" />
        </h1>
        <button
          onClick={() => onOpen({ page: 'room' })}
          className="ml-auto flex min-h-12 min-w-0 items-center gap-2 text-right"
        >
          <span className="min-w-0">
            <span className="block truncate leading-tight font-medium">{me.name}</span>
            <span className="block truncate text-sm text-soft">{room.name}</span>
          </span>
          <Coin member={me} />
        </button>
      </header>

      <div className="grid flex-1 content-start gap-6 px-5 py-3">
        {message}

        {members.filter((m) => !m.removed).length === 1 && (
          <div className="grid gap-3">
            <p className="text-center text-lg">ในห้องมีแค่คุณ ส่งรหัสนี้ชวนเพื่อนได้เลย</p>
            <InviteCard room={room} />
          </div>
        )}

        <PigCard>
          <h2 className="text-lg">ฉันต้องจ่าย</h2>
          {iOwe.length === 0 && <p className="pt-1 pb-2 text-3xl font-medium">ไม่ค้างใคร</p>}
          <ul className="divide-y-2 divide-ink/15">
            {iOwe.map((b) => (
              <li key={b.toId} className="py-2">
                <Amount
                  member={memberOf(b.toId)}
                  satang={b.amountSatang}
                  onClick={() => onOpen({ page: 'pair', memberId: b.toId })}
                />
                {!hasPending(b.toId) && (
                  <button
                    disabled={busy}
                    onClick={() => act('/api/settlements', b, `แจ้ง ${nameOf(b.toId)} แล้วว่าจ่ายแล้ว`)}
                    className="btn btn-ink mt-1 w-full"
                  >
                    จ่ายแล้ว
                  </button>
                )}
              </li>
            ))}
          </ul>
          {waiting.map((s) => (
            <p key={s.id} className="py-1">
              แจ้งจ่าย {formatBaht(s.amountSatang)} บาทแล้ว รอ {nameOf(s.toId)} ยืนยัน
              <PaidFor text={paidFor(s, expenses)} />
            </p>
          ))}
        </PigCard>

        {toConfirm.length > 0 && (
          <section>
            <h2 className="mb-2 px-1 font-medium">ได้รับเงินหรือยัง</h2>
            <ul className="sheet divide-y-2 divide-milk">
              {toConfirm.map((s) => (
                <li key={s.id} className="py-4">
                  <p className="flex items-center gap-3">
                    <Coin member={memberOf(s.fromId)} />
                    <span className="min-w-0">
                      {nameOf(s.fromId)} แจ้งว่าโอนแล้ว
                      <span className="block text-2xl leading-tight font-semibold">
                        {formatBaht(s.amountSatang)}{' '}
                        <span className="text-base font-normal">บาท</span>
                      </span>
                      <PaidFor text={paidFor(s, expenses)} />
                    </span>
                  </p>
                  <div className="mt-3 grid grid-cols-2 gap-2">
                    <button
                      disabled={busy}
                      onClick={() =>
                        act(
                          `/api/settlements/${s.id}/reject`,
                          { memberId: me.id },
                          `แจ้งว่ายังไม่ได้รับเงินจาก ${nameOf(s.fromId)}`,
                        )
                      }
                      className="btn btn-line px-2 text-base"
                    >
                      ยังไม่ได้รับ
                    </button>
                    <ConfirmButton
                      label="ได้รับแล้ว"
                      confirmLabel="แตะอีกครั้ง"
                      disabled={busy}
                      onConfirm={() =>
                        act(
                          `/api/settlements/${s.id}/confirm`,
                          { memberId: me.id },
                          `ยืนยันรับเงินจาก ${nameOf(s.fromId)} แล้ว`,
                        )
                      }
                      className="btn bg-leaf px-2 text-base text-white"
                    />
                  </div>
                </li>
              ))}
            </ul>
          </section>
        )}

        {dueBills.length > 0 && (
          <section>
            <h2 className="mb-2 px-1 font-medium">บิลที่รอกรอกยอด</h2>
            <div className="sheet divide-y-2 divide-milk">
              {dueBills.map(({ item, period }) => (
                <DueBill
                  key={`${item.id} ${period}`}
                  me={me}
                  payerName={nameOf(item.payerId)}
                  item={item}
                  period={period}
                  onAction={onAction}
                />
              ))}
            </div>
          </section>
        )}

        <section>
          <h2 className="mb-2 px-1 font-medium">เพื่อนต้องจ่ายฉัน</h2>
          <div className="sheet">
            {owedToMe.length === 0 && <p className="py-4 text-soft">ไม่มีใครค้าง</p>}
            <ul className="divide-y-2 divide-milk">
              {owedToMe.map((b) => (
                <li key={b.fromId} className="py-1">
                  <Amount
                    member={memberOf(b.fromId)}
                    satang={b.amountSatang}
                    onClick={() => onOpen({ page: 'pair', memberId: b.fromId })}
                  />
                </li>
              ))}
            </ul>
          </div>
        </section>

        {balances.length > 0 && (
          <div className="grid">
            <CopyButton
              label="คัดลอกสรุปไปวางในแชต"
              text={buildSummary(balances, pending, members)}
            />
          </div>
        )}
      </div>

      <nav className="pb-safe sticky bottom-0 flex items-center gap-1 bg-milk px-5 pt-2">
        <Tab icon="history" label="ประวัติ" onClick={() => onOpen({ page: 'history' })} />
        <Tab icon="repeat" label="ค่าประจำ" onClick={() => onOpen({ page: 'recurring' })} />
        <button
          onClick={() => onOpen({ page: 'add' })}
          className="btn btn-rose ml-2 min-w-0 flex-1 gap-1 px-1 whitespace-nowrap"
        >
          <Icon name="plus" className="size-5 max-[350px]:hidden" />
          เพิ่มรายการ
        </button>
      </nav>
    </main>
  )
}

function PaidFor({ text }: { text: string }) {
  return text && <span className="block text-sm break-words">{text}</span>
}

type TabProps = { icon: IconName; label: string; onClick: () => void }

function Tab({ icon, label, onClick }: TabProps) {
  return (
    <button
      onClick={onClick}
      className="grid min-h-14 w-16 shrink-0 place-content-center justify-items-center rounded-2xl text-sm active:bg-blush"
    >
      <Icon name={icon} />
      {label}
    </button>
  )
}

type AmountProps = { member?: Member; satang: number; onClick: () => void }

// แตะเพื่อดูว่ายอดนี้มาจากรายการไหนบ้าง
function Amount({ member, satang, onClick }: AmountProps) {
  return (
    <button onClick={onClick} className="flex min-h-16 w-full items-center gap-3 text-left">
      <Coin member={member} />
      <span className="flex min-w-0 flex-1 flex-wrap items-baseline justify-between gap-x-3">
        <span className="min-w-0 text-lg break-words">{member?.name}</span>
        <span className="ml-auto text-3xl font-semibold">
          {formatBaht(satang)} <span className="text-base font-normal">บาท</span>
        </span>
      </span>
      <Icon name="next" className="-mr-1 size-5" />
    </button>
  )
}
