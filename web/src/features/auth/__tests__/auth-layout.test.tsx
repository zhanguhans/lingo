/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen, within } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { AuthLayout } from '../auth-layout'

vi.mock('@/hooks/use-system-config', () => ({
  useSystemConfig: () => ({
    systemName: 'Lingo',
    logo: '/lingo-logo.png',
    loading: false,
  }),
}))

async function renderAuthLayout() {
  const router = createRouter({
    routeTree: createRootRoute({
      component: () => (
        <AuthLayout>
          <h2>Sign in</h2>
        </AuthLayout>
      ),
    }),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })
  render(<RouterProvider router={router} />)
  await screen.findByRole('heading', { level: 2, name: 'Sign in' })
}

it('keeps auth content in one main area with a branded home link', async () => {
  await renderAuthLayout()

  const main = screen.getByRole('main')
  const homeLink = within(main).getByRole('link', { name: 'Go to home' })
  expect(homeLink).toHaveAttribute('href', '/')
  expect(homeLink.querySelector('img')).toHaveAttribute(
    'src',
    '/lingo-logo.png'
  )
  expect(within(homeLink).queryByText('Lingo')).not.toBeInTheDocument()
  expect(
    within(main).getByRole('heading', { level: 2, name: 'Sign in' })
  ).toBeVisible()
})

it('shows the product context alongside the auth form', async () => {
  await renderAuthLayout()

  const highlights = screen.getByRole('complementary')
  expect(
    within(highlights).getByText('One workspace for your AI models.')
  ).toBeVisible()
  expect(within(highlights).getByText('Unified API access')).toBeVisible()
  expect(within(highlights).getByText('Usage and billing')).toBeVisible()
  expect(within(highlights).getByText('Secure accounts')).toBeVisible()
})
