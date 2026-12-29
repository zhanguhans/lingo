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
import { describe, expect, test } from 'vitest'

import { isValidLogoReference } from '../logo-url'

describe('site logo reference validation', () => {
  test.each([
    '',
    '/lingo-mark.svg',
    '/lingo-logo.png',
    '/branding/lingo.svg?version=2',
    'https://cdn.example.com/lingo.svg',
    'http://localhost:3000/lingo.svg',
  ])('accepts "%s"', (value) => {
    expect(isValidLogoReference(value)).toBe(true)
  })

  test.each([
    'lingo.svg',
    '//cdn.example.com/lingo.svg',
    'javascript:alert(1)',
    'ftp://cdn.example.com/lingo.svg',
  ])('rejects "%s"', (value) => {
    expect(isValidLogoReference(value)).toBe(false)
  })
})
