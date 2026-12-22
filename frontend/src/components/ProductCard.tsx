import { ShoppingCart } from 'lucide-react'
import { ProductPhoto } from '@/components/ProductPhoto'
import { StockBadge } from '@/components/StockBadge'
import { Button } from '@/components/ui/button'
import type { Product } from '@/lib/api'

export function ProductCard({ product }: { product: Product }) {
  return (
    <li className="overflow-hidden rounded-lg border bg-card shadow-xs">
      <ProductPhoto id={product.id} name={product.name} className="aspect-[1.58] w-full border-b" />
      <div className="flex flex-col gap-3 p-5">
        <div className="flex items-start justify-between gap-3">
          <h3 className="min-w-0 font-semibold wrap-anywhere">{product.name}</h3>
          <StockBadge inStock={product.in_stock} />
        </div>
        <p className="text-xl font-semibold tracking-tight">{product.price_text}</p>
        {product.in_stock ? (
          <Button size="lg">
            <ShoppingCart aria-hidden />
            Sepete ekle
          </Button>
        ) : (
          <Button size="lg" variant="outline" disabled>
            Stokta yok
          </Button>
        )}
      </div>
    </li>
  )
}
