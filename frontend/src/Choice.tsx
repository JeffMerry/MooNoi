import type { Member } from './api'
import Coin from './Coin'

type Props = {
  type: 'radio' | 'checkbox'
  group?: string // ชื่อกลุ่มของ radio ที่เลือกได้อันเดียว
  name: string
  member?: Member // ถ้าเป็นตัวเลือกคน แสดงเหรียญด้วย
  checked: boolean
  onChange: () => void
}

// ปุ่มตัวเลือก ข้างในเป็น radio/checkbox จริงที่ซ่อนไว้ แตะตรงไหนของปุ่มก็ได้
export default function Choice({ type, group, name, member, checked, onChange }: Props) {
  return (
    <label
      className={`relative flex min-h-14 cursor-pointer items-center justify-center rounded-2xl border-2 border-pig bg-white px-2 text-center transition-colors has-checked:border-ink has-checked:bg-ink has-checked:text-white has-focus-visible:outline-3 has-focus-visible:outline-offset-2 has-focus-visible:outline-rose motion-reduce:transition-none ${
        member ? 'flex-col gap-1 py-3' : 'gap-2 text-lg'
      }`}
    >
      <input type={type} name={group} checked={checked} onChange={onChange} className="sr-only" />
      {member && <Coin member={member} />}
      <span className="max-w-full min-w-0 break-words">
        {checked && <span aria-hidden="true">✓ </span>}
        {name}
      </span>
    </label>
  )
}
