import { SelectHTMLAttributes } from 'react'

interface InlineSelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  options: { value: string; label: string }[]
}

export function InlineSelect({ options, ...props }: InlineSelectProps) {
  return (
    <select className="form-input" style={{ width: 'auto', padding: '4px 8px' }} {...props}>
      {options.map(opt => <option key={opt.value} value={opt.value}>{opt.label}</option>)}
    </select>
  )
}
