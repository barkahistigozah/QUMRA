import { type ComponentProps } from 'react'

import { cn } from '../../lib/utils'

type ButtonProps = ComponentProps<'button'> & {
  variant?: 'primary' | 'secondary' | 'dark'
}

export function Button({ className, variant = 'primary', ...props }: ButtonProps) {
  return (
    <button
      className={cn(
        'brutal-button',
        variant === 'secondary' && 'secondary',
        variant === 'dark' && 'dark',
        className,
      )}
      {...props}
    />
  )
}
