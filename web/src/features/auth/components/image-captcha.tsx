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
import { RefreshCw } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'

interface ImageCaptchaProps {
  image?: string
  value: string
  onChange: (value: string) => void
  onRefresh: () => void
  isLoading: boolean
  hasError: boolean
  disabled?: boolean
}

export function ImageCaptcha(props: ImageCaptchaProps) {
  const { t } = useTranslation()
  let preview: ReactNode
  if (props.isLoading) {
    preview = <Skeleton className='h-full w-full rounded-none' />
  } else if (props.image) {
    preview = (
      <img
        src={props.image}
        alt={t('Image verification code')}
        className='h-full w-full object-contain'
      />
    )
  } else {
    preview = <RefreshCw className='size-4' aria-hidden='true' />
  }

  return (
    <div className='grid gap-2'>
      <Label htmlFor='sign-up-image-captcha'>
        {t('Image verification code')}
      </Label>
      <div className='grid gap-2 sm:grid-cols-[9rem_minmax(0,1fr)]'>
        <Button
          type='button'
          variant='outline'
          className='h-12 w-full overflow-hidden rounded-xl p-0 sm:h-11'
          onClick={props.onRefresh}
          disabled={props.disabled || props.isLoading}
          aria-label={t('Refresh image verification code')}
          title={t('Refresh image verification code')}
        >
          {preview}
        </Button>
        <Input
          id='sign-up-image-captcha'
          className='h-11 rounded-xl'
          value={props.value}
          onChange={(event) => props.onChange(event.target.value)}
          placeholder={t('Enter the image verification code')}
          autoComplete='off'
          autoCapitalize='characters'
          maxLength={5}
          spellCheck={false}
          disabled={props.disabled}
          aria-invalid={props.hasError}
        />
      </div>
      {props.hasError ? (
        <p role='alert' className='text-destructive text-sm'>
          {t('Failed to load image verification code. Click to retry.')}
        </p>
      ) : null}
    </div>
  )
}
