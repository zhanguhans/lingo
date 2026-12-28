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
import { useQuery } from '@tanstack/react-query'
import { useCallback } from 'react'

import { getEmailVerificationCaptcha } from '../api'

export function useImageCaptcha(enabled: boolean) {
  const query = useQuery({
    queryKey: ['email-verification-captcha'],
    enabled,
    retry: false,
    staleTime: 0,
    gcTime: 0,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    queryFn: async () => {
      const response = await getEmailVerificationCaptcha()
      if (
        !response?.success ||
        !response.data?.captcha_id ||
        !response.data.image
      ) {
        throw new Error('Invalid image verification challenge')
      }
      return response.data
    },
  })
  const refresh = useCallback(async () => {
    await query.refetch()
  }, [query])

  return {
    challenge: query.isError ? null : (query.data ?? null),
    hasError: query.isError,
    isLoading: query.isFetching,
    refresh,
  }
}
