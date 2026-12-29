import { useCallback, useEffect, useState } from 'react'
import {
  api,
  RoomExpired,
  type Balance,
  type Expense,
  type Member,
  type Recurring,
  type RoomInfo,
  type Settlement,
} from './api'
import ExpenseForm from './ExpenseForm'
import History from './History'
import Home from './Home'
import Icon from './Icon'
import RecurringForm from './RecurringForm'
import RecurringList from './RecurringList'
import NamePage from './NamePage'
import { turnPushOff } from './push'
import RemoveMember from './RemoveMember'
import RoomPage from './RoomPage'
import { useView } from './view'

type Props = {
  me: Member
  room: RoomInfo
  reloadRoom: () => Promise<void>
  onChangeMe: () => void
  onLeave: () => void
  onNewToken: (token: string) => void
  onExpired: () => void
  onRemovedMe: () => void
}

type Data = {
  balances: Balance[]
  expenses: Expense[]
  settlements: Settlement[]
  recurring: Recurring[]
}

// Room โหลดข้อมูลชุดเดียวแล้วแบ่งให้ทุกหน้าใช้
export default function Room(props: Props) {
  const { me, room, reloadRoom, onChangeMe, onLeave, onNewToken, onExpired, onRemovedMe } = props
  const { members } = room // รวมคนที่ออกไปแล้ว ใช้แสดงชื่อในประวัติ
  const active = members.filter((m) => !m.removed) // ใช้ตอนให้เลือกคน
  const { view, open, back } = useView()
  const [data, setData] = useState<Data | null>(null)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(() => {
    // sync ก่อน เพราะอาจสร้างรายการค่าประจำที่เพิ่งถึงกำหนด แล้วค่อยดึงยอด
    return api<Recurring[]>('/api/recurring/sync', { method: 'POST' })
      .then(async (recurring) => {
        const [balances, history] = await Promise.all([
          api<Balance[]>('/api/balances'),
          api<Pick<Data, 'expenses' | 'settlements'>>('/api/history'),
          reloadRoom(), // เผื่อมีเพื่อนเข้ามาใหม่
        ])
        setData({ recurring, balances, ...history })
        setError('')
      })
      .catch((e: Error) => {
        if (e instanceof RoomExpired) onExpired()
        else setError(e.message)
      })
  }, [reloadRoom, onExpired])

  useEffect(() => {
    void load()
    // สลับกลับมาจากแอปอื่น (เช่น IG) ให้ดึงข้อมูลล่าสุดเอง
    function onVisible() {
      if (document.visibilityState === 'visible') void load()
    }
    document.addEventListener('visibilitychange', onVisible)
    navigator.serviceWorker?.addEventListener('message', onVisible) // แตะแจ้งเตือนตอนเปิดเว็บอยู่
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      navigator.serviceWorker?.removeEventListener('message', onVisible)
    }
  }, [load])

  function finish(message: string) {
    setNotice(message)
    void load()
    back()
  }

  // ทำอะไรสักอย่างแล้วดึงข้อมูลใหม่ work คืนข้อความที่จะบอกเมื่อสำเร็จ
  async function act(work: () => Promise<string>) {
    setNotice('')
    try {
      setNotice(await work())
      await load()
    } catch (e) {
      // ยอดหรือสถานะอาจเปลี่ยนไปแล้ว ดึงใหม่ก่อน แล้วค่อยบอกสาเหตุ
      await load()
      setError((e as Error).message)
    }
  }

  if (view.page === 'add') {
    return <ExpenseForm me={me} members={active} onDone={finish} onCancel={back} />
  }

  if (!data) {
    return (
      <main className="mx-auto max-w-md p-5">
        {error ? (
          <ErrorNote message={error} onRetry={load} />
        ) : (
          <p className="text-soft">กำลังโหลด...</p>
        )}
      </main>
    )
  }

  if (view.page === 'edit') {
    const expense = data.expenses.find((e) => e.id === view.expenseId)
    const locked = expense?.shares.some((s) => !active.some((m) => m.id === s.memberId))
    if (expense && !locked) {
      return (
        <ExpenseForm
          key={expense.id}
          me={me}
          members={active}
          expense={expense}
          onDone={finish}
          onCancel={back}
        />
      )
    }
  }

  if (view.page === 'recurringForm') {
    const item = data.recurring.find((r) => r.id === view.recurringId)
    if (item || view.recurringId === undefined) {
      return (
        <RecurringForm
          key={view.recurringId}
          me={me}
          members={active}
          item={item}
          onDone={finish}
          onCancel={back}
        />
      )
    }
  }

  const message = (
    <>
      <p role="status" className="flex gap-2 rounded-2xl bg-mint px-4 py-3 text-leaf empty:hidden">
        {notice && (
          <>
            <Icon name="check" />
            <span className="min-w-0 break-words">{notice}</span>
          </>
        )}
      </p>
      {error && <ErrorNote message={error} onRetry={load} />}
    </>
  )

  if (view.page === 'roomName') {
    return (
      <NamePage
        title="เปลี่ยนชื่อห้อง"
        label="ชื่อห้อง"
        name={room.name}
        path="/api/room"
        onDone={finish}
        onBack={back}
      />
    )
  }

  const member = view.page === 'member' && active.find((m) => m.id === view.memberId)
  if (member) {
    const isMe = member.id === me.id
    return (
      <NamePage
        key={member.id}
        title={isMe ? `${member.name} (ฉัน)` : member.name}
        label="ชื่อเล่น"
        name={member.name}
        path={`/api/members/${member.id}`}
        onDone={finish}
        onBack={back}
      >
        {active.length > 1 && (
          <RemoveMember
            member={member}
            isMe={isMe}
            hasDebt={data.balances.some((b) => b.fromId === member.id || b.toId === member.id)}
            hasMissingBill={data.recurring.some((r) => r.missingPeriods.length > 0)}
            onRemoved={() => {
              if (isMe) onRemovedMe()
              else finish(`${member.name} ออกจากห้องแล้ว ถ้าไม่อยากให้เปิดห้องนี้ได้อีก ให้เปลี่ยนรหัสห้องด้วย`)
            }}
          />
        )}
      </NamePage>
    )
  }

  if (view.page === 'room' || view.page === 'member') {
    return (
      <RoomPage
        me={me}
        room={room}
        message={message}
        onChangeMe={async () => {
          try {
            await turnPushOff() // ไม่อย่างนั้นเครื่องนี้ยังได้แจ้งเตือนของคนเดิม
            onChangeMe()
          } catch (e) {
            setError((e as Error).message)
          }
        }}
        onLeave={onLeave}
        onBack={() => {
          setNotice('')
          back()
        }}
        onOpen={(next) => {
          setNotice('')
          open(next)
        }}
        onRestore={(m) =>
          act(async () => {
            await api(`/api/members/${m.id}/restore`, { method: 'POST' })
            return `${m.name} กลับเข้าห้องแล้ว`
          })
        }
        onChangeCode={() =>
          act(async () => {
            const { token } = await api<{ token: string }>('/api/room/code', { method: 'POST' })
            onNewToken(token)
            return 'เปลี่ยนรหัสแล้ว ส่งรหัสใหม่ให้เพื่อนทุกคน'
          })
        }
      />
    )
  }

  if (view.page === 'recurring' || view.page === 'recurringForm') {
    return (
      <RecurringList
        members={members}
        items={data.recurring}
        message={message}
        onAdd={() => {
          setNotice('')
          open({ page: 'recurringForm' })
        }}
        onEdit={(recurringId) => {
          setNotice('')
          open({ page: 'recurringForm', recurringId })
        }}
        onBack={() => {
          setNotice('')
          back()
        }}
      />
    )
  }

  // หน้าหลักกับหน้ารายละเอียดใช้ร่วมกัน เช่นแจ้งจ่าย ยืนยันรับเงิน
  const onAction = (path: string, body: object, done: string) =>
    act(async () => {
      await api(path, { method: 'POST', body: JSON.stringify(body) })
      return done
    })

  if (view.page === 'history' || view.page === 'pair' || view.page === 'edit') {
    return (
      <History
        me={me}
        members={members}
        expenses={data.expenses}
        settlements={data.settlements}
        balances={data.balances}
        withId={view.page === 'pair' ? view.memberId : undefined}
        message={message}
        onAction={onAction}
        onEdit={(expenseId) => {
          setNotice('')
          open({ page: 'edit', expenseId })
        }}
        onBack={() => {
          setNotice('')
          back()
        }}
      />
    )
  }

  return (
    <Home
      me={me}
      room={room}
      balances={data.balances}
      expenses={data.expenses}
      pending={data.settlements.filter((s) => s.status === 'PENDING')}
      recurring={data.recurring}
      message={message}
      onOpen={(next) => {
        setNotice('')
        open(next)
      }}
      onAction={onAction}
    />
  )
}

function ErrorNote({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div role="alert" className="flex items-center justify-between gap-3 text-rose">
      <p>{message}</p>
      <button onClick={onRetry} className="min-h-12 shrink-0 px-2 font-medium underline">
        โหลดใหม่
      </button>
    </div>
  )
}
