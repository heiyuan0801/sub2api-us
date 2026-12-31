import design from './design'
import landing from './landing'
import common from './common'
import publicSite from './publicSite'
import publicHome from './publicHome'
import publicPortal from './publicPortal'
import publicShared from './publicShared'
import docs from './docs'
import blog from './blog'
import festival from './festival'

export default {
  seo: {
    home: {
      title: 'Unified AI API Gateway — Claude, GPT-6 & DeepSeek',
      description: 'Unified AI API for Claude, GPT-6, DeepSeek, GLM, Kimi & MiniMax — save 30%–80% vs official rates with Zero Data Retention (ZDR LLM) and native Claude Code & Codex CLI support.',
    },
    market: {
      title: 'Unified AI API Pricing & Cheap LLM Comparison',
      description: 'Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.',
    },
    plans: {
      title: 'AI API Subscription Plans & Included Models',
      description: 'Compare monthly AI API subscription plans, included models, rolling burst limits, and discounted deduction rates across DeepSeek, GPT, Claude, GLM, and more.',
    },
    docs: {
      title: 'API Documentation',
      description: 'Connect to the unified AI API, configure OpenAI, Anthropic, and Gemini SDKs, integrate coding agents, and manage scoped API keys.',
    },
    quickstart: {
      title: 'Quickstart Guide — Claude Code, Cursor & Codex CLI',
      description: 'Go from API key creation to your first streaming request in minutes. Drop-in setup guides for Claude Code, Cursor, Codex CLI, OpenAI, and Anthropic SDKs.',
    },
    download: {
      title: 'Download OpenMo — Desktop & Mobile Apps',
      description: 'Download OpenMo for macOS, Windows and Linux. Check mobile availability, installation instructions and SHA-256 checksums for official releases.',
    },
    status: {
      title: 'Service Status',
      description: 'Check live API gateway availability, ingress readiness, and latency status across inference endpoints.',
    },
    support: {
      title: 'Support & Help Center',
      description: 'Get technical and billing assistance with Request ID troubleshooting, documentation links, and support channels.',
    },
    partners: {
      title: 'Partner & Reseller Program — Unified AI API Gateway',
      description: 'Become an AI API reseller, channel distributor, or community partner with unified multi-model routing, live channel monitoring, Zero Data Retention, and dedicated onboarding support.',
    },
    terms: {
      title: 'Customer Terms & Agreements',
      description: 'Review customer terms of service, acceptable use policies, and legal agreements governing API gateway usage.',
    },
    privacy: {
      title: 'ZDR LLM Privacy Policy — Zero Data Retention AI API',
      description: 'Zero Data Retention (ZDR) LLM API policy: prompts and completions are never stored or used for model training, with minimal billing metadata and GDPR controls.',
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
  festival,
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
