import { SelectHTMLAttributes } from 'react'

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label: string
  options: { value: string; label: string }[]
}

export function Select({ label, id, options, ...props }: SelectProps) {
  return (
    <div className="form-group">
      <label htmlFor={id}>{label}</label>
      <select id={id} className="form-input" {...props}>
        {options.map(opt => <option key={opt.value} value={opt.value}>{opt.label}</option>)}
      </select>
    </div>
  )
}
