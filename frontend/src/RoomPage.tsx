import { useState, type ReactNode } from 'react'
import type { Member, RoomInfo } from './api'
import Coin from './Coin'
import ConfirmButton from './ConfirmButton'
import Icon from './Icon'
import InviteCard from './InviteCard'
import PageHeader from './PageHeader'
import PushSwitch from './PushSwitch'
import type { View } from './view'

type Props = {
  me: Member
  room: RoomInfo
  message: ReactNode
  onOpen: (view: View) => void
  onRestore: (member: Member) => Promise<void>
  onChangeCode: () => Promise<void>
  onChangeMe: () => Promise<void>
  onLeave: () => void
  onBack: () => void
}

export default function RoomPage(props: Props) {
  const { me, room, message, onOpen, onRestore, onChangeCode, onChangeMe, onLeave, onBack } = props
  const [busy, setBusy] = useState(false)
  const active = room.members.filter((m) => !m.removed)
  const removed = room.members.filter((m) => m.removed)

  async function run(action: Promise<void>) {
    setBusy(true)
    await action
    setBusy(false)
  }

  return (
    <main className="mx-auto min-h-dvh max-w-md">
      <PageHeader title={room.name} onBack={onBack}>
        <button
          onClick={() => onOpen({ page: 'roomName' })}
          aria-label="เปลี่ยนชื่อห้อง"
          className="grid size-12 shrink-0 place-items-center rounded-full text-soft active:bg-blush"
        >
          <Icon name="edit" className="size-5" />
        </button>
      </PageHeader>

      <div className="pb-safe grid gap-6 px-5">
        {message}

        <div className="grid gap-1">
          <InviteCard room={room} />
          <ConfirmButton
            label="เปลี่ยนรหัสห้อง"
            confirmLabel="แตะอีกครั้ง ทุกคนต้องใส่รหัสใหม่"
            disabled={busy}
            onConfirm={() => void run(onChangeCode())}
            className="btn-text text-rose"
          />
        </div>

        <PushSwitch key={room.inviteCode} meId={me.id} inviteCode={room.inviteCode} />

        <section>
          <h2 className="mb-2 px-1 font-medium">คนในห้อง {active.length} คน</h2>
          <ul className="sheet divide-y-2 divide-milk">
            {active.map((m) => (
              <li key={m.id}>
                <button
                  onClick={() => onOpen({ page: 'member', memberId: m.id })}
                  className="flex w-full items-center gap-3 py-3 text-left text-lg"
                >
                  <Coin member={m} />
                  <span className="min-w-0 flex-1 break-words">
                    {m.name} {m.id === me.id && <span className="text-sm text-soft">(ฉัน)</span>}
                  </span>
                  <Icon name="next" className="size-5 text-soft" />
                </button>
              </li>
            ))}
          </ul>
        </section>

        {removed.length > 0 && (
          <section>
            <h2 className="mb-2 px-1 font-medium">ออกจากห้องแล้ว</h2>
            <ul className="sheet divide-y-2 divide-milk">
              {removed.map((m) => (
                <li key={m.id} className="flex items-center justify-between gap-3">
                  <span className="min-w-0 text-lg break-words text-soft">{m.name}</span>
                  <button
                    disabled={busy}
                    onClick={() => void run(onRestore(m))}
                    className="min-h-14 shrink-0 text-sm underline decoration-pig decoration-2 underline-offset-4 disabled:opacity-60"
                  >
                    ให้กลับเข้าห้อง
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}

        <div className="grid gap-2">
          <button onClick={onLeave} className="btn btn-line">
            ไปห้องอื่นหรือสร้างห้องใหม่
          </button>
          <button disabled={busy} onClick={() => void run(onChangeMe())} className="btn-text">
            ฉันไม่ใช่ {me.name}
          </button>
        </div>
      </div>
    </main>
  )
}
