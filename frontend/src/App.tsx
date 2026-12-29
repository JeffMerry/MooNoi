import { useCallback, useEffect, useState } from 'react'
import { api, RoomExpired, setToken, type RoomInfo } from './api'
import Room from './Room'
import { turnPushOff } from './push'
import {
  closeRoom,
  forgetRoom,
  lastRoom,
  refreshRoom,
  rememberRoom,
  takeInviteCode,
  takeRoomLink,
  type SavedRoom,
} from './session'
import Welcome from './Welcome'
import WhoAmI from './WhoAmI'

takeRoomLink()
const linkCode = takeInviteCode()
const firstRoom = linkCode ? null : lastRoom()
if (firstRoom) setToken(firstRoom.token)

export default function App() {
  const [saved, setSaved] = useState<SavedRoom | null>(firstRoom)
  const [visit, setVisit] = useState(0) // เพิ่มทุกครั้งที่เข้าห้อง ให้เริ่มหน้าห้องใหม่
  const [inviteCode, setInviteCode] = useState(linkCode)

  useEffect(() => {
    // กดลิงก์ชวนตอนเปิดเว็บค้างอยู่ เบราว์เซอร์เปลี่ยนแค่ส่วนหลัง # ต้องโหลดใหม่เอง
    function onHash() {
      if (location.hash.startsWith('#join=')) location.reload()
    }
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  useEffect(() => {
    // แตะแจ้งเตือนตอนเปิดเว็บค้างอยู่ ถ้าเป็นห้องอื่นให้สลับไป ห้องเดิมจะโหลดยอดใหม่เอง
    function onMessage(event: MessageEvent<{ roomId: number }>) {
      if (event.data.roomId === saved?.id) return
      history.replaceState(null, '', `/#room=${event.data.roomId}`)
      location.reload()
    }
    navigator.serviceWorker?.addEventListener('message', onMessage)
    return () => navigator.serviceWorker?.removeEventListener('message', onMessage)
  }, [saved?.id])

  function update(room: SavedRoom) {
    setToken(room.token)
    rememberRoom(room)
    setSaved(room)
  }

  function enter(room: SavedRoom) {
    history.replaceState(null, '')
    setInviteCode('') // ใช้ไปแล้ว
    setVisit((n) => n + 1)
    update(room)
  }

  // askCode = ไปหน้าใส่รหัสเลย
  function leave(askCode = false) {
    closeRoom()
    history.replaceState(askCode ? { view: { page: 'join' } } : null, '')
    setSaved(null)
  }

  if (!saved) return <Welcome inviteCode={inviteCode} onEnter={enter} />
  return <RoomGate key={visit} saved={saved} onEnter={enter} onUpdate={update} onLeave={leave} />
}

type GateProps = {
  saved: SavedRoom
  onEnter: (room: SavedRoom) => void
  onUpdate: (room: SavedRoom) => void // เหมือน onEnter แต่อยู่หน้าเดิม
  onLeave: (askCode?: boolean) => void
}

// RoomGate โหลดข้อมูลห้อง และให้เลือกว่าเป็นใครก่อนเข้าไปข้างใน
function RoomGate({ saved, onEnter, onUpdate, onLeave }: GateProps) {
  const [info, setInfo] = useState<RoomInfo | null>(null)
  const [error, setError] = useState('')
  const [expired, setExpired] = useState(false)
  const { token } = saved

  const reload = useCallback(
    () =>
      api<RoomInfo>('/api/room').then((room) => {
        refreshRoom(token, room.id, room.name)
        setInfo({ ...room, members: room.members.map((m, i) => ({ ...m, tone: i })) })
      }),
    [token],
  )

  useEffect(() => {
    reload().catch((e: Error) => {
      if (e instanceof RoomExpired) setExpired(true)
      else setError(e.message)
    })
  }, [reload])

  const expire = useCallback(() => setExpired(true), [])

  async function forget() {
    await turnPushOff().catch(() => {}) // ห้องหมดอายุหรือเน็ตหลุดก็ยังเอาออกได้
    forgetRoom(token)
    onLeave()
  }

  if (expired) {
    return (
      <main className="mx-auto grid max-w-md gap-3 p-5">
        <h1 className="text-xl font-medium">ห้อง {info?.name ?? saved.name} เปลี่ยนรหัสแล้ว</h1>
        <p className="mb-3">ขอรหัสใหม่จากเพื่อนในห้อง ข้อมูลในห้องยังอยู่ครบ</p>
        <button onClick={() => onLeave(true)} className="btn btn-rose">
          ใส่รหัสใหม่
        </button>
        <button onClick={() => onLeave()} className="btn btn-line">
          ไปห้องอื่น
        </button>
        <button onClick={() => void forget()} className="btn-text">
          เอาห้องนี้ออกจากเครื่อง
        </button>
      </main>
    )
  }

  if (!info) {
    if (!error) return <p className="p-5 text-soft">กำลังโหลด...</p>
    return (
      <main className="mx-auto grid max-w-md gap-3 p-5">
        <p role="alert" className="text-lg text-rose">
          เปิดห้อง {saved.name} ไม่ได้ {error}
        </p>
        <button onClick={() => location.reload()} className="btn btn-rose">
          ลองใหม่
        </button>
        <button onClick={() => onLeave()} className="btn btn-line">
          ไปห้องอื่น
        </button>
        <button onClick={() => void forget()} className="btn-text">
          เอาห้องนี้ออกจากเครื่อง
        </button>
      </main>
    )
  }

  const me = info.members.find((m) => m.id === saved.meId && !m.removed)
  const become = (meId: number) => onEnter({ ...saved, id: info.id, name: info.name, meId })

  if (!me) {
    return (
      <WhoAmI
        room={info}
        onChoose={become}
        onAdded={async (id) => {
          await reload()
          become(id)
        }}
        onLeave={() => onLeave()}
      />
    )
  }

  return (
    <Room
      me={me}
      room={info}
      reloadRoom={reload}
      onChangeMe={() => become(0)}
      onLeave={() => onLeave()}
      onNewToken={(next) => onUpdate({ ...saved, id: info.id, name: info.name, token: next })}
      onExpired={expire}
      onRemovedMe={() => void forget()}
    />
  )
}
