import type { InputHTMLAttributes } from 'react'

export const inputClass =
  'mt-1 block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 font-normal focus:border-emerald-600 focus:outline-2 focus:outline-emerald-600/30'

export default function Field({
  label,
  ...input
}: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="block text-sm font-medium">
      {label}
      <input required className={inputClass} {...input} />
    </label>
  )
}
