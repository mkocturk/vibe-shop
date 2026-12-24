import { ImageIcon } from 'lucide-react'
import { useState } from 'react'
import { cn } from '@/lib/utils'

/** A grey box when there is no photo, or when it cannot be loaded. What does not fit is cropped around the middle.
 * className gives the size. With an empty name, the photo only decorates. */
export function ProductPhoto({ url, name, className }: { url: string | null; name: string; className?: string }) {
  const [failed, setFailed] = useState<string>()
  if (url && url !== failed) return <img src={url} alt={name} onError={() => setFailed(url)} className={cn('object-cover', className)} />
  return (
    <div className={cn('flex items-center justify-center bg-neutral-100 text-neutral-400', className)}>
      <ImageIcon aria-hidden className="size-1/6 min-h-4 min-w-4" />
    </div>
  )
}
