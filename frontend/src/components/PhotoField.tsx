import { useRef } from 'react'
import { ProductPhoto } from '@/components/ProductPhoto'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** The photo of a product, cropped as on its card in the shop, with the buttons to choose and remove it.
 * url is the photo to show, if there is one. opening is true while a chosen file is being opened. */
export function PhotoField({
  url,
  opening,
  disabled,
  problem,
  onChoose,
  onRemove,
}: {
  url: string | null
  opening: boolean
  disabled: boolean
  problem: string | undefined
  onChoose: (file: File) => void
  onRemove: () => void
}) {
  const input = useRef<HTMLInputElement>(null)
  const chooseButton = useRef<HTMLButtonElement>(null)
  return (
    <div role="group" aria-labelledby="product-photo" className="flex flex-col gap-2">
      <span id="product-photo" className="text-sm font-medium">
        Fotoğraf
      </span>
      <ProductPhoto
        url={url}
        name="Ürünün fotoğrafı"
        className={cn('aspect-[1.58] w-full rounded-lg border transition-opacity', opening && 'opacity-50')}
      />
      <input
        ref={input}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        className="hidden"
        onChange={(event) => {
          const file = event.target.files?.[0]
          event.target.value = '' // so that choosing the same file again is a change too
          if (file) onChoose(file)
        }}
      />
      <div className="flex gap-2">
        <Button
          ref={chooseButton}
          variant="outline"
          disabled={disabled}
          aria-describedby={problem && 'product-photo-problem'}
          onClick={() => input.current?.click()}
        >
          {url ? 'Değiştir' : 'Fotoğraf seç'}
        </Button>
        {url && (
          <Button
            variant="ghost"
            disabled={disabled}
            className="text-destructive hover:text-destructive"
            onClick={() => {
              onRemove()
              chooseButton.current?.focus() // this button goes away
            }}
          >
            Kaldır
          </Button>
        )}
      </div>
      {problem && (
        <p id="product-photo-problem" role="alert" className="text-xs text-destructive">
          {problem}
        </p>
      )}
    </div>
  )
}
