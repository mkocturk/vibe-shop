/** The address of the login page that comes back to path afterwards. */
export const loginPath = (path: string) => '/giris?donus=' + encodeURIComponent(path)

/** The page to come back to, from ?donus=. Anyone can write that address, so only pages of this site are accepted. */
export function returnPath(search: string) {
  const wanted = new URLSearchParams(search).get('donus') ?? '/'
  if (!wanted.startsWith('/') || !URL.canParse(wanted, location.origin)) return '/'
  const url = new URL(wanted, location.origin)
  if (url.origin !== location.origin || url.pathname.startsWith('//') || url.pathname === '/giris') return '/'
  return url.pathname + url.search
}
