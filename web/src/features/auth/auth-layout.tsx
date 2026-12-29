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
import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'
import { logoIncludesWordmark } from '@/lib/site-logo'
import { cn } from '@/lib/utils'

type AuthLayoutProps = {
  children: ReactNode
}

export function AuthLayout({ children }: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()
  const hasWordmarkLogo = logoIncludesWordmark(logo)

  return (
    <div className='bg-background relative min-h-svh overflow-x-hidden'>
      <div
        aria-hidden='true'
        className='pointer-events-none absolute inset-0 overflow-hidden'
      >
        <div className='bg-primary/10 absolute -top-48 -left-40 size-[32rem] rounded-full blur-3xl' />
        <div className='bg-primary/8 absolute -right-48 bottom-0 size-[30rem] rounded-full blur-3xl' />
        <div className='from-primary/5 absolute inset-0 bg-[radial-gradient(circle_at_top_right,var(--tw-gradient-stops),transparent_58%)]' />
      </div>

      <main className='relative flex min-h-svh w-full items-center justify-center px-4 py-8 sm:px-8'>
        <div className='w-full max-w-[500px]'>
          <Link
            to='/'
            aria-label={t('Go to home')}
            className='group focus-visible:ring-ring/50 mx-auto mb-7 flex w-fit items-center gap-3 rounded-xl outline-none focus-visible:ring-3'
          >
            <div
              className={cn(
                'relative flex items-center justify-center overflow-hidden ring-1 shadow-sm transition-transform group-hover:-translate-y-0.5',
                hasWordmarkLogo
                  ? 'ring-border/80 h-12 w-[9.25rem] rounded-xl bg-white'
                  : 'bg-card ring-border/80 size-10 rounded-xl'
              )}
            >
              {loading ? (
                <Skeleton className='absolute inset-0 rounded-xl' />
              ) : (
                <img
                  src={logo}
                  alt=''
                  aria-hidden='true'
                  className={cn(
                    'size-full',
                    hasWordmarkLogo ? 'object-contain' : 'object-cover'
                  )}
                />
              )}
            </div>
            {!hasWordmarkLogo &&
              (loading ? (
                <Skeleton className='h-6 w-24' />
              ) : (
                <span className='text-xl font-semibold tracking-tight'>
                  {systemName}
                </span>
              ))}
          </Link>

          <Card className='bg-card/95 from-card/95 to-card/85 shadow-primary/10 ring-border/80 rounded-[1.75rem] bg-linear-to-b py-0 shadow-2xl backdrop-blur-xl'>
            <CardContent className='px-5 py-6 sm:px-8 sm:py-8'>
              {children}
            </CardContent>
          </Card>
        </div>
      </main>
    </div>
  )
}
