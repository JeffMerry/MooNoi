import { useState } from 'react'
import { api, type RoomInfo } from './api'
import Coin from './Coin'
import Icon from './Icon'
import PageHeader from './PageHeader'
import TextField from './TextField'

type Props = {
  room: RoomInfo
  onAdded: (id: number) => Promise<void>
  onChoose: (id: number) => void
  onLeave: () => void
}

// เข้าห้องแล้ว แต่เครื่องนี้ยังไม่รู้ว่าเป็นใคร
export default function WhoAmI({ room, onAdded, onChoose, onLeave }: Props) {
  const members = room.members.filter((m) => !m.removed)
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  async function add() {
    setSaving(true)
    setError('')
    try {
      const { id } = await api<{ id: number }>('/api/members', {
        method: 'POST',
        body: JSON.stringify({ name }),
      })
      await onAdded(id)
    } catch (e) {
      setError((e as Error).message)
      setSaving(false)
    }
  }

  return (
    <main className="mx-auto max-w-md pb-8">
      <PageHeader title={`ห้อง ${room.name}`} onBack={onLeave} />

      <form
        className="grid gap-3 px-5 py-2"
        onSubmit={(e) => {
          e.preventDefault()
          void add()
        }}
      >
        <TextField
          label="เพิ่งเข้าห้องนี้ครั้งแรก"
          value={name}
          onChange={setName}
          placeholder="ชื่อเล่นของคุณ"
        />
        {error && (
          <p role="alert" className="text-rose">
            {error}
          </p>
        )}
        <button disabled={saving} className="btn btn-rose">
          {saving ? 'กำลังเข้าห้อง...' : 'เข้าห้อง'}
        </button>
      </form>

      {members.length > 0 && (
        <section className="px-5 pt-7">
          <h2 className="mb-2">เคยอยู่ในห้องนี้แล้ว แตะชื่อของคุณ</h2>
          <div className="sheet grid divide-y-2 divide-milk">
            {members.map((m) => (
              <button
                key={m.id}
                onClick={() => onChoose(m.id)}
                className="flex items-center gap-3 py-3 text-left text-lg"
              >
                <Coin member={m} />
                <span className="min-w-0 flex-1 break-words">{m.name}</span>
                <Icon name="next" className="size-5 text-soft" />
              </button>
            ))}
          </div>
        </section>
      )}
    </main>
  )
}
