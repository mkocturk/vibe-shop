import { Link } from 'react-router'
import { AddToCart } from '@/components/AddToCart'
import { ProductPhoto } from '@/components/ProductPhoto'
import { StockBadge } from '@/components/StockBadge'
import type { Product } from '@/lib/api'

export function ProductCard({ product }: { product: Product }) {
  return (
    <li className="relative overflow-hidden rounded-lg border bg-card shadow-xs">
      <ProductPhoto url={product.photo_url} name={product.name} className="aspect-[1.58] w-full border-b" />
      <div className="flex flex-col gap-3 p-5">
        <div className="flex items-start justify-between gap-3">
          <h3 className="min-w-0 font-semibold wrap-anywhere">
            {/* The link covers the whole card, except the button. */}
            <Link to={`/urunler/${product.id}`} className="after:absolute after:inset-0">
              {product.name}
            </Link>
          </h3>
          <StockBadge inStock={product.in_stock} />
        </div>
        <p className="text-xl font-semibold tracking-tight">{product.price_text}</p>
        <AddToCart product={product} quantity={1} className="relative z-10" />
      </div>
    </li>
  )
}
