import design from './design'
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'
import publicSite from './publicSite'
import publicHome from './publicHome'
import publicPortal from './publicPortal'
import rewards from './rewards'
import docs from './docs'
import blog from './blog'
import operations from './operations'
import planOps from './planOps'
import tickets from './tickets'
import teams from './teams'

import cluster from './cluster'

export default {
  ...planOps,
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
  ...cluster,
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
  ...publicSite,
  ...publicHome,
  publicPortal,
  rewards,
  docs,
  blog,
  operations,
  tickets,
  teams,
}
