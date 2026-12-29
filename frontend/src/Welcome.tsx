import { useState, type ReactNode } from 'react'
import { api } from './api'
import Coin from './Coin'
import Icon from './Icon'
import PageHeader from './PageHeader'
import PigCard from './PigCard'
import { sameRoom, savedRooms, type SavedRoom } from './session'
import TextField from './TextField'
import { useView } from './view'

type Props = {
  inviteCode: string // มาจากลิงก์ชวน ว่างถ้าเปิดเว็บเอง
  onEnter: (room: SavedRoom) => void
}

export default function Welcome({ inviteCode, onEnter }: Props) {
  const { view, open, reset } = useView()
  const rooms = savedRooms()

  if (view.page === 'create') return <CreateRoom onEnter={onEnter} onCancel={reset} />
  if (view.page === 'join') {
    return <JoinRoom inviteCode={inviteCode} onEnter={onEnter} onCancel={reset} />
  }

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col px-5">
      <div className="flex-1 pt-8 pb-4">
        <img
          src="/wordmark.png"
          alt="MooNoi"
          width={600}
          height={118}
          className="mx-auto mb-7 h-auto w-60"
        />
        <h1 className="text-center text-2xl font-medium text-balance">หารค่าใช้จ่ายกับเพื่อนในห้อง</h1>

        {rooms.length > 0 ? (
          <section className="mt-9">
            <h2 className="mb-2 px-1 font-medium">ห้องของฉัน</h2>
            <div className="sheet grid divide-y-2 divide-milk">
              {rooms.map((room) => (
                <button
                  key={room.token}
                  onClick={() => onEnter(room)}
                  className="flex min-h-16 items-center gap-3 px-1 text-left text-xl font-medium"
                >
                  <span className="min-w-0 flex-1 break-words">{room.name}</span>
                  <Icon name="next" className="size-5 text-soft" />
                </button>
              ))}
            </div>
          </section>
        ) : (
          <Example />
        )}
      </div>

      <div className="pb-safe sticky bottom-0 grid gap-2 bg-milk pt-3">
        <button onClick={() => open({ page: 'create' })} className="btn btn-rose">
          สร้างห้องใหม่
        </button>
        <button onClick={() => open({ page: 'join' })} className="btn btn-line">
          เข้าห้องด้วยรหัส
        </button>
      </div>
    </main>
  )
}

const friends = ['เจฟ', 'มิ้นท์', 'นนท์'].map((name, i) => ({
  id: i,
  name,
  removed: false,
  tone: i,
}))

// ตัวอย่างให้คนที่เพิ่งเปิดครั้งแรกเห็นว่าเว็บช่วยอะไร
function Example() {
  return (
    <div className="mt-8">
      <PigCard>
        <p className="text-lg">เช่น ชาบู หาร 3 คน</p>
        <p className="text-5xl font-semibold">
          1,287 <span className="text-lg font-normal">บาท</span>
        </p>
      </PigCard>
      <ul className="mt-5 grid grid-cols-3 text-center">
        {friends.map((f) => (
          <li key={f.id} className="grid justify-items-center gap-1">
            <Coin member={f} />
            <span className="text-2xl leading-tight font-semibold">429</span>
          </li>
        ))}
      </ul>
      <p className="mt-4 text-center text-soft text-balance">
        ใครจ่ายก่อนก็จดไว้ แล้วดูได้ว่าใครต้องคืนใครเท่าไร
      </p>
    </div>
  )
}

type StepProps = { onEnter: (room: SavedRoom) => void; onCancel: () => void }

function CreateRoom({ onEnter, onCancel }: StepProps) {
  const [name, setName] = useState('')
  const [memberName, setMemberName] = useState('')

  return (
    <StepForm
      title="สร้างห้องใหม่"
      submitLabel="สร้างห้อง"
      onCancel={onCancel}
      onSubmit={async () => {
        const room = await api<{ id: number; token: string; name: string; memberId: number }>(
          '/api/rooms',
          {
            method: 'POST',
            body: JSON.stringify({ name, memberName }),
          },
        )
        onEnter({ id: room.id, token: room.token, name: room.name, meId: room.memberId })
      }}
    >
      <TextField label="ชื่อห้อง" value={name} onChange={setName} placeholder="เช่น หอ 302" />
      <TextField
        label="ชื่อของคุณ"
        value={memberName}
        onChange={setMemberName}
        placeholder="ชื่อเล่นที่เพื่อนเรียก"
      />
    </StepForm>
  )
}

function JoinRoom({ inviteCode, onEnter, onCancel }: StepProps & { inviteCode: string }) {
  const [code, setCode] = useState(inviteCode)

  return (
    <StepForm
      title="เข้าห้อง"
      submitLabel="เข้าห้อง"
      onCancel={onCancel}
      onSubmit={async () => {
        const room = await api<{ id: number; token: string; name: string }>('/api/rooms/join', {
          method: 'POST',
          body: JSON.stringify({ code }),
        })
        // ถ้าเครื่องนี้เคยเข้าห้องนี้แล้ว ใช้ชื่อเดิมต่อ
        const known = savedRooms().find((r) => r.token === room.token || sameRoom(r, room))
        onEnter({ ...room, meId: known?.meId ?? 0 })
      }}
    >
      <label className="grid gap-1">
        รหัสเข้าห้อง
        <input
          value={code}
          onChange={(e) => setCode(e.target.value.toUpperCase())}
          autoComplete="off"
          autoCapitalize="characters"
          spellCheck={false}
          maxLength={12}
          placeholder="ABCD-2345"
          className="min-h-20 w-full min-w-0 rounded-2xl border-2 border-pig bg-white px-4 text-center text-4xl font-semibold tracking-wide placeholder:font-normal placeholder:text-pig"
        />
      </label>
      <p className="text-soft">ขอรหัส 8 ตัวจากเพื่อนที่อยู่ในห้องแล้ว</p>
    </StepForm>
  )
}

type StepFormProps = {
  title: string
  submitLabel: string
  children: ReactNode
  onCancel: () => void
  onSubmit: () => Promise<void>
}

function StepForm({ title, submitLabel, children, onCancel, onSubmit }: StepFormProps) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function submit() {
    setBusy(true)
    setError('')
    try {
      await onSubmit()
    } catch (e) {
      setError((e as Error).message)
      setBusy(false)
    }
  }

  return (
    <form
      className="mx-auto flex min-h-dvh max-w-md flex-col"
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      <PageHeader title={title} onBack={onCancel} cancel />
      <div className="grid flex-1 content-start gap-5 px-5 py-2">{children}</div>
      <div className="pb-safe sticky bottom-0 grid gap-3 bg-milk px-5 pt-3">
        {error && (
          <p role="alert" className="text-rose">
            {error}
          </p>
        )}
        <button disabled={busy} className="btn btn-rose">
          {busy ? 'รอสักครู่...' : submitLabel}
        </button>
      </div>
    </form>
  )
}
