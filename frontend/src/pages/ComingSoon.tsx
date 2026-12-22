/** Holds the place of a page until its own task in V10. */
export function ComingSoon({ title }: { title: string }) {
  return (
    <>
      <h1 className="text-3xl font-bold tracking-tight">{title}</h1>
      <p className="mt-2 text-muted-foreground">Bu sayfa hazırlanıyor.</p>
    </>
  )
}
