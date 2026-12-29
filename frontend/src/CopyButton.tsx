import { useState } from 'react'

// วางใน grid 2 ช่อง ถ้าคัดลอกไม่ได้จะมีช่องข้อความเต็มแถวให้คัดลอกเอง
export default function CopyButton({ label, text }: { label: string; text: string }) {
  const [state, setState] = useState<'idle' | 'copied' | 'manual'>('idle')

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setState('copied')
      setTimeout(() => setState((s) => (s === 'copied' ? 'idle' : s)), 2500)
    } catch {
      // เบราว์เซอร์ในแอปอย่าง IG อาจไม่ให้คัดลอกเอง ให้ผู้ใช้กดค้างคัดลอกแทน
      setState('manual')
    }
  }

  return (
    <>
      <button type="button" onClick={copy} className="btn btn-line px-2 text-base">
        <span role="status">{state === 'copied' ? 'คัดลอกแล้ว' : label}</span>
      </button>
      {state === 'manual' && (
        <label className="order-last col-span-2 grid gap-1">
          คัดลอกให้ไม่ได้ กดค้างที่ข้อความแล้วเลือกคัดลอก
          <textarea
            readOnly
            value={text}
            rows={text.split('\n').length}
            onFocus={(e) => e.target.select()}
            className="rounded-2xl border-2 border-pig bg-white p-3"
          />
        </label>
      )}
    </>
  )
}
