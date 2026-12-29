import type { ReactNode } from 'react'

// กล่องที่เป็นตัวหมู ใช้เฉพาะที่มีเงินอยู่ข้างใน
export default function PigCard({ children }: { children: ReactNode }) {
  return (
    <div className="relative pt-6">
      <Ear className="left-7" />
      <Ear className="right-7 -scale-x-100" />
      <div className="relative rounded-[2rem] border-[3px] border-ink bg-pig px-5 py-4">
        {children}
      </div>
    </div>
  )
}

function Ear({ className }: { className: string }) {
  return (
    <span className={`absolute top-0 h-9 w-14 overflow-hidden ${className}`}>
      <svg
        viewBox="0 0 56 36"
        aria-hidden="true"
        className="size-full animate-perk motion-reduce:animate-none"
      >
        <path
          d="M6 40C1 24 2 8 9 3.5C17-1 41 14 51 40Z"
          fill="var(--color-pig)"
          stroke="var(--color-ink)"
          strokeWidth="3"
        />
        <path d="M14 40C10 26 10 15 14 13C20 11 33 23 39 40Z" fill="#ee7f9f" />
      </svg>
    </span>
  )
}
