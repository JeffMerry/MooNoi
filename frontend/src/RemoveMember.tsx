import { useState } from 'react'
import { api, type Member } from './api'
import ConfirmButton from './ConfirmButton'

type Props = {
  member: Member
  isMe: boolean
  hasDebt: boolean
  hasMissingBill: boolean
  onRemoved: () => void
}

export default function RemoveMember({ member, isMe, hasDebt, hasMissingBill, onRemoved }: Props) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function remove() {
    setBusy(true)
    setError('')
    try {
      await api(`/api/members/${member.id}`, { method: 'DELETE' })
      onRemoved()
    } catch (e) {
      setError((e as Error).message)
      setBusy(false)
    }
  }

  return (
    <section className="mt-8 grid gap-2">
      <h2 className="text-lg font-medium">{isMe ? 'ออกจากห้อง' : 'เอาออกจากห้อง'}</h2>
      {hasDebt ? (
        <p className="text-soft">ยังมียอดค้างอยู่ จ่ายและยืนยันให้ครบก่อนถึงจะเอาออกได้</p>
      ) : (
        <>
          <p className="text-soft">
            รายการเก่ายังอยู่ในประวัติ ให้กลับเข้ามาใหม่ได้
            {hasMissingBill && ' ตอนนี้มีบิลที่ยังไม่ได้กรอกยอด ถ้าต้องหารกับคนนี้ด้วย ให้กรอกก่อน'}
          </p>
          <ConfirmButton
            label={isMe ? 'ออกจากห้องนี้' : `เอา ${member.name} ออกจากห้อง`}
            confirmLabel={isMe ? 'แตะอีกครั้งเพื่อออก' : 'แตะอีกครั้งเพื่อเอาออก'}
            disabled={busy}
            onConfirm={() => void remove()}
            className="btn border-2 border-rose bg-white break-words text-rose"
          />
        </>
      )}
      {error && (
        <p role="alert" className="text-rose">
          {error}
        </p>
      )}
    </section>
  )
}
