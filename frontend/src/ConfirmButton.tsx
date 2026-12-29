import { useState } from 'react'

type Props = {
  label: string
  confirmLabel: string
  className: string
  disabled?: boolean
  onConfirm: () => void
}

// ปุ่มสำหรับสิ่งที่ย้อนกลับไม่ได้ ต้องแตะสองครั้ง กันนิ้วพลาด
export default function ConfirmButton({
  label,
  confirmLabel,
  className,
  disabled,
  onConfirm,
}: Props) {
  const [asking, setAsking] = useState(false)

  return (
    <button
      type="button"
      disabled={disabled}
      className={className}
      onBlur={() => setAsking(false)}
      onClick={() => {
        if (asking) onConfirm()
        setAsking(!asking)
      }}
    >
      {asking ? confirmLabel : label}
    </button>
  )
}
