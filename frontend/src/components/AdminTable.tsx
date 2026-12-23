import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** A row in the body of an AdminTable. The current one is what is open beside the table. With onClick, the whole row can be clicked. */
export function AdminRow({ current, onClick, children }: { current: boolean; onClick?: () => void; children: ReactNode }) {
  return (
    <tr onClick={onClick} className={cn(onClick && 'cursor-pointer hover:bg-muted', current && 'bg-muted')}>
      {children}
    </tr>
  )
}

/** The table of an admin page. children are its rows, and top is what stands above it in the same box.
 * instead takes the place of the table, for example when there is nothing to list. tight is for many columns. */
export function AdminTable({
  headings,
  busy,
  top,
  instead,
  tight = false,
  children,
}: {
  headings: string[]
  busy: boolean
  top?: ReactNode
  instead?: ReactNode
  tight?: boolean
  children?: ReactNode
}) {
  return (
    <div className="overflow-hidden rounded-lg border bg-card shadow-xs">
      {top && <div className="border-b p-5">{top}</div>}
      {instead ?? (
        <div className="overflow-x-auto">
          <table
            aria-busy={busy}
            className={cn(
              'w-full text-sm whitespace-nowrap transition-opacity aria-busy:opacity-50 [&_td]:py-4 [&_th]:py-3',
              tight ? '[&_:is(td,th)]:px-2' : '[&_:is(td,th)]:px-3',
              '[&_:is(td,th):first-child]:pl-5 [&_:is(td,th):last-child]:pr-5',
            )}
          >
            <thead className="border-b bg-neutral-50 text-left text-muted-foreground">
              <tr>
                {headings.map((name) => (
                  <th key={name} className="font-medium">
                    {name}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y">{children}</tbody>
          </table>
        </div>
      )}
    </div>
  )
}

/** The buttons at the end of a row. name is what the row is about. */
export function RowActions({ name, onEdit, onDelete }: { name: string; onEdit: () => void; onDelete?: () => void }) {
  return (
    <div className="flex items-center gap-2">
      <Button variant="outline" aria-label={`Düzenle: ${name}`} onClick={onEdit}>
        Düzenle
      </Button>
      {onDelete && (
        <Button variant="ghost" aria-label={`Sil: ${name}`} onClick={onDelete} className="text-destructive hover:text-destructive">
          Sil
        </Button>
      )}
    </div>
  )
}
