import type { RoomInfo } from './api'
import CopyButton from './CopyButton'
import { inviteLink, showCode } from './session'

export default function InviteCard({ room }: { room: RoomInfo }) {
  const code = showCode(room.inviteCode)
  const text = `มาหารค่าใช้จ่ายกันในห้อง “${room.name}”\nรหัสเข้าห้อง ${code}\n${inviteLink(room.inviteCode)}`

  return (
    <section className="rounded-3xl bg-white px-4 py-5 text-center">
      <h2>รหัสเข้าห้อง</h2>
      <p className="py-1 text-[2.6rem] leading-tight font-semibold tracking-wide select-all">
        {code}
      </p>
      <p className="mb-4 text-sm text-soft">ใครมีรหัสนี้ก็เข้าห้องได้ ส่งให้เฉพาะเพื่อน</p>
      <div className="grid grid-cols-2 gap-2">
        <CopyButton label="คัดลอกรหัส" text={code} />
        {'share' in navigator ? (
          <button
            // ผู้ใช้ปิดหน้าต่างแชร์เองก็ถือว่า error จึงไม่ต้องแจ้ง
            onClick={() => navigator.share({ text }).catch(() => {})}
            className="btn btn-rose px-2 text-base"
          >
            ส่งให้เพื่อน
          </button>
        ) : (
          <CopyButton label="คัดลอกคำชวน" text={text} />
        )}
      </div>
    </section>
  )
}
