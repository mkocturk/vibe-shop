import { XIcon } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { LoadFailed } from '@/components/Messages'
import { Button } from '@/components/ui/button'
import { Dialog, DialogClose, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { useAuth } from '@/lib/useAuth'
import { useLoad } from '@/lib/useLoad'

/** Keycloak's own login form, in a frame over the page. The password goes to Keycloak and never through our code. */
export function LoginDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  return (
    <Dialog open={open} onOpenChange={(next) => next || onClose()}>
      <DialogContent showCloseButton={false} className="max-h-[calc(100%-2rem)] overflow-y-auto p-2 sm:max-w-md">
        <DialogTitle className="sr-only">Giriş</DialogTitle>
        <LoginForm onClose={onClose} />
        <DialogClose
          render={<Button variant="ghost" size="icon" aria-label="Kapat" className="absolute top-2 right-2" />}
        >
          <XIcon aria-hidden />
        </DialogClose>
      </DialogContent>
    </Dialog>
  )
}

function LoginForm({ onClose }: { onClose: () => void }) {
  const { auth } = useAuth()
  const url = useLoad(auth.loginUrl)
  const frame = useRef<HTMLIFrameElement>(null)
  const [height, setHeight] = useState(420)

  const finish = useCallback(async () => {
    await auth.refresh()
    onClose()
  }, [auth, onClose])

  // After the login Keycloak sends the frame to silent-check-sso.html, which tells us with a message.
  // The code in it is not used: refresh() gets its own from the session that is open now.
  useEffect(() => {
    function onMessage(event: MessageEvent) {
      if (event.origin !== location.origin || !frame.current || event.source !== frame.current.contentWindow) return
      finish()
    }
    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  }, [finish])

  // Runs for each form Keycloak shows. The frame has our own address, so we can reach into it.
  function onLoad() {
    const page = frame.current?.contentDocument
    if (!page) return
    const content = page.querySelector('.pf-v5-c-login')
    if (content) setHeight(content.scrollHeight) // login and registration differ in height
    page.getElementById('username')?.focus()
    // Keys pressed in a frame do not reach the dialog.
    page.addEventListener('keydown', (event) => event.key === 'Escape' && onClose())
  }

  if (url.state === 'failed') {
    return <LoadFailed message="Giriş şu an yapılamıyor, birazdan tekrar dene" onRetry={url.retry} />
  }
  return (
    <iframe
      ref={frame}
      title="Giriş formu"
      src={url.state === 'ready' ? url.data : undefined}
      onLoad={onLoad}
      style={{ height }}
      className="w-full"
    />
  )
}
