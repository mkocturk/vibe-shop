import { Badge } from '@/components/ui/badge'

export function StockBadge({ inStock }: { inStock: boolean }) {
  return inStock ? (
    <Badge className="h-6 bg-green-100 px-2.5 text-green-800">Stokta</Badge>
  ) : (
    <Badge className="h-6 bg-neutral-100 px-2.5 text-neutral-600">Tükendi</Badge>
  )
}
