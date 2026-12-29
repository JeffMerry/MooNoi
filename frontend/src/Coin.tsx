import type { Member } from './api'

const tones = ['#ffcf5c', '#9ccfff', '#8fdcb8', '#cfb6f7', '#ffb08a', '#d5e27a']

// สระหน้าไม่ใช่ตัวแรกของคำ เช่น "เจฟ" ใช้ จ
function initial(name: string) {
  return [...name.trim().replace(/^[เแโใไ]+/, '')][0]?.toUpperCase() ?? '?'
}

// เหรียญประจำตัวของแต่ละคน สีเดิมทุกหน้า
export default function Coin({ member }: { member?: Member }) {
  return (
    <span
      aria-hidden="true"
      style={{ backgroundColor: tones[(member?.tone ?? 0) % tones.length] }}
      className="grid size-11 shrink-0 place-items-center rounded-full border-[2.5px] border-ink text-lg leading-none font-medium text-ink"
    >
      {initial(member?.name ?? '')}
    </span>
  )
}
