import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import App from './App'
import { createAuth } from './lib/auth'
import './index.css'

const auth = createAuth()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <App auth={auth} />
    </BrowserRouter>
  </StrictMode>,
)
