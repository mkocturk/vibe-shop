import { fireEvent, render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'
import { ProductPhoto } from '@/components/ProductPhoto'

test('a photo that cannot be loaded leaves the grey box, and another photo is shown again', () => {
  const { rerender } = render(<ProductPhoto url="/a" name="Kalem" />)
  expect(screen.getByRole('img', { name: 'Kalem' })).toHaveAttribute('src', '/a')
  fireEvent.error(screen.getByRole('img'))
  expect(screen.queryByRole('img')).not.toBeInTheDocument()
  rerender(<ProductPhoto url="/b" name="Kalem" />)
  expect(screen.getByRole('img', { name: 'Kalem' })).toHaveAttribute('src', '/b')
  rerender(<ProductPhoto url={null} name="Kalem" />)
  expect(screen.queryByRole('img')).not.toBeInTheDocument()
})
