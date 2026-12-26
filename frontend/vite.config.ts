import { defineConfig, loadEnv, Plugin, searchForWorkspaceRoot } from 'vite'
import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
import checker from 'vite-plugin-checker'
import { resolve } from 'path'
import { nuxtUiOptions } from './nuxt-ui.config'

function escapeHtml(value: string): string {
  return value.replace(/[&<>"']/g, (character) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  })[character] || character)
}

function isSafeImageUrl(value: string): boolean {
  const trimmed = value.trim()
  if ((trimmed.startsWith('/') && !trimmed.startsWith('//')) || /^data:image\//i.test(trimmed)) {
    return true
  }
  try {
    const parsed = new URL(trimmed)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

function injectBranding(html: string, config: { site_name?: string; site_logo?: string }): string {
  let brandedHtml = html
  const siteName = config.site_name?.trim()
  if (siteName) {
    brandedHtml = brandedHtml.replace(
      /<title>[^<]*<\/title>/i,
      `<title>${escapeHtml(siteName)} - AI API Gateway</title>`,
    )
  }

  const siteLogo = config.site_logo?.trim()
  if (siteLogo && isSafeImageUrl(siteLogo)) {
    brandedHtml = brandedHtml.replace(
      /<link\s+rel=["']icon["'][^>]*>/i,
      `<link rel="icon" href="${escapeHtml(siteLogo)}" />`,
    )
  }
  return brandedHtml
}

/**
 * Vite 插件：开发模式下注入公开配置到 index.html
 * 与生产模式的后端注入行为保持一致，消除闪烁
 */
function injectPublicSettings(backendUrl: string): Plugin {
  return {
    name: 'inject-public-settings',
    apply: 'serve',
    transformIndexHtml: {
      order: 'pre',
      async handler(html) {
        try {
          const response = await fetch(`${backendUrl}/api/v1/settings/public`, {
            signal: AbortSignal.timeout(2000)
          })
          if (response.ok) {
            const data = await response.json()
            if (data.code === 0 && data.data) {
              const script = `<script>window.__APP_CONFIG__=${JSON.stringify(data.data)};</script>`
              return injectBranding(html, data.data).replace('</head>', `${script}\n</head>`)
            }
          }
        } catch (e) {
          console.warn('[vite] 无法获取公开配置，将回退到 API 调用:', (e as Error).message)
        }
        return html
      }
    }
  }
}

/**
 * Temporary Phase 2–3 CSS cascade layer wrapper for `@arco-design/web-vue`.
 *
 * Arco's base stylesheet (`es/style/index.css`) bundles unlayered `normalize.css`
 * element resets (`h1`, `a`, `button`, `input`, `select`, `textarea`), which
 * would otherwise override every Tailwind v4 `@layer utilities` rule and break
 * Nuxt UI components. Placing `es/style/index.css` into `@layer arco-reset`
 * (below Tailwind's `@layer base`) and component styles + `arco-theme.css` into
 * `@layer arco` (above `base`, below `components`/`utilities`) allows Arco and
 * Nuxt UI v4 + Tailwind v4 to coexist safely until Phase 4 removes Arco.
 */
function wrapArcoCssInLayer(): Plugin {
  const layerOrder = '@layer properties, arco-reset, theme, base, arco, components, utilities;\n'
  return {
    name: 'wrap-arco-css-in-layer',
    enforce: 'pre',
    transform(code, id) {
      const cleanId = id.split('?')[0].replace(/\\/g, '/')
      if (cleanId.endsWith('/@arco-design/web-vue/es/style/index.css')) {
        return { code: `${layerOrder}@layer arco-reset {\n${code}\n}`, map: null }
      }
      if (
        (cleanId.includes('/@arco-design/web-vue/es/') && cleanId.endsWith('.css')) ||
        cleanId.endsWith('/src/styles/arco-theme.css')
      ) {
        return { code: `${layerOrder}@layer arco {\n${code}\n}`, map: null }
      }
      return null
    }
  }
}

export default defineConfig(({ mode }) => {
  // 加载环境变量
  const env = loadEnv(mode, process.cwd(), '')
  const backendUrl = env.VITE_DEV_PROXY_TARGET || 'http://localhost:8080'
  const devPort = Number(env.VITE_DEV_PORT || 3000)

  return {
    plugins: [
      wrapArcoCssInLayer(),
      vue(),
      // Nuxt UI in Vue mode; also registers @tailwindcss/vite. Light/dark stays with the app
      // (`.dark` on <html> from localStorage `theme`), so Nuxt UI's color-mode plugin is off.
      ui({
        ...nuxtUiOptions,
        experimental: {
          componentDetection: true,
        },
      }),
      checker({
        vueTsc: true,
        // `pnpm run build` already runs `vue-tsc -b` before `vite build`; avoid spawning a second full typecheck.
        enableBuild: false
      }),
      injectPublicSettings(backendUrl)
    ],
    resolve: {
      alias: {
        '@runtime/context': resolve(__dirname, 'src/runtime/context.ts'),
        '@': resolve(__dirname, 'src'),
        // 使用 vue-i18n 运行时版本，避免 CSP unsafe-eval 问题；
        // v10 起 JIT 编译恒开启，消息编译为 AST 对象而非 JS 代码，无需 unsafe-eval
        'vue-i18n': 'vue-i18n/dist/vue-i18n.runtime.esm-bundler.js'
      }
    },
    define: {
      // 启用 vue-i18n JIT 编译，在 CSP 环境下处理消息插值
      __INTLIFY_JIT_COMPILATION__: true
    },
    build: {
      outDir: '../backend/internal/web/dist',
      emptyOutDir: true,
      rollupOptions: {
        output: {
          chunkFileNames(chunkInfo) {
            const id = chunkInfo.facadeModuleId?.replace(/\\/g, '/') ?? ''
            // Preserved for Go backend SEO preload scanner (backend/internal/web/seo_head.go)
            const splitMatch = id.match(/\/src\/i18n\/locales\/(en|zh)\/public\.ts$/)
            if (splitMatch) {
              return `assets/locale-public-${splitMatch[1]}-[hash].js`
            }
            const singleMatch = id.match(/\/src\/i18n\/locales\/(zh-TW|ja|ko|es|fr|de|pt-BR)\.ts$/)
            if (singleMatch) {
              return `assets/locale-public-${singleMatch[1]}-[hash].js`
            }
            return 'assets/[name]-[hash].js'
          },
          manualChunks(id: string) {
            if (id.includes('node_modules')) {
              // Stripe 仅在支付流程中按需加载，避免进入首页公共依赖。
              if (id.includes('/@stripe/stripe-js/')) {
                return 'vendor-stripe'
              }

              // Airwallex SDK 仅在 /payment/airwallex 按需加载
              if (id.includes('/@airwallex/')) {
                return 'vendor-airwallex'
              }

              // Let Rollup keep Reka UI, Nuxt UI, Arco, and Vue together post-treeshake
              // so lazy-route widgets stay on-demand and Arco/Vue never form cross-chunk cycles.
              if (
                /[\\/]node_modules[\\/](?:reka-ui|@nuxt[\\/]ui|@internationalized|@tanstack|@floating-ui|aria-hidden|@arco-design)[\\/]/.test(
                  id,
                )
              ) {
                return undefined
              }

              if (id.includes('/chart.js/') || id.includes('/vue-chartjs/')) {
                return 'vendor-chart'
              }

              if (id.includes('/vue-i18n/') || id.includes('/@intlify/')) {
                return 'vendor-i18n'
              }

              return undefined
            }
          }
        }
      }
    },
    server: {
      host: '0.0.0.0',
      port: devPort,
      fs: {
        allow: [searchForWorkspaceRoot(process.cwd()), resolve(__dirname, '..')],
      },
      proxy: {
        '^/blog/rss\\.xml(?:\\?|$)': {
          target: backendUrl,
          changeOrigin: true
        },
        '/api': {
          target: backendUrl,
          changeOrigin: true
        },
        '/v1': {
          target: backendUrl,
          changeOrigin: true
        },
        '/setup': {
          target: backendUrl,
          changeOrigin: true
        }
      }
    }
  }
})
