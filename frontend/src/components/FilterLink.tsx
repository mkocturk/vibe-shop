import { Link } from 'react-router'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** One of the buttons above a list that choose what it shows. */
export function FilterLink({ to, current, children }: { to: string; current: boolean; children: string }) {
  return (
    <Link
      to={to}
      aria-current={current || undefined}
      // cn, since both the base style and the outline variant set the color of the border.
      className={cn(buttonVariants({ variant: current ? 'default' : 'outline' }), !current && 'bg-card')}
    >
      {children}
    </Link>
  )
}
