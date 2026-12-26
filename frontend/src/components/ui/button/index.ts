export { default as Button } from './Button.vue'

export type ButtonVariant = 'default' | 'destructive' | 'outline' | 'secondary' | 'ghost' | 'link'
export type ButtonSize = 'default' | 'sm' | 'lg' | 'icon' | 'icon-xs' | 'icon-sm' | 'icon-lg'

export interface ButtonVariants {
  variant?: ButtonVariant
  size?: ButtonSize
}

export function buttonVariants(options?: ButtonVariants): string {
  const variant = options?.variant ?? 'default'
  const size = options?.size ?? 'default'

  const base =
    'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg font-medium shadow-none transition-colors cursor-pointer outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 aria-disabled:pointer-events-none aria-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0'

  const variantClasses: Record<ButtonVariant, string> = {
    default: 'bg-primary text-inverted hover:bg-primary/75 active:bg-primary/75',
    destructive:
      'bg-error text-inverted hover:bg-error/75 active:bg-error/75 focus-visible:outline-error',
    outline:
      'bg-default text-default ring ring-inset ring-accented hover:bg-elevated active:bg-elevated',
    secondary:
      'bg-elevated text-default ring ring-inset ring-accented hover:bg-accented/75 active:bg-accented/75',
    ghost: 'bg-transparent text-default hover:bg-elevated active:bg-elevated',
    link: 'bg-transparent text-primary underline-offset-4 hover:text-primary/75 hover:underline',
  }

  const sizeClasses: Record<ButtonSize, string> = {
    default: 'h-9 px-4 text-sm',
    sm: 'h-8 px-3 text-xs',
    lg: 'h-10 px-6 text-sm',
    icon: 'size-9 p-0',
    'icon-xs': 'size-6 p-0 [&_svg:not([class*="size-"])]:size-3',
    'icon-sm': 'size-8 p-0',
    'icon-lg': 'size-10 p-0',
  }

  return `${base} ${variantClasses[variant]} ${sizeClasses[size]}`
}
