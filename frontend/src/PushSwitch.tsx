import { useEffect, useState, type ReactNode } from 'react'
import { pushStatus, pushSupport, turnPushOff, turnPushOn } from './push'
import { showCode } from './session'

type Props = { meId: number; inviteCode: string }

// PushSwitch เปิดปิดแจ้งเตือนของห้องนี้ในเครื่องนี้
export default function PushSwitch({ meId, inviteCode }: Props) {
  const support = pushSupport()
  const [status, setStatus] = useState<{ key: string; on: boolean } | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (support !== 'ok') return
    let stale = false
    pushStatus(meId)
      .then((s) => !stale && setStatus(s))
      .catch((e: Error) => !stale && setError(e.message))
    return () => {
      stale = true
    }
  }, [support, meId])

  if (support === 'needsInstall') {
    return (
      <Section>
        <div className="grid gap-2 py-4">
          <p>iPhone ต้องเพิ่มเว็บนี้ไว้ที่หน้าจอโฮมก่อน ถึงจะรับแจ้งเตือนได้</p>
          <ol className="grid list-decimal gap-1 pl-5">
            <li>เปิดเว็บนี้ใน Safari แล้วกดปุ่มแชร์</li>
            <li>เลือก “เพิ่มไปยังหน้าจอโฮม”</li>
            <li>
              เปิดจากไอคอนหมูน้อย เข้าห้องด้วยรหัส{' '}
              <span className="font-medium whitespace-nowrap">{showCode(inviteCode)}</span>{' '}
              แล้วกลับมาเปิดแจ้งเตือนที่หน้านี้
            </li>
          </ol>
          <p className="text-sm text-soft">ถ้าไม่มีเมนูนี้ ให้อัปเดต iPhone เป็น iOS 16.4 ขึ้นไป</p>
        </div>
      </Section>
    )
  }
  if (support === 'none') {
    return (
      <Section>
        <p className="py-4">เบราว์เซอร์นี้รับแจ้งเตือนไม่ได้ ลองเปิดเว็บนี้ใน Chrome</p>
      </Section>
    )
  }
  if (status?.key === '') return null

  const blocked = Notification.permission === 'denied'
  const on = status?.on ?? false

  async function toggle() {
    if (!status) return
    setBusy(true)
    setError('')
    try {
      if (on) await turnPushOff()
      else await turnPushOn(meId, status.key)
      setStatus({ ...status, on: !on })
    } catch (e) {
      setError((e as Error).message)
    }
    setBusy(false)
  }

  return (
    <Section>
      <button
        role="switch"
        aria-checked={on}
        disabled={!status || busy || blocked}
        onClick={() => void toggle()}
        className="flex min-h-16 w-full items-center gap-3 py-3 text-left disabled:opacity-60"
      >
        <span className="min-w-0 flex-1">
          <span className="block text-lg">แจ้งเตือนบนเครื่องนี้</span>
          <span className="block text-sm text-soft">
            {busy ? 'รอสักครู่...' : 'รายการใหม่ การโอนเงิน และค่าประจำที่ถึงกำหนด'}
          </span>
        </span>
        <span
          className={`flex h-8 w-14 shrink-0 rounded-full p-1 transition-colors motion-reduce:transition-none ${on ? 'bg-leaf' : 'bg-soft'}`}
        >
          <span
            className={`size-6 rounded-full bg-white transition-transform motion-reduce:transition-none ${on ? 'translate-x-6' : ''}`}
          />
        </span>
      </button>
      {blocked && (
        <p className="pb-4 text-rose">
          เครื่องนี้ปิดแจ้งเตือนของเว็บไว้ เข้าไปอนุญาตในการตั้งค่าของเครื่องหรือเบราว์เซอร์ก่อน
        </p>
      )}
      {error && !blocked && (
        <p role="alert" className="pb-4 text-rose">
          {error}
        </p>
      )}
    </Section>
  )
}

function Section({ children }: { children: ReactNode }) {
  return (
    <section>
      <h2 className="mb-2 px-1 font-medium">แจ้งเตือน</h2>
      <div className="sheet">{children}</div>
    </section>
  )
}
