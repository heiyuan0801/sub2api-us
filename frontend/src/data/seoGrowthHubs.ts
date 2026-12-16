import { localizedPublicPath } from '@/i18n/localeConfig'

export interface CompareRow {
  feature: string
  featureZh: string
  openmo: string
  openmoZh: string
  competitor: string
  competitorZh: string
}

export interface GrowthFAQ {
  q: string
  a: string
}

export interface CompareCompetitorSpec {
  slug: string
  name: string
  officialUrl?: string
  taglineEn: string
  taglineZh: string
  summaryEn: string
  summaryZh: string
  bestForOpenMoEn: string[]
  bestForOpenMoZh: string[]
  bestForOtherEn: string[]
  bestForOtherZh: string[]
  rows: CompareRow[]
  migrationOldUrl: string
  migrationSampleModel: string
  faqsEn: GrowthFAQ[]
  faqsZh: GrowthFAQ[]
}

export interface ToolGuideSpec {
  slug: string
  name: string
  primaryKeywordEn: string
  summaryEn: string
  summaryZh: string
  configLabel: string
  envLabel: string
  configSnippet: (origin: string) => string
  envSnippet: (origin: string) => string
  recommendedModels: string[]
  stepsEn: string[]
  stepsZh: string[]
  faqsEn: GrowthFAQ[]
  faqsZh: GrowthFAQ[]
}

export const COMPARE_COMPETITORS: CompareCompetitorSpec[] = [
  {
    slug: 'openrouter',
    name: 'OpenRouter',
    officialUrl: 'https://openrouter.ai',
    taglineEn: 'Discounted direct-rate unified API vs standard pass-through list pricing',
    taglineZh: '官方折扣直连统一 API 对比标准原价聚合路由',
    summaryEn:
      'OpenRouter bills official model list rates plus credit purchase platform fees. OpenMo is a unified OpenAI & Anthropic compatible API gateway offering discounted pay-as-you-go rates (30%–80% off official pricing across Claude, GPT-6, DeepSeek, GLM, Kimi, and MiniMax) with Zero Data Retention and 1:1 USD billing.',
    summaryZh:
      'OpenRouter 按模型官方原价叠加平台充值手续费计费；OpenMo 兼容 OpenAI 与 Anthropic 原生协议，专注为 Claude、GPT-6、DeepSeek、GLM、Kimi、MiniMax 提供官方 2–7 折透明按量直连，同时提供零数据留存、1:1 美元账单及银行卡 / 支付宝 / 微信充值。',
    bestForOpenMoEn: [
      'Developers and coding-agent users (Claude Code, Codex CLI, OpenCode, Cline) cutting frontier model bills by 30%–80%.',
      'Teams needing native Anthropic /v1/messages + prompt caching alongside OpenAI /v1/responses and /v1/chat/completions.',
      'Global & China-based teams needing 1:1 USD parity, PDF receipts, team spend caps, and Card / Alipay / WeChat Pay checkout.',
    ],
    bestForOpenMoZh: [
      '高频使用 Claude Code、Codex CLI、OpenCode、Cline 的开发者，希望主流旗舰模型账单立省 30%–80%。',
      '需要同时稳定使用原生 Anthropic /v1/messages（保留提示词缓存）与 OpenAI /v1/responses 协议的团队。',
      '需要 1:1 美元透明计费、团队预算上限、PDF 收据以及银行卡 / 支付宝 / 微信充值的开发者。',
    ],
    bestForOtherEn: [
      'Projects needing hundreds of niche community fine-tunes or experimental open-weight endpoints across 50+ upstream providers.',
      'Users specifically relying on OpenRouter routing plugins or free rate-limited community tiers.',
    ],
    bestForOtherZh: [
      '需要调用上百个小众开源权重或实验性社区微调模型的评测场景。',
      '强依赖 OpenRouter 专属插件路由或免费限速社区额度的用户。',
    ],
    rows: [
      {
        feature: 'Pricing vs Official List Rates',
        featureZh: '对比官方原价费率',
        openmo: 'Discounted (0.2x GPT-6, 0.3x Claude, 0.31x DeepSeek, 0.4x GLM/Kimi/MiniMax)',
        openmoZh: '透明折扣倍率（GPT-6 0.2x、Claude 0.3x、DeepSeek 0.31x、GLM/Kimi/MiniMax 0.4x）',
        competitor: 'Official list rates (+ credit purchase platform fee)',
        competitorZh: '官方原价（另加平台充值手续费）',
      },
      {
        feature: 'Anthropic & OpenAI Protocols',
        featureZh: '协议与提示词缓存兼容',
        openmo: 'Native /v1/messages (prompt caching), /v1/responses, and /v1/chat/completions',
        openmoZh: '原生 /v1/messages（含提示词缓存）、/v1/responses、/v1/chat/completions',
        competitor: 'OpenAI-compatible primary API; Anthropic bridge available',
        competitorZh: '主打 OpenAI 兼容协议，支持 Anthropic 桥接',
      },
      {
        feature: 'Coding Tools (Claude Code, Codex, OpenCode, Cline)',
        featureZh: '编程工具适配',
        openmo: 'First-class setup guides and verified base URLs',
        openmoZh: '专属配置模板与实测 Base URL，开箱即用',
        competitor: 'Supported via OpenAI-compatible config',
        competitorZh: '通过 OpenAI 兼容模式接入',
      },
      {
        feature: 'Zero Data Retention (ZDR LLM)',
        featureZh: '零数据留存（ZDR LLM）隐私保障',
        openmo: 'Gateway-wide ZDR by default — no prompt or completion storage or training',
        openmoZh: '全网关默认零数据留存，不留存或用于训练任何提示词与代码上下文',
        competitor: 'Configurable per provider via ZDR filter',
        competitorZh: '需按上游供应商手动勾选 ZDR 过滤',
      },
      {
        feature: 'EU / GDPR Team Readiness',
        featureZh: '欧洲 / GDPR 团队合规就绪',
        openmo: 'Minimal billing metadata only, downloadable PDF receipts, scoped keys & spend caps',
        openmoZh: '仅记录必要计费元数据，提供 PDF 收据、分组独立密钥与成员预算上限',
        competitor: 'Multi-vendor routing requires auditing upstream sub-processors',
        competitorZh: '多供应商聚合需逐一核查上游数据处理方',
      },
      {
        feature: 'Payments & Receipts',
        featureZh: '支付方式与收据',
        openmo: '1:1 USD pay-as-you-go from $1; Card, Alipay & WeChat Pay (China billing); PDF receipts',
        openmoZh: '1:1 美元 $1 起充；支持银行卡、支付宝、微信支付（账单选中国）；可下 PDF 收据',
        competitor: 'USD credits via Card / Crypto (top-up fee applies)',
        competitorZh: '银行卡 / 加密货币充值（含平台费）',
      },
    ],
    migrationOldUrl: 'https://openrouter.ai/api/v1',
    migrationSampleModel: 'claude-sonnet-5-5',
    faqsEn: [
      {
        q: 'How do I migrate from OpenRouter to OpenMo?',
        a: 'Replace base_url from https://openrouter.ai/api/v1 to https://openmo.dev/v1, swap your API key to an OpenMo sk-... key, and remove the vendor prefix from model IDs (for example use claude-sonnet-5-5 or deepseek-v4.1-flash).',
      },
      {
        q: 'Is OpenMo really cheaper than OpenRouter?',
        a: 'Yes on supported frontier models. OpenRouter bills official list prices plus platform credit fees, while OpenMo publishes live discounted multipliers verifiable on /model-plaza before you sign up.',
      },
      {
        q: 'Does OpenMo preserve prompt caching savings for Claude and DeepSeek?',
        a: 'Yes. Prompt cache-read tokens are billed at the discounted gateway multiplier on top of official cache-read rates, cutting long-context coding-agent costs dramatically.',
      },
      {
        q: 'Is OpenMo a good OpenRouter EU alternative for GDPR-conscious teams?',
        a: 'Yes for teams wanting gateway-wide Zero Data Retention (ZDR LLM), GDPR data minimization (only token counts, latency, and billing metadata are logged), downloadable PDF receipts, and 30%–80% lower API costs without credit top-up fees.',
      },
    ],
    faqsZh: [
      {
        q: '从 OpenRouter 迁移到 OpenMo 需要改哪些代码？',
        a: '只需把 base_url 从 https://openrouter.ai/api/v1 改成 https://openmo.dev/v1，换上 OpenMo API Key，并去掉模型名前缀（如 claude-sonnet-5-5、deepseek-v4.1-flash）即可直接运行。',
      },
      {
        q: 'OpenMo 相比 OpenRouter 实际能便宜多少？',
        a: 'OpenRouter 按官方原价并收充值费；OpenMo 公开分组实时倍率普遍在 0.2x–0.4x（如 OpenAI 2 折、Claude 3 折、DeepSeek 官方 3.1 折、GLM/Kimi/MiniMax 4 折），注册前即可在模型广场核验实时单价。',
      },
      {
        q: '迁移后 Claude 和 DeepSeek 的提示词缓存还能生效吗？',
        a: '可以。缓存读取 Token 同样叠加网关折扣倍率计费，在 Claude Code、Cline、Roo Code 等长对话代码场景下可节省大量输入费用。',
      },
      {
        q: '欧洲或注重 GDPR / ZDR 的团队适合用 OpenMo 替代 OpenRouter 吗？',
        a: '非常适合。OpenMo 全网关默认执行零数据留存（ZDR LLM），仅记录计费所需的最少元数据，支持每单 PDF 收据和团队成员限额。',
      },
    ],
  },
  {
    slug: 'siliconflow',
    name: 'SiliconFlow',
    officialUrl: 'https://siliconflow.cn',
    taglineEn: 'Frontier closed + open models (Claude, GPT-6, DeepSeek) in one USD gateway',
    taglineZh: '一站式覆盖 Claude + GPT-6 + DeepSeek 全球旗舰模型，对比开源推理平台',
    summaryEn:
      'SiliconFlow focuses on hosting open-weight models. OpenMo replaces or complements SiliconFlow when you need discounted DeepSeek, GLM, Kimi, and MiniMax PLUS closed frontier models like Anthropic Claude and OpenAI GPT-6 under a single API key and USD balance.',
    summaryZh:
      'SiliconFlow（硅基流动）以开源模型托管推理见长；如果你除了低价 DeepSeek、GLM、Kimi、MiniMax 之外，还希望一把密钥直接按官方 2–3 折调用 Claude 与 GPT-6 等闭源旗舰模型，OpenMo 是一站式替代选择。',
    bestForOpenMoEn: [
      'Developers switching between Claude Sonnet 5.5, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1 in one IDE.',
      'Teams needing native Anthropic /v1/messages + prompt caching alongside OpenAI /v1/responses.',
      'Global teams wanting 1:1 USD billing, PDF receipts, and low-latency overseas edge access.',
    ],
    bestForOpenMoZh: [
      '希望在同一款编程工具中无缝切换 Claude、GPT-6.3 Astra、DeepSeek V4.1、GLM 5.4、Kimi K3.1 的开发者。',
      '需要原生 Anthropic /v1/messages 提示词缓存与 OpenAI /v1/responses 双协议的团队。',
      '需要 1:1 美元透明账单、海外稳定直连与 PDF 收据的开发者。',
    ],
    bestForOtherEn: [
      'Workloads strictly running mainland China open-weight audio/embedding/image pipelines with no Claude/GPT requirement.',
    ],
    bestForOtherZh: [
      '仅调用国内开源权重多模态/Embedding 推理且无闭源旗舰模型需求的业务。',
    ],
    rows: [
      {
        feature: 'Closed Frontier Models (Claude, GPT-6)',
        featureZh: '闭源旗舰模型（Claude、GPT-6）',
        openmo: 'Full native access at 0.2x–0.3x official rates',
        openmoZh: '原生协议全系支持，官方 2–3 折',
        competitor: 'Not offered (open-weight focus)',
        competitorZh: '不提供（专注开源权重）',
      },
      {
        feature: 'DeepSeek / GLM / Kimi / MiniMax',
        featureZh: 'DeepSeek / GLM / Kimi / MiniMax',
        openmo: 'Unified under one key at 0.31x–0.4x official pricing',
        openmoZh: '同密钥统一调用，官方 3–4 折',
        competitor: 'Strong open-weight catalog',
        competitorZh: '丰富的开源模型托管列表',
      },
      {
        feature: 'Claude Code & Codex CLI Ready',
        featureZh: 'Claude Code 与 Codex CLI 兼容',
        openmo: 'Native Anthropic /v1/messages & OpenAI /v1/responses',
        openmoZh: '原生 Anthropic /v1/messages 与 OpenAI /v1/responses',
        competitor: 'OpenAI-compatible open-model endpoints only',
        competitorZh: '仅限开源模型 OpenAI 兼容接口',
      },
    ],
    migrationOldUrl: 'https://api.siliconflow.cn/v1',
    migrationSampleModel: 'deepseek-v4.1-flash',
    faqsEn: [
      {
        q: 'Can one OpenMo API key cover both DeepSeek/GLM and Claude/GPT?',
        a: 'Yes. Point base_url to https://openmo.dev/v1 and use a single USD wallet for DeepSeek, GLM 5.4, Kimi K3.1, MiniMax M4, Claude, and GPT-6.',
      },
    ],
    faqsZh: [
      {
        q: '迁移到 OpenMo 后，国产模型和 Claude/GPT 需要分开充值吗？',
        a: '不需要。一个 OpenMo 美元余额即可调用 DeepSeek、GLM 5.4、Kimi K3.1、MiniMax M4、Claude 与 GPT-6 全系公开模型。',
      },
    ],
  },
  {
    slug: 'together-ai',
    name: 'Together AI',
    officialUrl: 'https://www.together.ai',
    taglineEn: 'Discounted closed + open frontier models vs open-source GPU inference cloud',
    taglineZh: '统一闭源 + 开源低价 API 网关对比开源 GPU 推理云',
    summaryEn:
      'Together AI excels at open-source fine-tuning and dedicated GPU clusters. OpenMo is a simpler, lower-cost alternative when you just want discounted pay-as-you-go API access to Claude, GPT-6, DeepSeek, GLM, Kimi, and MiniMax starting from $1.',
    summaryZh:
      'Together AI 侧重开源模型微调与专属 GPU 集群；如果你的核心目标是免运维、低门槛（$1 起充）按官方 2–4 折调用 Claude、GPT-6、DeepSeek、GLM、Kimi 等模型，OpenMo 更加直接省钱。',
    bestForOpenMoEn: [
      'Applications needing Claude and GPT-6 alongside discounted DeepSeek/GLM/Kimi models.',
      'Developers who want $1 minimum pay-as-you-go top-ups with zero infrastructure or monthly commitments.',
    ],
    bestForOpenMoZh: [
      '同时需要 Claude、GPT-6 与 DeepSeek/GLM/Kimi 的生产应用与编程工具用户。',
      '希望 $1 起按量付费、零运维、无最低月消费门槛的团队。',
    ],
    bestForOtherEn: [
      'ML engineering teams running custom LoRA/full fine-tuning jobs or renting dedicated H100/B200 clusters.',
    ],
    bestForOtherZh: [
      '需要自定义模型微调训练或租赁专属 H100/B200 GPU 集群的算法团队。',
    ],
    rows: [
      {
        feature: 'Proprietary Frontier Models',
        featureZh: '闭源旗舰模型（Claude、GPT-6）',
        openmo: 'Yes — 0.2x–0.3x official rates',
        openmoZh: '支持（官方 2–3 折）',
        competitor: 'No (open-source models only)',
        competitorZh: '不支持（仅开源权重）',
      },
      {
        feature: 'Custom Fine-Tuning & Dedicated GPUs',
        featureZh: '自定义微调与专属 GPU 集群',
        openmo: 'Pure API gateway (zero ops)',
        openmoZh: '专注免运维 API 网关，不提供训练集群',
        competitor: 'Core platform capability',
        competitorZh: '核心产品能力',
      },
      {
        feature: 'Minimum Deposit & Payment Methods',
        featureZh: '起充门槛与支付方式',
        openmo: '$1 minimum · Card / Alipay / WeChat Pay (China billing)',
        openmoZh: '$1 起充 · 支持银行卡 / 支付宝 / 微信支付（账单选中国）',
        competitor: 'Standard credit card & enterprise contracts',
        competitorZh: '海外信用卡与企业合同',
      },
    ],
    migrationOldUrl: 'https://api.together.xyz/v1',
    migrationSampleModel: 'deepseek-v4-pro',
    faqsEn: [
      {
        q: 'How fast is migrating from Together AI to OpenMo?',
        a: 'Swap base_url from https://api.together.xyz/v1 to https://openmo.dev/v1, insert your OpenMo API key, and set model to deepseek-v4-pro, gpt-6.3-astra, or claude-sonnet-5-5.',
      },
    ],
    faqsZh: [
      {
        q: 'Together AI 项目怎么切换到 OpenMo？',
        a: '把 OpenAI SDK 中的 base_url 改为 https://openmo.dev/v1 并更换 OpenMo 密钥即可完成迁移。',
      },
    ],
  },
  {
    slug: 'packyapi',
    name: 'PackyAPI',
    taglineEn: 'Publicly auditable live pricing, 1:1 USD parity, and zero-retention relay alternative',
    taglineZh: '注册前公开核验实时单价、1:1 美元计费与零数据留存替代方案',
    summaryEn:
      'Developers searching for a PackyAPI alternative want upfront per-token pricing transparency before signing up, reliable Claude Code / Codex CLI / OpenCode support, and clean receipts. OpenMo publishes live input, output, and cache prices across all public groups with 1:1 USD billing.',
    summaryZh:
      '寻找 PackyAPI 替代方案的开发者通常最看重：注册前即可公开核验每个模型的精确价格、Claude Code / Codex / OpenCode 原生兼容、以及 1:1 美元无隐藏汇率溢价。OpenMo 在模型广场实时公开全部公开分组单价与折扣。',
    bestForOpenMoEn: [
      'Developers who want publicly auditable live pricing per model before depositing.',
      'Teams needing 1:1 USD billing, downloadable PDF receipts, and team budget controls.',
      'Coding-agent users combining Claude, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1.',
    ],
    bestForOpenMoZh: [
      '希望充值前就能在模型广场核对每个模型精确单价与倍率的开发者。',
      '需要 1:1 美元透明计费、可下载 PDF 收据和团队成员限额的团队。',
      '需要同时调用 Claude、GPT-6.3 Astra、DeepSeek V4.1、GLM 5.4 与 Kimi K3.1 的用户。',
    ],
    bestForOtherEn: [
      'Users holding existing prepaid credits or custom agreements on their current relay.',
    ],
    bestForOtherZh: [
      '在原平台仍有较多预存余额或定制协议的存量用户。',
    ],
    rows: [
      {
        feature: 'Pre-Signup Price Transparency',
        featureZh: '注册前公开价格透明度',
        openmo: 'Public Model Plaza with official vs live gateway comparison',
        openmoZh: '模型广场公开展示官方原价 vs 实时网关价与缓存价',
        competitor: 'Often requires login to view group pricing',
        competitorZh: '通常需登录后按分组查看',
      },
      {
        feature: 'Native Protocols',
        featureZh: '原生协议支持',
        openmo: 'Anthropic /v1/messages + OpenAI /v1/responses & /v1/chat/completions',
        openmoZh: '完整支持 Anthropic /v1/messages 与 OpenAI /v1/responses',
        competitor: 'Channel-dependent compatibility',
        competitorZh: '视具体中转分组而定',
      },
      {
        feature: 'Receipts & Zero Data Retention',
        featureZh: '收据与隐私承诺',
        openmo: 'Documented ZDR policy + per-order PDF receipts',
        openmoZh: '明确零数据留存政策 + 每笔订单自动生成 PDF 收据',
        competitor: 'Not uniformly documented',
        competitorZh: '缺乏统一公开说明',
      },
    ],
    migrationOldUrl: 'https://your-previous-relay/v1',
    migrationSampleModel: 'claude-sonnet-5-5',
    faqsEn: [
      {
        q: 'Can I test OpenMo with $1 before switching from PackyAPI?',
        a: 'Yes. Minimum top-up starts at $1 (Card, Alipay, or WeChat Pay via China billing), so you can benchmark latency and pricing in Claude Code or Codex before moving larger workloads.',
      },
    ],
    faqsZh: [
      {
        q: '切换前可以先小额充值测试吗？',
        a: '可以，OpenMo 最低 $1 起充（结账账单国家选中国支持支付宝/微信支付），你可以先在 Claude Code 或 Codex 里实测延迟与计费后再迁移主力用量。',
      },
    ],
  },
  {
    slug: 'opencode-go',
    name: 'OpenCode Go',
    taglineEn: 'Non-expiring pay-as-you-go multi-model API vs fixed monthly OpenCode bundles',
    taglineZh: '余额永不过期的多模型按量付费 API 对比固定月费套餐',
    summaryEn:
      'OpenCode Go packages hosted OpenCode usage into fixed monthly subscription tiers. If you prefer pay-as-you-go USD credits that never expire — and work across OpenCode, Claude Code, Codex CLI, Cline, and Roo Code at 0.2x–0.4x official rates — connect OpenMo directly as a custom OpenCode provider.',
    summaryZh:
      'OpenCode Go 按固定月费打包托管额度；如果你更希望纯按量付费、余额永不过期、不绑定单一工具，并且能以官方 2–4 折在 OpenCode、Claude Code、Codex CLI、Cline、Roo Code 间共用同一余额，OpenMo 是更灵活的替代方案。',
    bestForOpenMoEn: [
      'Developers who want non-expiring pay-as-you-go balance instead of recurring monthly bills.',
      'Multi-tool developers using OpenCode alongside Claude Code, Codex CLI, Cline, and Roo Code.',
      'Users wanting deep live discounts on Claude, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1.',
    ],
    bestForOpenMoZh: [
      '偏爱纯按量付费、不想为闲置月份付固定订阅费的开发者。',
      '同时使用 OpenCode、Claude Code、Codex CLI、Cline、Roo Code，希望共用余额池的用户。',
      '追求 Claude 3 折、GPT-6 2 折、DeepSeek 3 折、GLM/Kimi 4 折实价的成本敏感用户。',
    ],
    bestForOtherEn: [
      'Developers who want an all-in-one hosted subscription strictly inside OpenCode without thinking about token pricing.',
    ],
    bestForOtherZh: [
      '只使用 OpenCode 且偏好固定月费打包、不想关注 Token 单价的用户。',
    ],
    rows: [
      {
        feature: 'Billing Model',
        featureZh: '计费方式',
        openmo: 'Pure pay-as-you-go USD credits (never expire, from $1)',
        openmoZh: '纯按量付费美元余额（永不过期，$1 起充）',
        competitor: 'Recurring monthly subscription & rolling quota windows',
        competitorZh: '固定月度订阅与周期额度窗口',
      },
      {
        feature: 'Cross-Tool Portability',
        featureZh: '跨工具通用性',
        openmo: 'OpenCode + Claude Code + Codex CLI + Cline + Roo Code + SDKs',
        openmoZh: '通用 OpenCode、Claude Code、Codex CLI、Cline、Roo Code 与自研应用',
        competitor: 'Primarily scoped to OpenCode',
        competitorZh: '主要限定在 OpenCode 内使用',
      },
      {
        feature: 'Model Discounts',
        featureZh: '模型折扣覆盖',
        openmo: '35+ frontier models at 0.2x–0.4x official pricing',
        openmoZh: '35+ 主流旗舰模型，官方 2–4 折实时透明计费',
        competitor: 'Bundle-included model set',
        competitorZh: '按套餐包含指定模型',
      },
    ],
    migrationOldUrl: 'https://opencode.ai/zen/v1',
    migrationSampleModel: 'claude-sonnet-5-5',
    faqsEn: [
      {
        q: 'How do I connect OpenMo inside OpenCode?',
        a: 'Add an openmo provider block to opencode.json with baseURL https://openmo.dev/v1 and your OPENMO_API_KEY. See our step-by-step /guides/opencode walkthrough.',
      },
    ],
    faqsZh: [
      {
        q: '怎么在 OpenCode 里配置 OpenMo？',
        a: '在 opencode.json 中配置 openmo provider（baseURL 设为 https://openmo.dev/v1）并导出 OPENMO_API_KEY 即可，完整配置模板见 /guides/opencode。',
      },
    ],
  },
]

export const TOOL_GUIDES: ToolGuideSpec[] = [
  {
    slug: 'codex',
    name: 'OpenAI Codex CLI',
    primaryKeywordEn: 'Codex Custom API Endpoint',
    summaryEn:
      'Connect OpenAI Codex CLI to OpenMo as a custom Responses API endpoint. Run GPT-6.3 Astra, GPT-6.2 Sol, and DeepSeek V4 models at up to 80% off official API rates.',
    summaryZh:
      '将 OpenAI Codex CLI 接入 OpenMo 自定义 Responses API 端点，无需改动工作流即可按官方 2 折（立省 80%）使用 GPT-6.3 Astra、GPT-6.2 Sol 等主力编程模型。',
    configLabel: '~/.codex/config.toml',
    envLabel: 'Shell / PowerShell',
    configSnippet: (origin) => `model_provider = "openmo"
model = "gpt-6.3-astra"
model_reasoning_effort = "high"

[model_providers.openmo]
name = "OpenMo"
base_url = "${origin}/v1"
env_key = "OPENMO_API_KEY"
wire_api = "responses"`,
    envSnippet: () => `# macOS / Linux
export OPENMO_API_KEY="sk-your-openmo-api-key"
codex

# Windows PowerShell
$env:OPENMO_API_KEY="sk-your-openmo-api-key"
codex`,
    recommendedModels: ['gpt-6.3-astra', 'gpt-6.2-sol', 'deepseek-v4-pro', 'deepseek-v4.1-flash'],
    stepsEn: [
      'Create an API key in your OpenMo console (/keys) bound to the OpenAI (or multi-model) group.',
      'Save the [model_providers.openmo] block in ~/.codex/config.toml with wire_api = "responses".',
      'Export OPENMO_API_KEY in your shell profile or PowerShell session.',
      'Run codex in any repository to verify streaming Responses API output.',
    ],
    stepsZh: [
      '在 OpenMo 控制台（/keys）创建关联 OpenAI（或 DeepSeek）分组的 API Key。',
      '在 ~/.codex/config.toml 中写入 [model_providers.openmo] 配置并开启 wire_api = "responses"。',
      '在终端设置 OPENMO_API_KEY 环境变量。',
      '在代码仓库目录运行 codex，验证流式输出与低价计费。',
    ],
    faqsEn: [
      {
        q: 'Why should I set wire_api = "responses" in Codex CLI?',
        a: 'Current Codex CLI versions rely on OpenAI Responses API semantics (/v1/responses) for reasoning traces and structured tool calls. OpenMo supports /v1/responses natively.',
      },
      {
        q: 'How much does GPT-6.3 Astra cost through OpenMo?',
        a: 'Check the live table below — OpenMo bills OpenAI GPT-6.x models at the public group multiplier (currently 0.2x official rates, saving 80%).',
      },
    ],
    faqsZh: [
      {
        q: '为什么 Codex CLI 建议配置 wire_api = "responses"？',
        a: '新版 Codex CLI 依赖 OpenAI Responses API（/v1/responses）输出推理过程与工具调用，OpenMo 原生完整兼容该协议。',
      },
      {
        q: '在 Codex CLI 里跑 GPT-6.3 Astra 成本是多少？',
        a: '参考下方实时价格表，OpenMo OpenAI 分组当前按官方 0.2x（2 折）计费，较官方原价直省 80%。',
      },
    ],
  },
  {
    slug: 'opencode',
    name: 'OpenCode',
    primaryKeywordEn: 'OpenCode API Provider',
    summaryEn:
      'Configure OpenMo as a custom OpenCode API provider to switch seamlessly between Claude Sonnet 5.5, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1 on one pay-as-you-go balance.',
    summaryZh:
      '将 OpenMo 配置为 OpenCode 的自定义 API Provider，一个按量付费美元余额即可自由切换 Claude Sonnet 5.5、GPT-6.3 Astra、DeepSeek V4.1、GLM 5.4、Kimi K3.1。',
    configLabel: 'opencode.json',
    envLabel: 'Shell / PowerShell',
    configSnippet: (origin) => `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "openmo": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "OpenMo",
      "options": {
        "baseURL": "${origin}/v1",
        "apiKey": "{env:OPENMO_API_KEY}"
      },
      "models": {
        "claude-sonnet-5-5": { "name": "Claude Sonnet 5.5" },
        "gpt-6.3-astra": { "name": "GPT-6.3 Astra" },
        "deepseek-v4.1-flash": { "name": "DeepSeek V4.1 Flash" },
        "glm-5.4": { "name": "GLM 5.4" },
        "kimi-k3.1-pro": { "name": "Kimi K3.1 Pro" }
      }
    }
  },
  "model": "openmo/claude-sonnet-5-5"
}`,
    envSnippet: () => `# macOS / Linux
export OPENMO_API_KEY="sk-your-openmo-api-key"
opencode

# Windows PowerShell
$env:OPENMO_API_KEY="sk-your-openmo-api-key"
opencode`,
    recommendedModels: ['claude-sonnet-5-5', 'gpt-6.3-astra', 'deepseek-v4.1-flash', 'glm-5.4', 'kimi-k3.1-pro'],
    stepsEn: [
      'Generate an API key in your OpenMo dashboard (/keys).',
      'Create opencode.json in your project root or ~/.config/opencode/opencode.json with baseURL pointing to /v1.',
      'Export OPENMO_API_KEY in your terminal.',
      'Start opencode and switch models anytime with /models.',
    ],
    stepsZh: [
      '在 OpenMo 控制台（/keys）创建 API Key。',
      '在项目根目录或 ~/.config/opencode/opencode.json 中粘贴上方配置。',
      '导出环境变量 OPENMO_API_KEY。',
      '启动 opencode，随时通过 /models 在多款低价模型间切换。',
    ],
    faqsEn: [
      {
        q: 'Can I also use Anthropic native SDK mode inside OpenCode?',
        a: 'Yes. Set "npm": "@ai-sdk/anthropic" with baseURL pointing to https://openmo.dev/v1 for Claude models if you want native Anthropic prompt caching.',
      },
    ],
    faqsZh: [
      {
        q: 'OpenCode 里想开启原生 Anthropic 提示词缓存怎么配？',
        a: '将 provider 中的 npm 改为 "@ai-sdk/anthropic"，baseURL 保持 https://openmo.dev/v1 即可完整触发 Claude 提示词缓存。',
      },
    ],
  },
  {
    slug: 'claude-code',
    name: 'Claude Code',
    primaryKeywordEn: 'Claude Code Custom API',
    summaryEn:
      'Point Anthropic Claude Code to OpenMo as an alternative API provider via ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN. Keep native prompt caching while saving up to 70% vs official API pricing.',
    summaryZh:
      '通过 ANTHROPIC_BASE_URL 与 ANTHROPIC_AUTH_TOKEN 将 Claude Code 接入 OpenMo 自定义 API 网关，完整保留原生提示词缓存，较官方 API 直省 70%。',
    configLabel: 'macOS / Linux (~/.zshrc)',
    envLabel: 'Windows PowerShell',
    configSnippet: (origin) => `export ANTHROPIC_BASE_URL="${origin}"
export ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
export ANTHROPIC_MODEL="claude-sonnet-5-5"
claude`,
    envSnippet: (origin) => `$env:ANTHROPIC_BASE_URL="${origin}"
$env:ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
$env:ANTHROPIC_MODEL="claude-sonnet-5-5"
claude`,
    recommendedModels: ['claude-sonnet-5-5', 'claude-opus-5-5', 'claude-sonnet-5', 'claude-haiku-5-5'],
    stepsEn: [
      'Install Claude Code CLI: npm install -g @anthropic-ai/claude-code.',
      'Create an API key in OpenMo (/keys) linked to the Claude group.',
      'Set ANTHROPIC_BASE_URL to the root domain (no trailing /v1) and ANTHROPIC_AUTH_TOKEN to your key.',
      'Run claude in your workspace — prompt caching and tool use work automatically.',
    ],
    stepsZh: [
      '安装 Claude Code CLI：npm install -g @anthropic-ai/claude-code。',
      '在 OpenMo 控制台（/keys）创建绑定 Claude 分组的 API Key。',
      '设置 ANTHROPIC_BASE_URL 为根域名（末尾不要带 /v1）和 ANTHROPIC_AUTH_TOKEN。',
      '在项目目录执行 claude 即可按 0.3x 官方价直接开始编码。',
    ],
    faqsEn: [
      {
        q: 'Why am I getting 404 when setting ANTHROPIC_BASE_URL?',
        a: 'Make sure ANTHROPIC_BASE_URL does NOT end with /v1. Claude Code automatically appends /v1/messages.',
      },
      {
        q: 'Should I use Claude Pro/Max subscription or OpenMo pay-as-you-go API?',
        a: 'Check /pricing/claude-code to run our interactive cost calculator comparing $20 Pro / $100–$200 Max plans against OpenMo pay-as-you-go token rates.',
      },
    ],
    faqsZh: [
      {
        q: '配置 ANTHROPIC_BASE_URL 后报 404 怎么解决？',
        a: '请检查 ANTHROPIC_BASE_URL 末尾不要加 /v1，Claude Code 会自动拼接 /v1/messages。',
      },
      {
        q: '官方 Pro/Max 订阅和 OpenMo 按量 API 怎么选？',
        a: '可以直接打开 /pricing/claude-code 使用交互式月度成本计算器，对比 $20 Pro / $100–$200 Max 与按量实付。',
      },
    ],
  },
  {
    slug: 'cline',
    name: 'Cline',
    primaryKeywordEn: 'Cline Custom API',
    summaryEn:
      'Connect Cline (VS Code / Cursor) to OpenMo custom API endpoints. Use Anthropic custom base URL for Claude prompt caching or OpenAI Compatible mode for DeepSeek V4.1, GPT-6.3, GLM 5.4, and MiniMax M4.',
    summaryZh:
      '在 VS Code / Cursor 的 Cline 插件中接入 OpenMo 自定义 API：Claude 走原生 Anthropic 自定义端点保留缓存，DeepSeek V4.1 / GPT-6.3 / GLM 5.4 / MiniMax M4 走 OpenAI Compatible 模式。',
    configLabel: 'Cline Settings',
    envLabel: 'Quick cURL Verification',
    configSnippet: (origin) => `# Option A — Anthropic Native (Best for Claude Prompt Caching)
API Provider: Anthropic
Use custom base URL: Checked
Base URL: ${origin}
API Key:  sk-your-openmo-api-key
Model:    claude-sonnet-5-5

# Option B — OpenAI Compatible (DeepSeek / GPT-6 / GLM / Kimi / MiniMax)
API Provider: OpenAI Compatible
Base URL: ${origin}/v1
API Key:  sk-your-openmo-api-key
Model ID: deepseek-v4.1-flash`,
    envSnippet: (origin) => `curl ${origin}/v1/chat/completions \\
  -H "Authorization: Bearer sk-your-openmo-api-key" \\
  -H "Content-Type: application/json" \\
  -d '{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"Ping"}]}'`,
    recommendedModels: ['claude-sonnet-5-5', 'deepseek-v4.1-flash', 'glm-5.4', 'MiniMax-M4'],
    stepsEn: [
      'Open Cline in VS Code and click the Settings gear icon.',
      'Select Anthropic (with custom base URL) for Claude or OpenAI Compatible for DeepSeek, GPT-6, GLM, and MiniMax.',
      'Enter the matching Base URL and paste your OpenMo API key.',
      'Choose an exact model ID from /model-plaza and click Done.',
    ],
    stepsZh: [
      '打开 VS Code 里的 Cline 侧边栏并点右上角设置图标。',
      '用 Claude 选 Anthropic（勾选自定义 Base URL），用 DeepSeek/GPT-6/GLM/MiniMax 选 OpenAI Compatible。',
      '填入对应的 Base URL 与 OpenMo API Key。',
      '填入模型广场上的准确 Model ID 点击保存即可开始任务。',
    ],
    faqsEn: [
      {
        q: 'Does Cline show real token caching savings with OpenMo?',
        a: 'Yes. In Anthropic custom base URL mode, Cline sends prompt-cache breakpoints and OpenMo bills cache reads at 0.3x official cache-read rates.',
      },
    ],
    faqsZh: [
      {
        q: 'Cline 接 OpenMo 后能享受提示词缓存省钱吗？',
        a: '可以。选择 Anthropic + 自定义 Base URL 模式，Cline 会自动发送缓存断点，OpenMo 在官方缓存读价基础上再叠 0.3x 倍率。',
      },
    ],
  },
  {
    slug: 'roo-code',
    name: 'Roo Code',
    primaryKeywordEn: 'Roo Code Custom API',
    summaryEn:
      'Set up Roo Code multi-mode API profiles (Architect, Code, Debug) on OpenMo. Combine discounted Claude Opus/Sonnet or GPT-6.3 for architecture with ultra-cheap DeepSeek V4.1 Flash or GLM 5.4 for edits.',
    summaryZh:
      '为 Roo Code 的 Architect / Code / Debug 模式配置 OpenMo 自定义 API：架构与疑难调试用 2–3 折 Claude / GPT-6.3，日常写码用超低价 DeepSeek V4.1 Flash 或 GLM 5.4。',
    configLabel: 'Roo Code Provider Profiles',
    envLabel: 'Quick cURL Verification',
    configSnippet: (origin) => `# Profile 1: Architect / Complex Debugging (Anthropic Custom Base URL)
API Provider: Anthropic (Use custom base URL: ON)
Base URL: ${origin}
API Key:  sk-your-openmo-api-key
Model:    claude-opus-5-5 (or claude-sonnet-5-5)

# Profile 2: Fast Budget Coding (OpenAI Compatible)
API Provider: OpenAI Compatible
Base URL: ${origin}/v1
API Key:  sk-your-openmo-api-key
Model ID: deepseek-v4.1-flash (or glm-5.4 / MiniMax-M4)`,
    envSnippet: (origin) => `curl ${origin}/v1/models -H "Authorization: Bearer sk-your-openmo-api-key"`,
    recommendedModels: ['claude-opus-5-5', 'claude-sonnet-5-5', 'deepseek-v4.1-flash', 'glm-5.4', 'MiniMax-M4'],
    stepsEn: [
      'Open Roo Code Settings → Providers and create two profiles (Architect + Fast Code).',
      'Configure Anthropic with custom base URL for Claude models and OpenAI Compatible for DeepSeek/GLM/GPT-6.',
      'Paste your OpenMo API key and exact model IDs from /model-plaza.',
      'Bind each mode in Roo Code to its corresponding profile to balance reasoning quality and cost.',
    ],
    stepsZh: [
      '打开 Roo Code 设置 → Providers，分别新建「Architect 架构档」与「高速低价编码档」。',
      'Claude 模型选 Anthropic 自定义 Base URL，DeepSeek / GLM / GPT-6 选 OpenAI Compatible。',
      '填入 OpenMo 密钥和模型广场上的精确 Model ID。',
      '把两个配置档分别绑定到 Architect 与 Code 模式，兼顾质量与极致性价比。',
    ],
    faqsEn: [
      {
        q: 'Can multiple Roo Code profiles share one OpenMo balance?',
        a: 'Yes — every API key you create under your OpenMo account shares the same 1:1 USD wallet.',
      },
    ],
    faqsZh: [
      {
        q: 'Roo Code 建多个 Provider 配置档会分开扣费吗？',
        a: '所有配置档共用同一个 OpenMo 美元余额，也可以为不同分组单独生成 API Key 方便按模式核算消耗。',
      },
    ],
  },
]

const COMPARE_ALIASES: Record<string, string> = {
  'openrouter-alternatives': 'openrouter',
  'openrouter-alternative': 'openrouter',
  together: 'together-ai',
  togetherai: 'together-ai',
  packy: 'packyapi',
  'packy-api': 'packyapi',
  opencodego: 'opencode-go',
}

const GUIDE_ALIASES: Record<string, string> = {
  'codex-cli': 'codex',
  'openai-codex': 'codex',
  'open-code': 'opencode',
  claudecode: 'claude-code',
  'cline-vscode': 'cline',
  roocode: 'roo-code',
}

export function normalizeCompareSlug(raw: string | undefined | null): string {
  const cleaned = (raw ?? '').trim().replace(/^\/+|\/+$/g, '').toLowerCase()
  return COMPARE_ALIASES[cleaned] ?? cleaned
}

export function normalizeGuideSlug(raw: string | undefined | null): string {
  const cleaned = (raw ?? '').trim().replace(/^\/+|\/+$/g, '').toLowerCase()
  return GUIDE_ALIASES[cleaned] ?? cleaned
}

export function findCompareCompetitor(raw: string | undefined | null): CompareCompetitorSpec | undefined {
  const slug = normalizeCompareSlug(raw)
  return COMPARE_COMPETITORS.find((item) => item.slug === slug)
}

export function findToolGuide(raw: string | undefined | null): ToolGuideSpec | undefined {
  const slug = normalizeGuideSlug(raw)
  return TOOL_GUIDES.find((item) => item.slug === slug)
}

export function comparePath(slug: string, locale?: string): string {
  const base = `/compare/${encodeURIComponent(normalizeCompareSlug(slug))}`
  return locale ? localizedPublicPath(base, locale) : base
}

export function guidePath(slug: string, locale?: string): string {
  const base = `/guides/${encodeURIComponent(normalizeGuideSlug(slug))}`
  return locale ? localizedPublicPath(base, locale) : base
}

export function isChineseLocale(locale: string): boolean {
  return locale === 'zh' || locale === 'zh-TW'
}
