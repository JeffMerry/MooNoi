type Props = {
  label: string
  value: string
  placeholder: string
  onChange: (value: string) => void
}

export default function TextField({ label, value, placeholder, onChange }: Props) {
  return (
    <label className="grid gap-1">
      {label}
      <input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        autoComplete="off"
        maxLength={30}
        placeholder={placeholder}
        className="field"
      />
    </label>
  )
}
