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
      title: '统一 AI API 网关 — Claude、GPT、Gemini 接口',
      description: '通过统一 OpenAI 与 Anthropic 兼容 API 调用 Claude、GPT、Gemini 等主流模型，支持 Claude Code、Cursor 与 Codex CLI，低于官方定价且坚持零数据留存。',
    },
    market: {
      title: 'AI 模型价格与 API 定价对比',
      description: '实时对比 Claude、GPT、Gemini 等 AI 模型的输入、输出与缓存价格，透明展示相对官方 API 的折扣与节省比例。',
    },
    docs: {
      title: 'API 文档',
      description: '了解如何接入统一 AI API、配置 OpenAI/Anthropic/Gemini SDK、连接编程助手并管理 API 密钥。',
    },
    quickstart: {
      title: '快速开始指南 — Claude Code、Cursor 与 Codex CLI',
      description: '几分钟内完成创建 API 密钥到发送首个流式请求，提供 Claude Code、Cursor、Codex CLI 及主流 SDK 接入教程。',
    },
    status: {
      title: '服务状态',
      description: '实时查看 AI API 网关可用性、入口就绪探针状态及推理端点响应延迟。',
    },
    support: {
      title: '技术支持与帮助中心',
      description: '通过 Request ID 排查、文档指引与工单或社区支持渠道获取技术与账单帮助。',
    },
    terms: {
      title: '客户条款与协议',
      description: '查阅适用于本 AI API 网关的服务条款、合规使用规范及客户法律协议。',
    },
    privacy: {
      title: '隐私与零数据留存政策',
      description: '了解我们如何通过严格的零数据留存（Zero Data Retention）保护 API 提示词与输出隐私、仅记录必要计费元数据并支持 GDPR 数据权利。',
    },
    refundPolicy: {
      title: '退款政策',
      description: '透明说明未使用预付 API 额度的退款规则、自助退款流程、适用条件与原路退回到账时效。',
    },
    tokushoho: {
      title: '基于特定商业交易法的公示',
      description: '面向日本客户的特定商业交易法法定信息公示，涵盖运营方信息、定价、支付方式、交付时间与退款政策。',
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
