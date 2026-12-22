import { Route, Routes } from 'react-router'
import { Header } from '@/components/Header'
import { NotFound } from '@/pages/NotFound'
import { Products } from '@/pages/Products'

export default function App() {
  return (
    <>
      <Header />
      <main className="mx-auto max-w-6xl px-6 py-8">
        <Routes>
          <Route path="/" element={<Products />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </main>
    </>
  )
}
