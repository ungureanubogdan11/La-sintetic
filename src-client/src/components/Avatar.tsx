import { useState } from 'react'

const SIZES = {
  sm: 'size-7 text-xs',
  lg: 'size-24 text-2xl',
}

export default function Avatar({ name, url, size }: { name: string; url: string | null; size: keyof typeof SIZES }) {
  const [failedUrl, setFailedUrl] = useState<string | null>(null)
  const className = `${SIZES[size]} shrink-0 rounded-full`

  if (url && url !== failedUrl) {
    return <img src={url} alt="" className={`${className} object-cover`} onError={() => setFailedUrl(url)} />
  }
  return (
    <span
      aria-hidden="true"
      className={`${className} inline-flex items-center justify-center bg-emerald-100 font-medium text-emerald-800`}
    >
      {[...name.trim()][0]?.toUpperCase()}
    </span>
  )
}
