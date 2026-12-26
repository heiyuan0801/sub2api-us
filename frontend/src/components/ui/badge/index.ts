export { default as Badge } from './Badge.vue'

export type BadgeVariant = 'default' | 'secondary' | 'destructive' | 'outline'

export interface BadgeVariants {
  variant?: BadgeVariant
}

export function badgeVariants(options?: BadgeVariants): string {
  const variant = options?.variant ?? 'default'
  const base =
    'inline-flex items-center justify-center gap-1 rounded-md px-2 py-0.5 text-xs/4 font-medium tabular-nums whitespace-nowrap shadow-none'
  const styles: Record<BadgeVariant, string> = {
    default: 'bg-primary/10 text-primary ring ring-inset ring-primary/25',
    secondary: 'bg-elevated text-default ring ring-inset ring-accented',
    destructive: 'bg-error/10 text-error ring ring-inset ring-error/25',
    outline: 'bg-default text-default ring ring-inset ring-accented',
  }
  return `${base} ${styles[variant]}`
}
