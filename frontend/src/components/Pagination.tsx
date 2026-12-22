import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** The first, the last and the pages next to the current one. 0 stands for the pages left out, if they are more than one. */
function pagesToShow(page: number, count: number) {
  const shown: number[] = []
  for (let n = 1; n <= count; n++) {
    if (n === 1 || n === count || Math.abs(n - page) <= 1) shown.push(n)
    else if (n === 2 && page === 4) shown.push(n)
    else if (n === count - 1 && page === count - 3) shown.push(n)
    else if (shown.at(-1) !== 0) shown.push(0)
  }
  return shown
}

/** Links to the other pages of a list. hrefOf gives the address of a page. */
export function Pagination({
  page,
  count,
  hrefOf,
  onChoose,
}: {
  page: number
  count: number
  hrefOf: (page: number) => string
  onChoose: () => void
}) {
  const look = (current: boolean) => cn(buttonVariants({ variant: current ? 'default' : 'outline' }), 'h-9 min-w-9', !current && 'bg-card')
  const step = (to: number, children: ReactNode) =>
    to >= 1 && to <= count ? (
      <Link to={hrefOf(to)} onClick={onChoose} className={look(false)}>
        {children}
      </Link>
    ) : (
      <span className={cn(look(false), 'pointer-events-none opacity-50')}>{children}</span>
    )

  return (
    <nav aria-label="Sayfalar" className="mt-10">
      <ul className="flex flex-wrap items-center justify-center gap-2">
        <li>{step(page - 1, 'Önceki')}</li>
        {pagesToShow(page, count).map((n, i) => (
          <li key={i}>
            {n === 0 ? (
              '…'
            ) : (
              <Link to={hrefOf(n)} onClick={onChoose} aria-current={n === page ? 'page' : undefined} className={look(n === page)}>
                {n}
              </Link>
            )}
          </li>
        ))}
        <li>{step(page + 1, 'Sonraki')}</li>
      </ul>
    </nav>
  )
}
