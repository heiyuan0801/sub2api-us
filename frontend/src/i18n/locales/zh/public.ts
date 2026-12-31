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
      title: '统一 AI API 网关 — Claude、GPT-6 与 DeepSeek 折扣接口',
      description: '一个统一 AI API 接入 Claude、GPT-6、DeepSeek、GLM、Kimi 与 MiniMax，支持 Claude Code、Codex CLI 与 OpenCode，较官方低至 2–4 折且坚持零数据留存（ZDR LLM）。',
    },
    market: {
      title: '统一 AI API 模型定价与低价大模型价格对比',
      description: '实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。',
    },
    plans: {
      title: 'AI API 订阅套餐与包含模型定价',
      description: '查看全部可购 AI API 订阅套餐、套餐包含的模型清单、滚动周期额度与各模型折后扣费单价，轻松对比选择最适合的包月方案。',
    },
    docs: {
      title: 'API 文档',
      description: '了解如何接入统一 AI API、配置 OpenAI/Anthropic/Gemini SDK、连接编程助手并管理 API 密钥。',
    },
    quickstart: {
      title: '快速开始指南 — Claude Code、Cursor 与 Codex CLI',
      description: '几分钟内完成创建 API 密钥到发送首个流式请求，提供 Claude Code、Cursor、Codex CLI 及主流 SDK 接入教程。',
    },
    download: {
      title: '下载 OpenMo — 桌面端与移动端',
      description: '下载适用于 macOS、Windows 和 Linux 的 OpenMo 稳定版，查看移动端发布状态、安装说明及 SHA-256 校验值。',
    },
    status: {
      title: '服务状态',
      description: '实时查看 AI API 网关可用性、入口就绪探针状态及推理端点响应延迟。',
    },
    support: {
      title: '技术支持与帮助中心',
      description: '通过 Request ID 排查、文档指引与工单或社区支持渠道获取技术与账单帮助。',
    },
    partners: {
      title: '代理商与渠道合作计划 — 统一 AI API 网关',
      description: '加入 AI API 代理商与渠道合作计划：一套接口覆盖主流前沿大模型，提供实时渠道状态监控、零数据留存（ZDR）保障与 1 对 1 商务技术对接。',
    },
    terms: {
      title: '客户条款与协议',
      description: '查阅适用于本 AI API 网关的服务条款、合规使用规范及客户法律协议。',
    },
    privacy: {
      title: 'ZDR LLM 零数据留存与隐私政策',
      description: '严格的零数据留存（ZDR LLM）API 政策：不保存或用于训练任何提示词与模型输出，仅记录必要计费元数据并支持 GDPR 数据权利。',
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
  ...landing,
  ...common,
  ...publicSite,
  ...publicHome,
  ...publicShared,
  publicPortal,
  docs,
  blog,
  festival,
  // 公开页脚 / 模型广场在延迟加载 console/admin 词条前引用的最小跨命名空间文案。
  keys: {
    title: 'API 密钥',
  },
  planOps: {
    tags: {
      recommended: '推荐',
      popular: '热门',
      new: '新品',
    },
  },
  admin: {
    channels: {
      form: {
        defaultPrices: '默认价格（未命中区间时使用）',
      },
    },
    users: {
      expired: '已过期',
      daysRemaining: '{days}天',
    },
  },
  availableChannels: {
    pricing: {
      videoPrice: '视频单价',
      unitPerSecond: '/ 秒',
    },
  },
}
