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
import { Check } from 'lucide-react'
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

      <div className='relative mx-auto grid min-h-svh w-full max-w-[1480px] lg:grid-cols-[minmax(0,1.05fr)_minmax(0,0.95fr)]'>
        <aside className='hidden p-4 lg:block'>
          <div className='bg-primary text-primary-foreground relative sticky top-4 flex h-[calc(100svh-2rem)] min-h-[640px] flex-col overflow-hidden rounded-[2rem] px-10 py-12 xl:px-14 xl:py-14'>
            <div
              aria-hidden='true'
              className='text-primary-foreground/[0.08] pointer-events-none absolute inset-0 [background-image:linear-gradient(to_right,currentColor_1px,transparent_1px),linear-gradient(to_bottom,currentColor_1px,transparent_1px)] [background-size:40px_40px]'
            />
            <div
              aria-hidden='true'
              className='from-primary-foreground/12 pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_12%_8%,var(--tw-gradient-stops),transparent_55%)]'
            />
            <div
              aria-hidden='true'
              className='border-primary-foreground/12 pointer-events-none absolute -top-32 -right-24 size-[28rem] rounded-full border'
            />
            <div
              aria-hidden='true'
              className='border-primary-foreground/10 pointer-events-none absolute top-1/2 -right-12 size-[22rem] -translate-y-1/2 rounded-full border'
            />
            <div
              aria-hidden='true'
              className='bg-primary-foreground/8 pointer-events-none absolute -bottom-36 -left-20 size-[24rem] rounded-full blur-2xl'
            />

            <div className='relative z-10 flex h-full flex-col'>
              <div className='border-primary-foreground/20 bg-primary-foreground/10 inline-flex items-center gap-2.5 self-start rounded-full border px-3.5 py-1.5 text-xs font-semibold tracking-[0.16em] uppercase backdrop-blur-sm'>
                <span
                  aria-hidden='true'
                  className='bg-primary-foreground/85 size-1.5 rounded-full'
                />
                {loading ? (
                  <Skeleton className='bg-primary-foreground/20 h-4 w-20 rounded-md' />
                ) : (
                  systemName
                )}
              </div>

              <div className='mt-14 max-w-xl xl:mt-16'>
                <div
                  aria-hidden='true'
                  className='bg-primary-foreground/45 mb-7 h-px w-12 rounded-full'
                />
                <p className='text-4xl leading-[1.08] font-semibold tracking-[-0.04em] text-balance xl:text-5xl xl:leading-[1.06]'>
                  {t('One workspace for your AI models.')}
                </p>
                <p className='text-primary-foreground/75 mt-6 max-w-lg text-base leading-7 text-pretty'>
                  {t(
                    'Connect your preferred providers through one compatible API and manage access, usage, and billing from one place.'
                  )}
                </p>
              </div>

              <ul className='mt-auto grid gap-3 pt-12'>
                <li className='border-primary-foreground/15 bg-primary-foreground/10 flex items-center gap-4 rounded-2xl border px-4 py-3.5 backdrop-blur-sm transition-colors hover:bg-primary-foreground/15'>
                  <span className='text-primary-foreground/55 text-xs font-semibold tabular-nums tracking-widest'>
                    01
                  </span>
                  <span className='bg-primary-foreground/15 flex size-7 shrink-0 items-center justify-center rounded-full'>
                    <Check className='size-3.5' aria-hidden='true' />
                  </span>
                  <span className='font-medium'>{t('Unified API access')}</span>
                </li>
                <li className='border-primary-foreground/15 bg-primary-foreground/10 flex items-center gap-4 rounded-2xl border px-4 py-3.5 backdrop-blur-sm transition-colors hover:bg-primary-foreground/15'>
                  <span className='text-primary-foreground/55 text-xs font-semibold tabular-nums tracking-widest'>
                    02
                  </span>
                  <span className='bg-primary-foreground/15 flex size-7 shrink-0 items-center justify-center rounded-full'>
                    <Check className='size-3.5' aria-hidden='true' />
                  </span>
                  <span className='font-medium'>{t('Usage and billing')}</span>
                </li>
                <li className='border-primary-foreground/15 bg-primary-foreground/10 flex items-center gap-4 rounded-2xl border px-4 py-3.5 backdrop-blur-sm transition-colors hover:bg-primary-foreground/15'>
                  <span className='text-primary-foreground/55 text-xs font-semibold tabular-nums tracking-widest'>
                    03
                  </span>
                  <span className='bg-primary-foreground/15 flex size-7 shrink-0 items-center justify-center rounded-full'>
                    <Check className='size-3.5' aria-hidden='true' />
                  </span>
                  <span className='font-medium'>{t('Secure accounts')}</span>
                </li>
              </ul>
            </div>
          </div>
        </aside>

        <main className='flex min-h-svh items-center px-4 py-8 sm:px-8 lg:px-12 xl:px-16'>
          <div className='mx-auto w-full max-w-[500px]'>
            <Link
              to='/'
              aria-label={t('Go to home')}
              className='group focus-visible:ring-ring/50 mb-7 inline-flex items-center gap-3 rounded-xl outline-none focus-visible:ring-3'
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
    </div>
  )
}
