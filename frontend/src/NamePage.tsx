import { useState, type ReactNode } from 'react'
import { api } from './api'
import PageHeader from './PageHeader'
import TextField from './TextField'

type Props = {
  title: string
  label: string
  name: string
  path: string
  onDone: (message: string) => void
  onBack: () => void
  children?: ReactNode
}

// หน้าเปลี่ยนชื่อ ใช้ทั้งชื่อห้องและชื่อสมาชิก
export default function NamePage({ title, label, name, path, onDone, onBack, children }: Props) {
  const [value, setValue] = useState(name)
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  async function save() {
    setSaving(true)
    setError('')
    try {
      await api(path, { method: 'PUT', body: JSON.stringify({ name: value }) })
      onDone(`เปลี่ยนชื่อเป็น ${value.trim()} แล้ว`)
    } catch (e) {
      setError((e as Error).message)
      setSaving(false)
    }
  }

  return (
    <main className="mx-auto min-h-dvh max-w-md">
      <PageHeader title={title} onBack={onBack} />

      <div className="px-5 pt-2">
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            void save()
          }}
        >
          <TextField label={label} value={value} onChange={setValue} placeholder={name} />
          {error && (
            <p role="alert" className="text-rose">
              {error}
            </p>
          )}
          <button disabled={saving} className="btn btn-rose">
            {saving ? 'กำลังบันทึก...' : 'บันทึกชื่อ'}
          </button>
        </form>

        {children}
      </div>
    </main>
  )
}
