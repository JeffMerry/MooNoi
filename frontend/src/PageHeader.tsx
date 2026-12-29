import type { ReactNode } from 'react'
import Icon from './Icon'

type Props = {
  title: ReactNode
  onBack: () => void
  cancel?: boolean // หน้าที่กรอกอยู่ ใช้กากบาทแทนลูกศร
  children?: ReactNode
}

export default function PageHeader({ title, onBack, cancel, children }: Props) {
  return (
    <header className="sticky top-0 z-10 flex min-h-16 items-center gap-1 bg-milk px-2">
      <button
        type="button"
        onClick={onBack}
        aria-label={cancel ? 'ยกเลิก' : 'กลับ'}
        className="grid size-12 shrink-0 place-items-center rounded-full active:bg-blush"
      >
        <Icon name={cancel ? 'close' : 'back'} />
      </button>
      <h1 className="min-w-0 truncate text-xl font-medium">{title}</h1>
      {children}
    </header>
  )
}
