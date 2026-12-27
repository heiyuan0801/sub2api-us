import type { NuxtUIOptions } from '@nuxt/ui/vite'

/**
 * Shared Nuxt UI theme for the Vite app and for Vitest.
 *
 * Both entrypoints call the same `ui()` plugin, so the theme lives here once:
 * a spec mounts the real component and asserts the same classes production ships.
 */
export const nuxtUiOptions = {
  colorMode: false,
  ui: {
    // The site theme (useSiteTheme) owns the actual palettes through --ui-primary
    // and --ui-color-*; these aliases only keep Nuxt UI's variant generation happy.
    colors: { primary: 'neutral', neutral: 'neutral' },
    // All 43 built-in Nuxt UI icons switched to the offline `kubai` Iconify collection
    // registered synchronously in src/plugins/nuxtUi.ts.
    icons: {
      arrowDown: 'i-kubai-arrow-down',
      arrowLeft: 'i-kubai-arrow-left',
      arrowRight: 'i-kubai-arrow-right',
      arrowUp: 'i-kubai-arrow-up',
      caution: 'i-kubai-circle-alert',
      check: 'i-kubai-check',
      chevronDoubleLeft: 'i-kubai-chevrons-left',
      chevronDoubleRight: 'i-kubai-chevrons-right',
      chevronDown: 'i-kubai-chevron-down',
      chevronLeft: 'i-kubai-chevron-left',
      chevronRight: 'i-kubai-chevron-right',
      chevronUp: 'i-kubai-chevron-up',
      close: 'i-kubai-x',
      copy: 'i-kubai-copy',
      copyCheck: 'i-kubai-clipboard-check',
      dark: 'i-kubai-moon',
      drag: 'i-kubai-grip-vertical',
      ellipsis: 'i-kubai-more-horizontal',
      error: 'i-kubai-circle-x',
      external: 'i-kubai-arrow-up-right',
      eye: 'i-kubai-eye',
      eyeOff: 'i-kubai-eye-off',
      file: 'i-kubai-file',
      folder: 'i-kubai-folder',
      folderOpen: 'i-kubai-folder-open',
      hash: 'i-kubai-hash',
      info: 'i-kubai-info',
      light: 'i-kubai-sun',
      loading: 'i-kubai-loader-circle',
      menu: 'i-kubai-menu',
      minus: 'i-kubai-minus',
      panelClose: 'i-kubai-panel-left-close',
      panelOpen: 'i-kubai-panel-left-open',
      plus: 'i-kubai-plus',
      reload: 'i-kubai-rotate-ccw',
      search: 'i-kubai-search',
      stop: 'i-kubai-square',
      star: 'i-kubai-star',
      success: 'i-kubai-circle-check',
      system: 'i-kubai-monitor',
      tip: 'i-kubai-lightbulb',
      upload: 'i-kubai-upload',
      warning: 'i-kubai-triangle-alert',
    },
    button: {
      slots: {
        base: 'rounded-lg shadow-none cursor-pointer',
      },
    },
    card: {
      slots: {
        root: 'rounded-xl shadow-none',
        title: 'text-pretty',
        description: 'text-pretty',
      },
    },
    modal: {
      slots: {
        title: 'text-pretty',
        description: 'text-pretty',
      },
      variants: {
        fullscreen: {
          false: {
            content: 'rounded-2xl shadow-none ring-1 ring-default',
          },
        },
      },
    },
    slideover: {
      slots: {
        content: 'sm:ring-1 ring-default sm:shadow-none',
        title: 'text-pretty',
        description: 'text-pretty',
      },
      variants: {
        inset: {
          true: {
            content: 'rounded-2xl',
          },
        },
      },
    },
    empty: {
      slots: {
        root: 'rounded-xl shadow-none',
        title: 'text-pretty',
        description: 'text-pretty',
      },
    },
    badge: {
      slots: {
        base: 'tabular-nums shadow-none',
      },
      // Nuxt UI defaults `xs` to 8px (`text-[8px]/3`) and `sm` to 10px (`text-[10px]/3`),
      // which renders CJK status pills illegible; lift both to crisp 11px/12px legibility.
      variants: {
        size: {
          xs: {
            base: 'text-[11px]/4 px-1.5 py-0.5 gap-1 rounded-sm',
          },
          sm: {
            base: 'text-xs/4 px-2 py-0.5 gap-1 rounded-md',
          },
        },
      },
    },
    input: {
      slots: {
        base: 'rounded-lg shadow-none',
      },
    },
    textarea: {
      slots: {
        base: 'rounded-lg shadow-none',
      },
    },
    select: {
      slots: {
        base: 'rounded-lg shadow-none cursor-pointer',
        content: 'rounded-xl shadow-none ring-1 ring-default',
      },
    },
    selectMenu: {
      slots: {
        base: 'rounded-lg shadow-none cursor-pointer',
        content: 'rounded-xl shadow-none ring-1 ring-default',
      },
    },
    tabs: {
      slots: {
        trigger: 'cursor-pointer',
        indicator: 'shadow-none',
      },
      variants: {
        variant: {
          pill: {
            list: 'rounded-xl',
            indicator: 'rounded-lg shadow-none',
          },
        },
      },
    },
    switch: {
      slots: {
        base: 'cursor-pointer focus-visible:outline-offset-2 data-[state=unchecked]:border-accented motion-reduce:transition-none',
        thumb: 'shadow-sm ring-1 ring-black/5 dark:shadow-none dark:ring-white/10 dark:data-[state=unchecked]:bg-inverted',
      },
      variants: {
        color: {
          primary: {
            base: 'data-[state=checked]:bg-primary data-[state=checked]:border-primary-600 dark:data-[state=checked]:border-primary outline-primary-600 dark:outline-primary/60',
          },
        },
      },
      defaultVariants: { color: 'primary', size: 'md' },
    },
  },
  icon: { clientBundle: { scan: true } },
  components: { globs: [] },
} satisfies NuxtUIOptions
