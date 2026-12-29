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
export const LINGO_WORDMARK_LOGO = '/lingo-logo.png'
export const LINGO_COMPACT_LOGO = '/lingo-mark-icon.png'

const LEGACY_LINGO_LOGO = '/lingo-mark.svg'

function getLogoPath(logo?: string | null) {
  const value = logo?.trim()
  if (!value) return ''
  try {
    const origin = globalThis.location?.origin
    if (!origin) return ''
    const url = new URL(value, origin)
    return url.origin === origin ? url.pathname : ''
  } catch {
    return ''
  }
}

export function logoIncludesWordmark(logo?: string | null) {
  const path = getLogoPath(logo)
  return path === LINGO_WORDMARK_LOGO || path === LEGACY_LINGO_LOGO
}

export function getCompactSiteLogo(logo: string) {
  return logoIncludesWordmark(logo) ? LINGO_COMPACT_LOGO : logo
}
