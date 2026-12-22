import { ImageIcon } from 'lucide-react'
import defter from '@/assets/defter.webp'
import kupa from '@/assets/kupa.webp'
import tisort from '@/assets/tisort.webp'
import { cn } from '@/lib/utils'

// The API has no photos. The three sample products get theirs here, by product number.
const photos: Record<number, string> = { 1: tisort, 2: kupa, 3: defter }

export function ProductPhoto({ id, name, className }: { id: number; name: string; className?: string }) {
  const photo = photos[id]
  if (photo) return <img src={photo} alt={name} className={cn('object-cover', className)} />
  return (
    <div className={cn('flex items-center justify-center bg-neutral-100 text-neutral-400', className)}>
      <ImageIcon aria-hidden className="size-1/6" />
    </div>
  )
}
