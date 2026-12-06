import design from './design'
import landing from './landing'
import common from './common'
import publicSite from './publicSite'
import publicHome from './publicHome'
import publicPortal from './publicPortal'
import publicShared from './publicShared'
import docs from './docs'
import blog from './blog'

export default {
  seo: {
    home: {
      title: 'Unified AI API Gateway for Claude, GPT & Gemini',
      description: 'Access Claude, GPT, and Gemini via one OpenAI & Anthropic compatible API. Works with Claude Code, Cursor & Codex CLI at discounted pricing with Zero Data Retention.',
    },
    market: {
      title: 'AI Model Pricing & API Comparison',
      description: 'Compare live token, cache, and request pricing for Claude, GPT, Gemini, and more. Transparent per-million-token rates and savings versus official APIs.',
    },
    docs: {
      title: 'API Documentation',
      description: 'Connect to the unified AI API, configure OpenAI, Anthropic, and Gemini SDKs, integrate coding agents, and manage scoped API keys.',
    },
    quickstart: {
      title: 'Quickstart Guide — Claude Code, Cursor & Codex CLI',
      description: 'Go from API key creation to your first streaming request in minutes. Drop-in setup guides for Claude Code, Cursor, Codex CLI, OpenAI, and Anthropic SDKs.',
    },
    status: {
      title: 'Service Status',
      description: 'Check live API gateway availability, ingress readiness, and latency status across inference endpoints.',
    },
    support: {
      title: 'Support & Help Center',
      description: 'Get technical and billing assistance with Request ID troubleshooting, documentation links, and support channels.',
    },
    terms: {
      title: 'Customer Terms & Agreements',
      description: 'Review customer terms of service, acceptable use policies, and legal agreements governing API gateway usage.',
    },
    privacy: {
      title: 'Privacy & Zero Data Retention Policy',
      description: 'Learn how we protect developer privacy with strict Zero Data Retention for API prompts and completions, minimal billing logs, and GDPR controls.',
    },
    refundPolicy: {
      title: 'Refund Policy',
      description: 'Transparent rules for refunding unused prepaid API credits, self-service refund requests, eligibility criteria, and processing timelines.',
    },
    tokushoho: {
      title: 'Specified Commercial Transactions Act Disclosure',
      description: 'Statutory commercial disclosure (Tokushoho) for customers in Japan covering operator details, pricing, payment methods, delivery, and refunds.',
    },
  },
  ...design,
  ...landing,
  ...common,
  ...publicSite,
  ...publicHome,
  ...publicShared,
  publicPortal,
  docs,
  blog,
  // Minimal cross-namespace keys referenced by public footer / model plaza components
  // before the lazy console/admin locale chunk loads.
  keys: {
    title: 'API Keys',
  },
  planOps: {
    tags: {
      recommended: 'Recommended',
      popular: 'Popular',
      new: 'New',
    },
  },
  admin: {
    channels: {
      form: {
        defaultPrices: 'Default prices (fallback when no interval matches)',
      },
    },
    users: {
      expired: 'Expired',
      daysRemaining: '{days}d',
    },
  },
  availableChannels: {
    pricing: {
      videoPrice: 'Video Price',
      unitPerSecond: '/ second',
    },
  },
}
