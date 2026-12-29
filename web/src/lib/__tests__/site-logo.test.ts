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
import { describe, expect, it } from 'vitest'

import { getCompactSiteLogo, logoIncludesWordmark } from '../site-logo'

describe('site logo selection', () => {
  it.each([
    '/lingo-logo.png',
    '/lingo-mark.svg',
    '/lingo-logo.png?v=2#brand',
    `${window.location.origin}/lingo-logo.png`,
  ])('uses the compact asset for the built-in logo %s', (logo) => {
    expect(logoIncludesWordmark(logo)).toBe(true)
    expect(getCompactSiteLogo(logo)).toBe('/lingo-mark-icon.png')
  })

  it.each([
    'https://cdn.example.org/lingo-logo.png',
    '//cdn.example.org/lingo-mark.svg',
    'https://cdn.example.org/lingo-logo.png?v=2',
    '/custom-logo.png',
    'data:image/png;base64,abc',
    '',
  ])('preserves the custom logo %s', (logo) => {
    expect(logoIncludesWordmark(logo)).toBe(false)
    expect(getCompactSiteLogo(logo)).toBe(logo)
  })

  it('does not treat an absent logo as a built-in wordmark', () => {
    expect(logoIncludesWordmark(null)).toBe(false)
    expect(logoIncludesWordmark(undefined)).toBe(false)
  })
})
