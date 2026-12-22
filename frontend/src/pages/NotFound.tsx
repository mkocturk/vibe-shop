import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'

export function NotFound({ title = 'Sayfa bulunamadı' }: { title?: string }) {
  return (
    <div className="flex flex-col items-center gap-6 py-24 text-center">
      <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
      <Link to="/" className={buttonVariants({ size: 'lg' })}>
        Ürünlere dön
      </Link>
    </div>
  )
}
