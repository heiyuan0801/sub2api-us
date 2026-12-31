package web

import (
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"
)

const (
	seoComparePrefix        = "/compare/"
	seoGuidesPrefix         = "/guides/"
	seoClaudeCodePricingKey = "claude-code"
)

type seoCompareRow struct {
	Feature    string
	OpenMo     string
	Competitor string
}

type seoGrowthFAQ struct {
	Question string
	Answer   string
}

type seoCompareCompetitor struct {
	Slug              string
	Name              string
	OfficialURL       string
	TaglineEN         string
	TaglineZH         string
	SummaryEN         string
	SummaryZH         string
	BestForOpenMoEN   []string
	BestForOpenMoZH   []string
	BestForOtherEN    []string
	BestForOtherZH    []string
	Rows              []seoCompareRow
	MigrationOldURL   string
	MigrationSampleID string
	FAQsEN            []seoGrowthFAQ
	FAQsZH            []seoGrowthFAQ
}

type seoToolGuide struct {
	Slug              string
	Name              string
	PrimaryKeywordEN  string
	SummaryEN         string
	SummaryZH         string
	ConfigFileLabel   string
	ConfigSnippetFmt  string // takes gateway origin (e.g. https://openmo.dev)
	EnvSnippetFmt     string // takes gateway origin
	RecommendedModels []string
	StepsEN           []string
	StepsZH           []string
	FAQsEN            []seoGrowthFAQ
	FAQsZH            []seoGrowthFAQ
}

type seoComparePage struct {
	Competitor seoCompareCompetitor
	Models     []PublicModelCatalogEntry
	Siblings   []seoCompareCompetitor
}

type seoToolGuidePage struct {
	Guide    seoToolGuide
	Models   []PublicModelCatalogEntry
	Siblings []seoToolGuide
}

var seoCompareCompetitors = []seoCompareCompetitor{
	{
		Slug:        "openrouter",
		Name:        "OpenRouter",
		OfficialURL: "https://openrouter.ai",
		TaglineEN:   "Discounted direct-rate unified API vs standard pass-through list pricing",
		TaglineZH:   "官方折扣直连统一 API 对比标准原价聚合路由",
		SummaryEN:   "OpenRouter is a well-known model router charging official list prices plus credit top-up fees. OpenMo is a unified OpenAI & Anthropic compatible gateway focused on discounted pay-as-you-go rates (30%–80% off official list rates on Claude, GPT, DeepSeek, GLM, Kimi, and MiniMax) with Zero Data Retention and 1:1 USD billing.",
		SummaryZH:   "OpenRouter 按模型官方原价计费并收取充值手续费；OpenMo 是兼容 OpenAI 与 Anthropic 协议的统一 API 网关，聚焦 Claude、GPT、DeepSeek、GLM、Kimi、MiniMax 等主流模型官方 2–7 折直连，提供零数据留存、1:1 美元计费与支付宝/微信/银行卡充值。",
		BestForOpenMoEN: []string{
			"Teams and coding-agent users (Claude Code, Codex CLI, OpenCode, Cline) who want 30%–80% lower token bills on frontier models.",
			"Developers needing native Anthropic /v1/messages + prompt caching alongside OpenAI /v1/responses and /v1/chat/completions.",
			"Global & China-based developers who want 1:1 USD parity, PDF receipts, team spend caps, and Card / Alipay / WeChat Pay checkout.",
		},
		BestForOpenMoZH: []string{
			"高频使用 Claude Code、Codex CLI、OpenCode、Cline 的开发者，希望主流大模型账单立省 30%–80%。",
			"需要同时稳定使用原生 Anthropic /v1/messages（含提示词缓存）与 OpenAI /v1/responses 协议的团队。",
			"需要 1:1 美元透明计费、团队额度上限、PDF 收据以及支持银行卡 / 支付宝 / 微信支付的全球开发者。",
		},
		BestForOtherEN: []string{
			"Users who need niche community fine-tunes, hundreds of experimental open-weight endpoints, or bring-your-own-key routing across 50+ inference providers.",
			"Projects relying on OpenRouter-specific model routing plugins or free community rate-limited tiers.",
		},
		BestForOtherZH: []string{
			"需要调用上百个小众开源权重或实验性社区微调模型的用户。",
			"强依赖 OpenRouter 专属插件路由或免费限速社区额度的测试场景。",
		},
		Rows: []seoCompareRow{
			{Feature: "Pricing vs Official List Rates", OpenMo: "Discounted (typically 0.2x–0.4x on major models; 0.3x Claude, 0.2x GPT, 0.31x DeepSeek)", Competitor: "Official list rates (+ credit purchase platform fee)"},
			{Feature: "OpenAI & Anthropic Native Protocols", OpenMo: "Native /v1/chat/completions, /v1/responses, and /v1/messages with prompt caching", Competitor: "OpenAI-compatible primary API; Anthropic bridge available"},
			{Feature: "Coding Agents (Claude Code, Codex, OpenCode, Cline)", OpenMo: "First-class setup guides and verified base URLs", Competitor: "Supported via OpenAI-compatible config"},
			{Feature: "Zero Data Retention (ZDR LLM)", OpenMo: "Gateway-wide ZDR by default — no prompt or completion storage or training", Competitor: "Configurable per provider with ZDR filter"},
			{Feature: "EU / GDPR Team Readiness", OpenMo: "Minimal billing metadata only, downloadable PDF receipts, scoped keys & spend caps", Competitor: "Multi-vendor routing requires auditing upstream sub-processors"},
			{Feature: "Billing & Payments", OpenMo: "1:1 USD pay-as-you-go, Card / Alipay / WeChat Pay (China billing), PDF receipts", Competitor: "USD credits via Card / Crypto (platform fee applies)"},
			{Feature: "First Top-Up Offer", OpenMo: "Configurable first top-up bonus (live promo shown on billing page)", Competitor: "Free rate-limited community models only"},
		},
		MigrationOldURL:   "https://openrouter.ai/api/v1",
		MigrationSampleID: "claude-sonnet-5-5",
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "How do I migrate from OpenRouter to OpenMo?",
				Answer:   "Replace base_url from https://openrouter.ai/api/v1 to https://openmo.dev/v1, swap your API key to an OpenMo sk-... key, and remove the provider prefix (for example use claude-sonnet-5-5 or deepseek-v4.1-flash). Your existing OpenAI SDK code works without other changes.",
			},
			{
				Question: "Is OpenMo actually cheaper than OpenRouter?",
				Answer:   "Yes for supported frontier models. While OpenRouter bills at official list prices plus credit top-up fees, OpenMo applies live group multipliers (such as 0.2x on OpenAI GPT-6.x, 0.3x on Claude, 0.31x on DeepSeek Official API, and 0.4x on GLM/Kimi/MiniMax) verifiable on our public Model Plaza.",
			},
			{
				Question: "Does OpenMo keep prompt caching discounts for Claude and DeepSeek?",
				Answer:   "Yes. Cache read tokens are billed at the discounted gateway multiplier on top of official cache-read pricing, which makes long-context coding agents like Claude Code and Cline substantially cheaper.",
			},
			{
				Question: "Is OpenMo a good OpenRouter EU alternative for GDPR-conscious teams?",
				Answer:   "Yes for teams needing gateway-wide Zero Data Retention (ZDR LLM), GDPR data minimization (only token counts, latency, and billing metadata are logged), downloadable PDF receipts, and 30%–80% lower frontier API costs without top-up fees.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "从 OpenRouter 迁移到 OpenMo 需要改很多代码吗？",
				Answer:   "只需 2 步：把 base_url 从 https://openrouter.ai/api/v1 改成 https://openmo.dev/v1，把 API Key 替换成 OpenMo 密钥，并将模型名去掉厂商前缀（如 claude-sonnet-5-5、deepseek-v4.1-flash）即可无缝运行。",
			},
			{
				Question: "OpenMo 相比 OpenRouter 能省多少钱？",
				Answer:   "OpenRouter 按官方原价并叠加平台充值手续费计费；OpenMo 对公开分组提供透明实时倍率（例如 OpenAI 0.2x、Claude 0.3x、DeepSeek 官方 API 0.31x、GLM/Kimi/MiniMax 0.4x），所有实时价格均可在模型广场核验。",
			},
			{
				Question: "迁移后 Claude 和 DeepSeek 的提示词缓存（Prompt Caching）还生效吗？",
				Answer:   "完全生效。缓存读取 Token 同样叠加网关折扣倍率计费，在 Claude Code、Cline、Roo Code 等长上下文编程场景下能进一步大幅降低成本。",
			},
			{
				Question: "欧洲或注重 GDPR / ZDR 的团队可以用 OpenMo 替代 OpenRouter 吗？",
				Answer:   "可以。OpenMo 默认全网关执行零数据留存（ZDR LLM），仅记录计费所需的 Token 数量与延迟元数据，支持按订单下载 PDF 收据和团队成员预算上限。",
			},
		},
	},
	{
		Slug:        "siliconflow",
		Name:        "SiliconFlow",
		OfficialURL: "https://siliconflow.cn",
		TaglineEN:   "Global frontier models (Claude + GPT + DeepSeek) in one USD gateway vs open-weight inference",
		TaglineZH:   "一站式覆盖 Claude + GPT + DeepSeek 全球旗舰模型，对比开源模型推理平台",
		SummaryEN:   "SiliconFlow focuses primarily on hosting open-weight Chinese and international models. OpenMo complements or replaces SiliconFlow when you need both discounted open-weight models (DeepSeek, GLM, Kimi, MiniMax) AND closed frontier models (Claude Sonnet/Opus, OpenAI GPT-6.x) under one API key and one USD balance.",
		SummaryZH:   "SiliconFlow（硅基流动）以开源权重推理托管见长；如果你不仅需要低价 DeepSeek、GLM、Kimi、MiniMax，还希望在同一把 API Key 下以官方 2–3 折直接调用 Claude、GPT-6 等闭源旗舰模型，OpenMo 是更省心的统一替代方案。",
		BestForOpenMoEN: []string{
			"Developers who switch between Claude, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1 inside one coding IDE.",
			"Users wanting discounted DeepSeek Official API rates (0.31x) alongside native Anthropic /v1/messages support.",
			"International teams needing USD billing, PDF receipts, and global edge access.",
		},
		BestForOpenMoZH: []string{
			"需要在同一款编程工具中随时切换 Claude、GPT-6.3 Astra、DeepSeek V4.1、GLM 5.4 与 Kimi K3.1 的开发者。",
			"希望同时享受 DeepSeek 官方 3 折与原生 Anthropic /v1/messages 协议的团队。",
			"需要全球低延迟访问、1:1 美元账单与 PDF 收据的出海团队。",
		},
		BestForOtherEN: []string{
			"Workloads strictly running open-weight image/audio/embedding pipelines hosted inside mainland China.",
			"Teams requiring dedicated self-hosted open-model GPU deployments on SiliconFlow.",
		},
		BestForOtherZH: []string{
			"仅运行国内开源多模态/Embedding 推理且无 Claude/GPT 闭源模型需求的业务。",
			"需要在硅基流动部署专属开源权重实例的团队。",
		},
		Rows: []seoCompareRow{
			{Feature: "Closed Frontier Models (Claude, GPT-6)", OpenMo: "Full native access at 0.2x–0.3x official rates", Competitor: "Not offered (open-weight focus)"},
			{Feature: "DeepSeek / GLM / Kimi / MiniMax", OpenMo: "All available under one key at 0.31x–0.4x official pricing", Competitor: "Strong open-weight catalog"},
			{Feature: "Claude Code & Codex CLI Compatibility", OpenMo: "Native Anthropic /v1/messages & OpenAI /v1/responses", Competitor: "OpenAI-compatible open-model endpoints only"},
			{Feature: "Billing & Receipts", OpenMo: "1:1 USD pay-as-you-go, Card / Alipay / WeChat Pay, PDF receipts", Competitor: "CNY / USD regional accounts"},
		},
		MigrationOldURL:   "https://api.siliconflow.cn/v1",
		MigrationSampleID: "deepseek-v4.1-flash",
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Can OpenMo replace SiliconFlow for DeepSeek and Qwen/GLM workloads?",
				Answer:   "Yes. Point your OpenAI SDK base_url to https://openmo.dev/v1 and keep using DeepSeek, GLM 5.4, Kimi K3.1, and MiniMax M4 at 0.31x–0.4x official pricing — while unlocking Claude and GPT-6 on the exact same balance.",
			},
			{
				Question: "Do I need separate keys for Chinese and US models on OpenMo?",
				Answer:   "No. A single OpenMo API key and USD balance covers DeepSeek, GLM, Kimi, MiniMax, Anthropic Claude, and OpenAI GPT models.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "用 OpenMo 替代 SiliconFlow 调用 DeepSeek/GLM 怎么切换？",
				Answer:   "只需把 OpenAI SDK 的 base_url 改为 https://openmo.dev/v1 并更换 OpenMo API Key，即可继续调用 DeepSeek、GLM 5.4、Kimi K3.1、MiniMax M4，同时解锁 Claude 与 GPT-6 系列。",
			},
			{
				Question: "国内外模型需要分开充值吗？",
				Answer:   "不需要，一把密钥与同一个美元余额即可通用全平台公开分组模型。",
			},
		},
	},
	{
		Slug:        "together-ai",
		Name:        "Together AI",
		OfficialURL: "https://www.together.ai",
		TaglineEN:   "Unified closed + open frontier models at 30%–80% off vs open-source GPU cloud",
		TaglineZH:   "统一闭源 + 开源旗舰低价网关对比开源 GPU 推理云",
		SummaryEN:   "Together AI specializes in open-source model hosting, fine-tuning, and dedicated GPU clusters. OpenMo is a lightweight, lower-cost API alternative when your main goal is calling frontier models (Claude, GPT-6, DeepSeek, GLM, Kimi, MiniMax) via OpenAI/Anthropic SDKs with zero infrastructure setup.",
		SummaryZH:   "Together AI 主打开源模型托管、微调与专属 GPU 集群；如果你的核心需求是免运维、低成本调用 Claude、GPT-6、DeepSeek、GLM、Kimi 等前沿大模型，OpenMo 提供更直接的 2–4 折按量付费网关。",
		BestForOpenMoEN: []string{
			"Teams that need Anthropic Claude and OpenAI GPT alongside DeepSeek and GLM in one endpoint.",
			"Cost-sensitive coding agents and production apps looking for lower per-million-token rates without minimum spend.",
			"Developers who want simple pay-as-you-go top-ups starting from $1 with instant PDF receipts.",
		},
		BestForOpenMoZH: []string{
			"同时需要 Anthropic Claude、OpenAI GPT 以及 DeepSeek/GLM 模型的研发团队。",
			"希望无最低消费门槛（$1 起充）、直接按低价 Token 付费的个人开发者与中小团队。",
		},
		BestForOtherEN: []string{
			"ML teams running custom LoRA/full fine-tuning jobs or renting dedicated H100/B200 GPU clusters.",
			"Workloads deploying proprietary custom checkpoints.",
		},
		BestForOtherZH: []string{
			"需要做 LoRA/全量微调训练或租用专属 H100/B200 GPU 集群的算法团队。",
		},
		Rows: []seoCompareRow{
			{Feature: "Frontier Proprietary Models (Claude, GPT-6)", OpenMo: "Yes — native protocols at 0.2x–0.3x official rates", Competitor: "No (open-weight focus)"},
			{Feature: "DeepSeek / GLM / Kimi / MiniMax", OpenMo: "Yes — 0.31x–0.4x official list rates", Competitor: "Selected open-weight releases"},
			{Feature: "Custom Fine-Tuning & Dedicated GPUs", OpenMo: "Not offered (pure API gateway)", Competitor: "Core platform feature"},
			{Feature: "Minimum Top-Up & Billing", OpenMo: "$1 minimum, 1:1 USD pay-as-you-go, zero monthly seat fee", Competitor: "Usage-based credits + enterprise GPU contracts"},
		},
		MigrationOldURL:   "https://api.together.xyz/v1",
		MigrationSampleID: "deepseek-v4-pro",
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "How do I switch an existing Together AI OpenAI SDK app to OpenMo?",
				Answer:   "Change base_url from https://api.together.xyz/v1 to https://openmo.dev/v1, replace your API key, and update the model ID to an OpenMo catalog model such as deepseek-v4-pro, gpt-6.3-astra, or claude-sonnet-5-5.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "原有 Together AI 项目迁移到 OpenMo 需要改动哪些地方？",
				Answer:   "只需将 base_url 从 https://api.together.xyz/v1 替换为 https://openmo.dev/v1，更换 OpenMo 密钥并选用模型广场中的模型 ID（如 deepseek-v4-pro、gpt-6.3-astra、claude-sonnet-5-5）即可。",
			},
		},
	},
	{
		Slug:        "packyapi",
		Name:        "PackyAPI",
		OfficialURL: "",
		TaglineEN:   "Transparent public pricing catalog, 1:1 USD billing, and zero-retention gateway alternative",
		TaglineZH:   "公开透明实时报价、1:1 美元计费与零数据留存的中转替代方案",
		SummaryEN:   "Developers comparing PackyAPI alternatives usually want transparent per-token pricing before signing up, reliable Claude Code / Codex CLI / OpenCode support, and clean billing with receipts. OpenMo publishes live input, output, and cache-read prices per model with no hidden exchange-rate markups.",
		SummaryZH:   "寻找 PackyAPI 替代方案的开发者通常最关注三点：注册前即可核验实时 Token 价格、Claude Code / Codex / OpenCode 稳定兼容、以及透明账单与收据。OpenMo 在模型广场公开每个模型的实时输入/输出/缓存单价与官方对比折扣，坚持 1:1 美元计费。",
		BestForOpenMoEN: []string{
			"Developers who want publicly auditable live pricing per model before depositing funds.",
			"Users needing global USD billing, downloadable PDF receipts, and team spend limits.",
			"Claude Code, Codex CLI, OpenCode, and Cline users looking for multi-provider fallback (Claude + GPT + DeepSeek + GLM + Kimi).",
		},
		BestForOpenMoZH: []string{
			"希望注册充值前就能在模型广场核对每个模型精确单价与倍率的开发者。",
			"需要 1:1 美元透明计费、可下载 PDF 收据与团队额度管控的用户。",
			"需要同时稳定接入 Claude、GPT-6、DeepSeek、GLM、Kimi、MiniMax 的编程工具重度用户。",
		},
		BestForOtherEN: []string{
			"Users who already hold prepaid quota or custom enterprise terms with their existing relay.",
		},
		BestForOtherZH: []string{
			"已在原平台预存较大额度或签订定制商务协议的存量用户。",
		},
		Rows: []seoCompareRow{
			{Feature: "Public Pre-Signup Price Transparency", OpenMo: "Full public Model Plaza with live official vs gateway comparison", Competitor: "Varies by group / often requires login"},
			{Feature: "Protocol Support", OpenMo: "Native Anthropic /v1/messages, OpenAI /v1/responses & /v1/chat/completions", Competitor: "Relay-dependent compatibility"},
			{Feature: "Multi-Model Coverage", OpenMo: "Claude 4.5–5.5, GPT-6.x Astra/Sol, DeepSeek V4.1, GLM 5.4, Kimi K3.1, MiniMax M4", Competitor: "Focused on selected relay channels"},
			{Feature: "Zero Data Retention & Receipts", OpenMo: "Documented ZDR architecture + per-order PDF receipts", Competitor: "Not uniformly documented"},
		},
		MigrationOldURL:   "https://your-previous-relay/v1",
		MigrationSampleID: "claude-sonnet-5-5",
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Can I use OpenMo as a drop-in PackyAPI alternative for Claude Code and Codex?",
				Answer:   "Yes. Set ANTHROPIC_BASE_URL=https://openmo.dev (for Claude Code) or base_url = \"https://openmo.dev/v1\" (for Codex CLI and OpenAI SDK clients) with your OpenMo API key. You can test with a $1 top-up first.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "OpenMo 可以直接替代 PackyAPI 接入 Claude Code 和 Codex 吗？",
				Answer:   "可以。Claude Code 只需将 ANTHROPIC_BASE_URL 设为 https://openmo.dev，Codex CLI 或 OpenAI SDK 将 base_url 设为 https://openmo.dev/v1 并替换为 OpenMo 密钥即可，最低 $1 起即可测试。",
			},
		},
	},
	{
		Slug:        "opencode-go",
		Name:        "OpenCode Go",
		OfficialURL: "",
		TaglineEN:   "Pay-as-you-go multi-model API gateway without fixed monthly subscription caps",
		TaglineZH:   "按量付费多模型 API 网关，告别固定月费与配额封顶",
		SummaryEN:   "OpenCode Go bundles hosted access for OpenCode users under fixed subscription tiers. If you prefer pure pay-as-you-go billing with no expiring monthly quota — plus full access to discounted Claude, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1 across OpenCode, Claude Code, Codex CLI, and Cline — OpenMo works directly as a custom OpenCode provider.",
		SummaryZH:   "OpenCode Go 面向 OpenCode 用户提供托管订阅套餐；如果你更希望纯按量付费、余额永不过期、不吃固定月费与周限额，并且能用同一把密钥同时驱动 OpenCode、Claude Code、Codex CLI 与 Cline，OpenMo 可直接作为 OpenCode 的自定义 Provider 接入。",
		BestForOpenMoEN: []string{
			"Developers who want pay-as-you-go credits that never expire instead of recurring monthly subscriptions.",
			"Users switching across OpenCode, Claude Code, Codex CLI, Cline, and Roo Code with one shared balance.",
			"Teams seeking deep token discounts (0.2x OpenAI, 0.3x Claude, 0.31x DeepSeek, 0.4x GLM/Kimi/MiniMax).",
		},
		BestForOpenMoZH: []string{
			"偏爱纯按量付费、拒绝月费浪费与周期限速的开发者。",
			"同时使用 OpenCode、Claude Code、Codex CLI、Cline 和 Roo Code，希望共用一个余额池的用户。",
			"希望直接拿到 Claude 3 折、GPT-6 2 折、DeepSeek 3 折与 GLM/Kimi 4 折底价的团队。",
		},
		BestForOtherEN: []string{
			"Users who want an all-inclusive flat-rate bundle strictly inside OpenCode without tracking token spend.",
		},
		BestForOtherZH: []string{
			"只想在 OpenCode 内按固定月费打包使用、不愿关心单次 Token 消耗的用户。",
		},
		Rows: []seoCompareRow{
			{Feature: "Billing Model", OpenMo: "Pure pay-as-you-go USD balance (no expiring monthly quota)", Competitor: "Fixed subscription bundle / quota windows"},
			{Feature: "Tool Lock-In", OpenMo: "Works in OpenCode, Claude Code, Codex CLI, Cline, Roo Code & custom apps", Competitor: "Tied primarily to OpenCode workflows"},
			{Feature: "Model Choice & Pricing", OpenMo: "35+ models with live discounted input/output/cache pricing", Competitor: "Plan-scoped model catalog"},
			{Feature: "Payment Options", OpenMo: "Card, Alipay & WeChat Pay (China billing), starting from $1", Competitor: "Standard subscription card billing"},
		},
		MigrationOldURL:   "https://opencode.ai/zen/v1",
		MigrationSampleID: "claude-sonnet-5-5",
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "How do I configure OpenMo as a custom provider inside OpenCode?",
				Answer:   "Add an OpenMo provider block in opencode.json pointing baseURL to https://openmo.dev/v1 with your OPENMO_API_KEY, then select any model such as claude-sonnet-5-5, gpt-6.3-astra, deepseek-v4.1-flash, or glm-5.4. See our dedicated /guides/opencode walkthrough for copy-paste config.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "如何在 OpenCode 里配置 OpenMo 作为自定义 API Provider？",
				Answer:   "在 opencode.json 中新增 provider 配置，将 baseURL 指向 https://openmo.dev/v1 并填入 OpenMo API Key，即可自由选用 claude-sonnet-5-5、gpt-6.3-astra、deepseek-v4.1-flash、glm-5.4 等模型，完整配置见 /guides/opencode。",
			},
		},
	},
}

var seoToolGuides = []seoToolGuide{
	{
		Slug:             "codex",
		Name:             "OpenAI Codex CLI",
		PrimaryKeywordEN: "Codex Custom API Endpoint",
		SummaryEN:        "Connect OpenAI Codex CLI to a custom OpenAI-compatible Responses API endpoint on OpenMo. Run GPT-6.3 Astra, GPT-6.2 Sol, and coding models at up to 80% off official API pricing with zero code changes.",
		SummaryZH:        "将 OpenAI Codex CLI 接入 OpenMo 自定义 Responses API 端点，无需修改工作流即可按官方 2 折（立省 80%）使用 GPT-6.3 Astra、GPT-6.2 Sol 等主力编程模型。",
		ConfigFileLabel:  "~/.codex/config.toml",
		ConfigSnippetFmt: `model_provider = "openmo"
model = "gpt-6.3-astra"
model_reasoning_effort = "high"

[model_providers.openmo]
name = "OpenMo"
base_url = "%s/v1"
env_key = "OPENMO_API_KEY"
wire_api = "responses"`,
		EnvSnippetFmt: `export OPENMO_API_KEY="sk-your-openmo-api-key"
codex`,
		RecommendedModels: []string{"gpt-6.3-astra", "gpt-6.2-sol", "deepseek-v4-pro", "deepseek-v4.1-flash"},
		StepsEN: []string{
			"Create an API key in your OpenMo console (/keys) with access to the OpenAI or DeepSeek group.",
			"Add the [model_providers.openmo] block to ~/.codex/config.toml with base_url pointing to /v1 and wire_api = \"responses\".",
			"Export OPENMO_API_KEY in your shell profile (~/.zshrc, ~/.bashrc, or Windows PowerShell $env:OPENMO_API_KEY).",
			"Run codex in your repository and verify responses stream directly through OpenMo.",
		},
		StepsZH: []string{
			"在 OpenMo 控制台（/keys）创建一把关联 OpenAI 或 DeepSeek 分组的 API Key。",
			"编辑 ~/.codex/config.toml，添加 [model_providers.openmo] 配置段，将 base_url 设为网关 /v1 并指定 wire_api = \"responses\"。",
			"在终端环境变量中设置 OPENMO_API_KEY（macOS/Linux 用 export，Windows PowerShell 用 $env:OPENMO_API_KEY）。",
			"在项目根目录执行 codex，即可享受稳定流式输出与低至 0.2x 的透明计费。",
		},
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Does Codex CLI require wire_api = \"responses\" on OpenMo?",
				Answer:   "Yes. Modern Codex CLI versions speak the OpenAI Responses API (/v1/responses). OpenMo natively supports both /v1/responses and /v1/chat/completions, so setting wire_api = \"responses\" enables full reasoning and tool-calling support.",
			},
			{
				Question: "Can I use GPT-6.3 Astra on Codex CLI at a discount?",
				Answer:   "Yes. OpenMo bills OpenAI GPT-6.x models at the live public group rate (0.2x official pricing — $1.60/$8.00 per 1M tokens for gpt-6.3-astra vs $8/$40 official).",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "Codex CLI 接入 OpenMo 必须配置 wire_api = \"responses\" 吗？",
				Answer:   "建议显式配置 wire_api = \"responses\"。OpenMo 原生完整支持 OpenAI /v1/responses 与流式工具调用，能充分发挥 GPT-6.3 Astra 的推理与补丁生成能力。",
			},
			{
				Question: "在 Codex CLI 中使用 GPT-6.3 Astra 收费多少？",
				Answer:   "按 OpenMo 公开 OpenAI 分组实时倍率计费（当前 0.2x 官方价，gpt-6.3-astra 仅 $1.60 / $8.00 每百万 Token，相比官方 $8 / $40 立省 80%）。",
			},
		},
	},
	{
		Slug:             "opencode",
		Name:             "OpenCode",
		PrimaryKeywordEN: "OpenCode API Provider",
		SummaryEN:        "Use OpenMo as a custom OpenCode API provider to access Claude Sonnet 5.5, Claude Opus 5.5, GPT-6.3 Astra, DeepSeek V4.1, GLM 5.4, and Kimi K3.1 on one pay-as-you-go USD balance with no monthly subscription lock-in.",
		SummaryZH:        "将 OpenMo 配置为 OpenCode 的自定义 API Provider，一个按量付费美元余额即可随时切换 Claude Sonnet 5.5、GPT-6.3 Astra、DeepSeek V4.1、GLM 5.4、Kimi K3.1，无需固定月费订阅。",
		ConfigFileLabel:  "opencode.json",
		ConfigSnippetFmt: `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "openmo": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "OpenMo",
      "options": {
        "baseURL": "%s/v1",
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
		EnvSnippetFmt: `export OPENMO_API_KEY="sk-your-openmo-api-key"
opencode`,
		RecommendedModels: []string{"claude-sonnet-5-5", "gpt-6.3-astra", "deepseek-v4.1-flash", "glm-5.4", "kimi-k3.1-pro"},
		StepsEN: []string{
			"Generate an OpenMo API key at /keys.",
			"Save opencode.json in your project root or ~/.config/opencode/opencode.json with baseURL set to /v1.",
			"Export OPENMO_API_KEY in your terminal environment.",
			"Launch opencode and use /models to switch between Claude, GPT-6.3, DeepSeek, GLM 5.4, and Kimi K3.1 anytime.",
		},
		StepsZH: []string{
			"在 OpenMo 控制台（/keys）生成 API Key。",
			"在项目根目录或 ~/.config/opencode/opencode.json 写入上方 JSON 配置，将 baseURL 指向网关 /v1。",
			"在终端导出 OPENMO_API_KEY 环境变量。",
			"运行 opencode，输入 /models 即可随时按需切换 Claude、GPT-6.3、DeepSeek、GLM 5.4、Kimi K3.1。",
		},
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Can I use Anthropic native format inside OpenCode as well?",
				Answer:   "Yes. If you prefer @ai-sdk/anthropic for Claude models with prompt caching, configure a second provider block with baseURL set to https://openmo.dev/v1 and npm set to @ai-sdk/anthropic.",
			},
			{
				Question: "Why use OpenMo instead of a fixed OpenCode subscription?",
				Answer:   "Pay-as-you-go credits never expire, let you mix discounted frontier models (0.2x–0.4x official pricing), and work across OpenCode, Claude Code, Codex CLI, and Cline simultaneously.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "OpenCode 里可以用原生 Anthropic 协议接入 Claude 吗？",
				Answer:   "可以。只需把 provider 的 npm 改为 @ai-sdk/anthropic 并保持 baseURL 为 https://openmo.dev/v1，即可获得完整的原生 Claude 提示词缓存体验。",
			},
			{
				Question: "相比固定月费套餐，OpenMo 自定义 Provider 有什么优势？",
				Answer:   "纯按量付费无过期焦虑、不限工具绑定（同一余额可同时给 OpenCode、Claude Code、Codex、Cline 用），且主流模型普遍享官方 2–4 折。",
			},
		},
	},
	{
		Slug:             "claude-code",
		Name:             "Claude Code",
		PrimaryKeywordEN: "Claude Code Custom API",
		SummaryEN:        "Connect Anthropic Claude Code to OpenMo as a custom alternative API provider using ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN. Keep native prompt caching while saving up to 70% vs official API rates.",
		SummaryZH:        "通过 ANTHROPIC_BASE_URL 与 ANTHROPIC_AUTH_TOKEN 将 Claude Code 快速接入 OpenMo 替代 API 网关，保留原生提示词缓存，较官方 API 费率直省 70%。",
		ConfigFileLabel:  "~/.zshrc or ~/.bashrc (macOS / Linux)",
		ConfigSnippetFmt: `export ANTHROPIC_BASE_URL="%s"
export ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
export ANTHROPIC_MODEL="claude-sonnet-5-5"
claude`,
		EnvSnippetFmt: `# Windows PowerShell
$env:ANTHROPIC_BASE_URL="%s"
$env:ANTHROPIC_AUTH_TOKEN="sk-your-openmo-api-key"
$env:ANTHROPIC_MODEL="claude-sonnet-5-5"
claude`,
		RecommendedModels: []string{"claude-sonnet-5-5", "claude-opus-5-5", "claude-sonnet-5", "claude-haiku-5-5"},
		StepsEN: []string{
			"Install Claude Code CLI (npm install -g @anthropic-ai/claude-code).",
			"Create an API key in your OpenMo dashboard (/keys) assigned to the Claude group.",
			"Set ANTHROPIC_BASE_URL to the root domain (without a trailing /v1) and ANTHROPIC_AUTH_TOKEN to your OpenMo key.",
			"Run claude inside your project — prompt caching and tool calling work natively at 0.3x official rates.",
		},
		StepsZH: []string{
			"安装官方 Claude Code CLI（npm install -g @anthropic-ai/claude-code）。",
			"在 OpenMo 后台（/keys）创建关联 Claude 分组的 API Key。",
			"配置 ANTHROPIC_BASE_URL 为站点根域名（注意末尾不要带 /v1）及 ANTHROPIC_AUTH_TOKEN 为你的 OpenMo 密钥。",
			"在项目目录下运行 claude，即可以官方 3 折使用完整原生工具调用与提示词缓存。",
		},
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Should ANTHROPIC_BASE_URL include /v1 for Claude Code?",
				Answer:   "No. Claude Code automatically appends /v1/messages to ANTHROPIC_BASE_URL. Always use the root URL (https://openmo.dev) without /v1 to avoid 404 errors.",
			},
			{
				Question: "How does pay-as-you-go on OpenMo compare to Claude Pro ($20) or Max ($100–$200)?",
				Answer:   "With prompt caching and OpenMo's 0.3x rate, light-to-medium developers often spend $5–$18/month with zero 5-hour rate-limit lockouts. Use our interactive calculator on /pricing/claude-code to estimate your exact monthly spend.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "Claude Code 的 ANTHROPIC_BASE_URL 末尾需要加 /v1 吗？",
				Answer:   "不要加 /v1。Claude Code 会自动在 ANTHROPIC_BASE_URL 后拼接 /v1/messages，直接填 https://openmo.dev 即可。",
			},
			{
				Question: "用 OpenMo 按量付费对比 Claude Pro ($20) / Max ($100–$200) 划算吗？",
				Answer:   "在开启提示词缓存叠加 OpenMo 0.3x 费率下，中轻度开发月消耗通常仅 $5–$18，且没有官方订阅 5 小时额度窗口锁死问题。可在 /pricing/claude-code 直接用交互计算器对比。",
			},
		},
	},
	{
		Slug:             "cline",
		Name:             "Cline",
		PrimaryKeywordEN: "Cline Custom API",
		SummaryEN:        "Configure Cline in VS Code / Cursor with OpenMo as a custom OpenAI-compatible or Anthropic API provider. Cut autonomous agent loop costs by 60%–80% using Claude Sonnet 5.5, DeepSeek V4.1, GLM 5.4, or MiniMax M4.",
		SummaryZH:        "在 VS Code / Cursor 的 Cline 插件中配置 OpenMo 自定义 API 端点，使用 Claude Sonnet 5.5、DeepSeek V4.1、GLM 5.4 或 MiniMax M4，将 Agent 循环开发成本直降 60%–80%。",
		ConfigFileLabel:  "Cline Settings → API Provider",
		ConfigSnippetFmt: `API Provider: OpenAI Compatible (or Anthropic with Custom Base URL)
Base URL:     %s/v1   (Anthropic mode: %s)
API Key:      sk-your-openmo-api-key
Model ID:     claude-sonnet-5-5  (or deepseek-v4.1-flash / glm-5.4)`,
		EnvSnippetFmt: `# Test the same key via cURL before pasting into Cline:
curl %s/v1/chat/completions \
  -H "Authorization: Bearer sk-your-openmo-api-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"deepseek-v4.1-flash","messages":[{"role":"user","content":"Hello"}]}'`,
		RecommendedModels: []string{"claude-sonnet-5-5", "deepseek-v4.1-flash", "glm-5.4", "MiniMax-M4"},
		StepsEN: []string{
			"Open the Cline extension panel in VS Code and click the gear icon (Settings).",
			"Choose 'OpenAI Compatible' (for DeepSeek, GPT, GLM, Kimi, MiniMax) or 'Anthropic' + 'Use custom base URL' (for Claude with prompt caching).",
			"Enter https://openmo.dev/v1 (OpenAI Compatible) or https://openmo.dev (Anthropic mode) and paste your OpenMo API key.",
			"Enter an exact model ID from /model-plaza (such as claude-sonnet-5-5 or deepseek-v4.1-flash) and save.",
		},
		StepsZH: []string{
			"在 VS Code 中打开 Cline 侧边栏并点击右上角设置图标。",
			"调用 DeepSeek/GPT/GLM/Kimi 选「OpenAI Compatible」；调用 Claude 并启用提示词缓存选「Anthropic」并勾选「Use custom base URL」。",
			"填入 Base URL：OpenAI 模式填 https://openmo.dev/v1，Anthropic 模式填 https://openmo.dev，并粘贴 OpenMo API Key。",
			"在 Model ID 输入模型广场上的准确模型名（如 claude-sonnet-5-5 或 deepseek-v4.1-flash）保存即可使用。",
		},
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Which Cline mode is cheaper for Claude models: Anthropic or OpenAI Compatible?",
				Answer:   "Choose Anthropic + Use custom base URL (https://openmo.dev) for Claude models so Cline sends native prompt-cache breakpoints, reducing repeated context reads by up to 90% on top of OpenMo's 0.3x discount.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "Cline 里调用 Claude 选 Anthropic 模式还是 OpenAI Compatible 更省钱？",
				Answer:   "调用 Claude 建议选 Anthropic + 自定义 Base URL（https://openmo.dev），可完整触发提示词缓存断点，在 0.3x 折扣基础上进一步节省重复上下文读费用。",
			},
		},
	},
	{
		Slug:             "roo-code",
		Name:             "Roo Code",
		PrimaryKeywordEN: "Roo Code Custom API",
		SummaryEN:        "Set up Roo Code multi-mode coding profiles (Architect, Code, Debug) with OpenMo custom API endpoints. Pair Claude Opus 5.5 or GPT-6.3 Astra for architecture with ultra-cheap DeepSeek V4.1 Flash or GLM 5.4 for edits.",
		SummaryZH:        "为 Roo Code 的 Architect / Code / Debug 多模式配置 OpenMo 自定义 API：架构规划用 2–3 折 Claude Opus 5.5 / GPT-6.3 Astra，日常写码用超低价 DeepSeek V4.1 Flash 或 GLM 5.4。",
		ConfigFileLabel:  "Roo Code Settings → Provider Profiles",
		ConfigSnippetFmt: `# Profile 1 — Architect / Complex Tasks (Anthropic Custom Base URL)
API Provider: Anthropic  (Use custom base URL: enabled)
Base URL:     %s
API Key:      sk-your-openmo-api-key
Model:        claude-opus-5-5 (or claude-sonnet-5-5)

# Profile 2 — Fast Low-Cost Coding (OpenAI Compatible)
API Provider: OpenAI Compatible
Base URL:     %s/v1
API Key:      sk-your-openmo-api-key
Model ID:     deepseek-v4.1-flash (or glm-5.4 / MiniMax-M4)`,
		EnvSnippetFmt: `# Verify OpenMo model availability via cURL:
curl %s/v1/models -H "Authorization: Bearer sk-your-openmo-api-key"`,
		RecommendedModels: []string{"claude-opus-5-5", "claude-sonnet-5-5", "deepseek-v4.1-flash", "glm-5.4", "MiniMax-M4"},
		StepsEN: []string{
			"Open Roo Code Settings → Providers and create two profiles: one for planning (Anthropic mode) and one for fast edits (OpenAI Compatible).",
			"For the Anthropic profile, enable 'Use custom base URL', set https://openmo.dev, and select claude-sonnet-5-5 or claude-opus-5-5.",
			"For the fast budget profile, choose 'OpenAI Compatible', set https://openmo.dev/v1, and enter deepseek-v4.1-flash or glm-5.4.",
			"Assign each profile to Roo Code's Architect, Code, and Ask modes to maximize quality per dollar.",
		},
		StepsZH: []string{
			"打开 Roo Code 设置 → Providers，建议建两个配置档：一个用于 Architect 规划，一个用于日常高速编码。",
			"规划档选 Anthropic 并开启自定义 Base URL（https://openmo.dev），模型选 claude-sonnet-5-5 或 claude-opus-5-5。",
			"日常编码档选 OpenAI Compatible，Base URL 填 https://openmo.dev/v1，模型填 deepseek-v4.1-flash 或 glm-5.4。",
			"在 Roo Code 的不同模式中绑定对应配置档，兼顾顶级推理质量与极致低价。",
		},
		FAQsEN: []seoGrowthFAQ{
			{
				Question: "Can Roo Code share one OpenMo API key across multiple provider profiles?",
				Answer:   "Yes. If your OpenMo key is bound to a multi-model group (or you create per-group keys under the same balance), all Roo Code modes draw cleanly from one USD wallet.",
			},
		},
		FAQsZH: []seoGrowthFAQ{
			{
				Question: "Roo Code 的多个模式配置档可以共用同一个 OpenMo 余额吗？",
				Answer:   "可以。所有配置档共用同一个 OpenMo 美元余额，也可以按需为不同分组分别创建独立 API Key 方便统计用量。",
			},
		},
	},
}

func seoNormalizeCompareSlug(raw string) string {
	decoded, err := url.PathUnescape(strings.TrimSpace(raw))
	if err != nil {
		decoded = strings.TrimSpace(raw)
	}
	slug := strings.ToLower(strings.Trim(decoded, "/"))
	switch slug {
	case "openrouter-alternatives", "openrouter-alternative":
		return "openrouter"
	case "together", "togetherai":
		return "together-ai"
	case "packy", "packy-api":
		return "packyapi"
	case "opencodego":
		return "opencode-go"
	default:
		return slug
	}
}

func seoNormalizeGuideSlug(raw string) string {
	decoded, err := url.PathUnescape(strings.TrimSpace(raw))
	if err != nil {
		decoded = strings.TrimSpace(raw)
	}
	slug := strings.ToLower(strings.Trim(decoded, "/"))
	switch slug {
	case "codex-cli", "openai-codex":
		return "codex"
	case "open-code":
		return "opencode"
	case "claudecode":
		return "claude-code"
	case "cline-vscode":
		return "cline"
	case "roocode":
		return "roo-code"
	default:
		return slug
	}
}

func seoComparePath(slug string) string {
	return seoComparePrefix + url.PathEscape(slug)
}

func seoGuidePath(slug string) string {
	return seoGuidesPrefix + url.PathEscape(slug)
}

func seoAllComparePaths() []string {
	out := make([]string, 0, len(seoCompareCompetitors))
	for _, c := range seoCompareCompetitors {
		out = append(out, seoComparePath(c.Slug))
	}
	return out
}

func seoAllGuidePaths() []string {
	out := make([]string, 0, len(seoToolGuides))
	for _, g := range seoToolGuides {
		out = append(out, seoGuidePath(g.Slug))
	}
	return out
}

func seoMatchCompareCompetitor(rawSlug string, catalog []PublicModelCatalogEntry) (*seoComparePage, bool) {
	target := seoNormalizeCompareSlug(rawSlug)
	if target == "" || strings.Contains(target, "/") {
		return nil, false
	}
	var matched *seoCompareCompetitor
	siblings := make([]seoCompareCompetitor, 0, len(seoCompareCompetitors)-1)
	for i := range seoCompareCompetitors {
		item := seoCompareCompetitors[i]
		if item.Slug == target {
			c := item
			matched = &c
		} else {
			siblings = append(siblings, item)
		}
	}
	if matched == nil {
		return nil, false
	}
	return &seoComparePage{
		Competitor: *matched,
		Models:     seoPickFeaturedModels(catalog, []string{"claude-sonnet-5-5", "claude-opus-5-5", "gpt-6.3-astra", "deepseek-v4.1-flash", "deepseek-v4-pro", "glm-5.4", "kimi-k3.1-pro", "MiniMax-M4"}, 8),
		Siblings:   siblings,
	}, true
}

func seoMatchToolGuide(rawSlug string, catalog []PublicModelCatalogEntry) (*seoToolGuidePage, bool) {
	target := seoNormalizeGuideSlug(rawSlug)
	if target == "" || strings.Contains(target, "/") {
		return nil, false
	}
	var matched *seoToolGuide
	siblings := make([]seoToolGuide, 0, len(seoToolGuides)-1)
	for i := range seoToolGuides {
		item := seoToolGuides[i]
		if item.Slug == target {
			g := item
			matched = &g
		} else {
			siblings = append(siblings, item)
		}
	}
	if matched == nil {
		return nil, false
	}
	return &seoToolGuidePage{
		Guide:    *matched,
		Models:   seoPickFeaturedModels(catalog, matched.RecommendedModels, 6),
		Siblings: siblings,
	}, true
}

func seoPickFeaturedModels(catalog []PublicModelCatalogEntry, preferred []string, limit int) []PublicModelCatalogEntry {
	if len(catalog) == 0 || limit <= 0 {
		return nil
	}
	byLower := make(map[string]PublicModelCatalogEntry, len(catalog))
	for _, m := range catalog {
		key := strings.ToLower(strings.TrimSpace(m.Name))
		if _, exists := byLower[key]; !exists {
			byLower[key] = m
		}
	}
	out := make([]PublicModelCatalogEntry, 0, limit)
	used := make(map[string]struct{}, limit)
	for _, name := range preferred {
		key := strings.ToLower(strings.TrimSpace(name))
		if m, ok := byLower[key]; ok {
			out = append(out, m)
			used[key] = struct{}{}
			if len(out) >= limit {
				return out
			}
		}
	}
	for _, m := range catalog {
		key := strings.ToLower(strings.TrimSpace(m.Name))
		if _, ok := used[key]; ok {
			continue
		}
		out = append(out, m)
		used[key] = struct{}{}
		if len(out) >= limit {
			break
		}
	}
	return out
}

func seoIsChineseLang(langCode string) bool {
	return langCode == "zh" || langCode == "zh-TW"
}

func seoComparePageCopy(page seoComparePage, lang seoLanguage) (string, string) {
	name := page.Competitor.Name
	switch lang.code {
	case "zh":
		return fmt.Sprintf("%s 替代方案（2026）：对比 AI API 价格、模型覆盖与零数据留存", name),
			fmt.Sprintf("对比 OpenMo 与 %s 的实时 API 价格、主流模型（Claude、GPT-6、DeepSeek、GLM、Kimi）、协议兼容性与 3 行代码迁移步骤。", name)
	case "zh-TW":
		return fmt.Sprintf("%s 替代方案（2026）：對比 AI API 價格、模型覆蓋與零資料留存", name),
			fmt.Sprintf("對比 OpenMo 與 %s 的即時 API 價格、主流模型（Claude、GPT-6、DeepSeek、GLM、Kimi）、協議相容性與快速遷移步驟。", name)
	case "ja":
		return fmt.Sprintf("%s 代替比較（2026）：AI API 料金・対応モデル・プライバシーを比較", name),
			fmt.Sprintf("OpenMo と %s の API 料金、Claude / GPT-6 / DeepSeek 対応、ゼロデータ保持と移行手順を最新データで比較します。", name)
	case "ko":
		return fmt.Sprintf("%s 대안 비교 (2026): AI API 가격, 모델 지원 및 개인정보 보호", name),
			fmt.Sprintf("OpenMo와 %s의 실시간 API 가격, Claude·GPT-6·DeepSeek 지원 범위 및 간단한 SDK 마이그레이션 방법을 비교하세요.", name)
	case "es":
		return fmt.Sprintf("Alternativas a %s (2026): Compara precios de API de IA, modelos y privacidad", name),
			fmt.Sprintf("Compara OpenMo frente a %s en precios reales por token, compatibilidad con Claude, GPT-6 y DeepSeek, cero retención y migración en 3 líneas.", name)
	case "fr":
		return fmt.Sprintf("Alternatives à %s (2026) : Comparatif tarifs API IA, modèles et confidentialité", name),
			fmt.Sprintf("Comparez OpenMo et %s sur les tarifs par token, Claude, GPT-6, DeepSeek, zéro rétention de données et migration SDK rapide.", name)
	case "de":
		return fmt.Sprintf("%s Alternativen (2026): KI-API-Preise, Modelle & Datenschutz im Vergleich", name),
			fmt.Sprintf("Vergleichen Sie OpenMo mit %s bei Token-Preisen für Claude, GPT-6 und DeepSeek, Zero Data Retention und schneller SDK-Migration.", name)
	case "pt-BR":
		return fmt.Sprintf("Alternativas ao %s (2026): Compare Preços de API de IA, Modelos e Privacidade", name),
			fmt.Sprintf("Compare OpenMo vs %s em preços por token para Claude, GPT-6 e DeepSeek, zero retenção de dados e migração em 3 linhas.", name)
	default:
		return fmt.Sprintf("%s Alternatives (2026): Compare AI API Pricing, Models & Privacy", name),
			fmt.Sprintf("Compare OpenMo vs %s on live token pricing (up to 80%% off official rates), Claude & GPT-6 coverage, Zero Data Retention, and 3-line SDK migration.", name)
	}
}

func seoGuidePageCopy(page seoToolGuidePage, lang seoLanguage) (string, string) {
	name := page.Guide.Name
	switch lang.code {
	case "zh":
		return fmt.Sprintf("%s 自定义 API 接入指南：低价配置与模型推荐（2026）", name),
			fmt.Sprintf("手把手教你把 %s 接入 OpenMo 自定义 API 端点，附完整配置文件、环境变量、实时折扣模型价格与常见报错排查。", name)
	case "zh-TW":
		return fmt.Sprintf("%s 自訂 API 接入指南：低價設定與模型推薦（2026）", name),
			fmt.Sprintf("完整示範如何將 %s 接入 OpenMo 自訂 API 端點，提供設定檔、環境變數、即時折扣模型價格與常見排查。", name)
	case "ja":
		return fmt.Sprintf("%s カスタム API 設定ガイド：低コスト接続とおすすめモデル（2026）", name),
			fmt.Sprintf("%s に OpenMo のカスタム API エンドポイントを設定する手順、設定ファイル例、割引モデル料金とトラブルシューティングを紹介。", name)
	case "ko":
		return fmt.Sprintf("%s 커스텀 API 연동 가이드: 설정 방법 및 저비용 모델 추천 (2026)", name),
			fmt.Sprintf("%s에서 OpenMo 커스텀 API 엔드포인트를 연결하는 설정 파일, 환경 변수, 할인 모델 요금 및 문제 해결 가이드입니다.", name)
	case "es":
		return fmt.Sprintf("Guía de API personalizada para %s: Configuración y modelos económicos (2026)", name),
			fmt.Sprintf("Configura %s con el endpoint personalizado de OpenMo: archivo de configuración, variables de entorno y precios con descuento.", name)
	case "fr":
		return fmt.Sprintf("Guide API personnalisée %s : Configuration et modèles économiques (2026)", name),
			fmt.Sprintf("Configurez %s avec le point de terminaison API OpenMo : fichier de config, variables d'environnement et tarifs réduits.", name)
	case "de":
		return fmt.Sprintf("%s Custom API Anleitung: Einrichtung & günstige Coding-Modelle (2026)", name),
			fmt.Sprintf("Verbinden Sie %s mit dem OpenMo Custom API Endpoint inklusive Konfigurationsdatei, Umgebungsvariablen und vergünstigten Token-Preisen.", name)
	case "pt-BR":
		return fmt.Sprintf("Guia de API Personalizada no %s: Configuração e Modelos Baratos (2026)", name),
			fmt.Sprintf("Configure o %s com o endpoint personalizado da OpenMo: arquivo de configuração, variáveis de ambiente e preços com desconto.", name)
	default:
		return fmt.Sprintf("%s: Setup Guide, Config & Lower-Cost Models (2026)", page.Guide.PrimaryKeywordEN),
			fmt.Sprintf("Step-by-step %s setup with OpenMo: copy-paste config file, environment variables, live discounted coding model rates, and troubleshooting.", name)
	}
}

func seoClaudeCodePricingPageCopy(hub seoProviderPricingHub, lang seoLanguage) (string, string) {
	savings := hub.MaxSavings
	if savings <= 0 {
		savings = 70
	}
	switch lang.code {
	case "zh":
		return fmt.Sprintf("Claude Code API 定价指南：按量付费 vs 官方订阅，最高省 %d%%", savings),
			fmt.Sprintf("对比 Claude Code 官方 Pro ($20) / Max ($100–$200) 订阅与 OpenMo 按量 API 费率（最高省 %d%%），含实时 Claude 模型报价、成本计算器与环境变量配置。", savings)
	case "zh-TW":
		return fmt.Sprintf("Claude Code API 定價指南：按量付費 vs 官方訂閱，最高省 %d%%", savings),
			fmt.Sprintf("對比 Claude Code 官方 Pro ($20) / Max ($100–$200) 訂閱與 OpenMo 按量 API 費率（最高省 %d%%），含即時 Claude 報價與設定步驟。", savings)
	case "ja":
		return fmt.Sprintf("Claude Code API 料金比較：従量課金 vs Pro/Max サブスク（最大 %d%% オフ）", savings),
			fmt.Sprintf("Claude Code の公式 Pro ($20) / Max ($100–$200) プランと OpenMo 従量課金 API（最大 %d%% 節約）を比較。リアルタイム単価と設定手順付き。", savings)
	case "ko":
		return fmt.Sprintf("Claude Code API 가격 비교: 종량제 vs Pro/Max 구독 (최대 %d%% 절감)", savings),
			fmt.Sprintf("Claude Code 공식 Pro($20)/Max($100–$200) 요금제와 OpenMo 종량제 API(최대 %d%% 절감) 비용을 비교하고 환경 변수 설정 방법을 확인하세요.", savings)
	case "es":
		return fmt.Sprintf("Precios de la API de Claude Code: Pago por uso vs Suscripción (Ahorra %d%%)", savings),
			fmt.Sprintf("Compara Claude Pro ($20) y Max ($100–$200) frente a la API de pago por uso de OpenMo (hasta %d%% menos), con tarifas en vivo y configuración rápida.", savings)
	case "fr":
		return fmt.Sprintf("Tarifs API Claude Code : Paiement à l'usage vs Abonnement (-%d%%)", savings),
			fmt.Sprintf("Comparez Claude Pro (20 $) / Max (100–200 $) avec l'API à l'usage OpenMo (jusqu'à -%d%%), tarifs Claude en direct et configuration rapide.", savings)
	case "de":
		return fmt.Sprintf("Claude Code API Preise: Pay-as-you-go vs. Abo (bis zu %d%% sparen)", savings),
			fmt.Sprintf("Vergleichen Sie Claude Pro ($20) / Max ($100–$200) mit OpenMo Pay-as-you-go API-Preisen (bis zu %d%% günstiger) inkl. Kostenrechner & Setup.", savings)
	case "pt-BR":
		return fmt.Sprintf("Preços da API Claude Code: Pay-As-You-Go vs Assinatura (Economize %d%%)", savings),
			fmt.Sprintf("Compare Claude Pro ($20) / Max ($100–$200) com a API pay-as-you-go da OpenMo (até %d%% de economia), preços em tempo real e guia de configuração.", savings)
	default:
		return fmt.Sprintf("Claude Code API Pricing: Pay-As-You-Go vs Subscriptions (Save %d%%)", savings),
			fmt.Sprintf("Compare Claude Pro ($20/mo) and Max ($100–$200/mo) plans vs pay-as-you-go Claude Code API pricing on OpenMo (save up to %d%%) with live token rates, calculator, and setup commands.", savings)
	}
}

func seoCompareJSONLD(settings PublicSEOSettings, meta PageMetadata, page seoComparePage) []any {
	langSuffix := seoLangSuffixFromCanonical(meta.Canonical)
	faqs := page.Competitor.FAQsEN
	if seoIsChineseLang(seoLangCodeFromSuffix(langSuffix)) && len(page.Competitor.FAQsZH) > 0 {
		faqs = page.Competitor.FAQsZH
	}
	breadcrumbs := map[string]any{
		"@type": "BreadcrumbList",
		"@id":   meta.Canonical + "#breadcrumb",
		"itemListElement": []map[string]any{
			{"@type": "ListItem", "position": 1, "name": settings.SiteName, "item": settings.FrontendURL + seoHomePath + langSuffix},
			{"@type": "ListItem", "position": 2, "name": "Compare", "item": settings.FrontendURL + seoComparePath("openrouter") + langSuffix},
			{"@type": "ListItem", "position": 3, "name": page.Competitor.Name + " Alternatives", "item": meta.Canonical},
		},
	}
	software := map[string]any{
		"@type":               "SoftwareApplication",
		"@id":                 meta.Canonical + "#software",
		"name":                settings.SiteName,
		"applicationCategory": "DeveloperApplication",
		"operatingSystem":     "Web, macOS, Linux, Windows",
		"url":                 settings.FrontendURL + seoHomePath,
		"description":         meta.Description,
		"offers": map[string]any{
			"@type":         "Offer",
			"price":         "1.00",
			"priceCurrency": "USD",
		},
	}
	out := []any{breadcrumbs, software}
	if len(faqs) > 0 {
		entities := make([]map[string]any, 0, len(faqs))
		for _, f := range faqs {
			entities = append(entities, map[string]any{
				"@type":          "Question",
				"name":           f.Question,
				"acceptedAnswer": map[string]any{"@type": "Answer", "text": f.Answer},
			})
		}
		out = append(out, map[string]any{
			"@type":      "FAQPage",
			"@id":        meta.Canonical + "#faq",
			"url":        meta.Canonical,
			"mainEntity": entities,
		})
	}
	return out
}

func seoGuideJSONLD(settings PublicSEOSettings, meta PageMetadata, page seoToolGuidePage) []any {
	langSuffix := seoLangSuffixFromCanonical(meta.Canonical)
	isZH := seoIsChineseLang(seoLangCodeFromSuffix(langSuffix))
	stepsRaw := page.Guide.StepsEN
	faqs := page.Guide.FAQsEN
	if isZH {
		stepsRaw = page.Guide.StepsZH
		faqs = page.Guide.FAQsZH
	}
	steps := make([]map[string]any, 0, len(stepsRaw))
	for i, s := range stepsRaw {
		steps = append(steps, map[string]any{
			"@type":    "HowToStep",
			"position": i + 1,
			"text":     s,
		})
	}
	howTo := map[string]any{
		"@type":       "HowTo",
		"@id":         meta.Canonical + "#howto",
		"name":        meta.Title,
		"description": meta.Description,
		"step":        steps,
	}
	breadcrumbs := map[string]any{
		"@type": "BreadcrumbList",
		"@id":   meta.Canonical + "#breadcrumb",
		"itemListElement": []map[string]any{
			{"@type": "ListItem", "position": 1, "name": settings.SiteName, "item": settings.FrontendURL + seoHomePath + langSuffix},
			{"@type": "ListItem", "position": 2, "name": "Guides", "item": settings.FrontendURL + seoQuickstartPath + langSuffix},
			{"@type": "ListItem", "position": 3, "name": page.Guide.Name, "item": meta.Canonical},
		},
	}
	out := []any{howTo, breadcrumbs}
	if len(faqs) > 0 {
		entities := make([]map[string]any, 0, len(faqs))
		for _, f := range faqs {
			entities = append(entities, map[string]any{
				"@type":          "Question",
				"name":           f.Question,
				"acceptedAnswer": map[string]any{"@type": "Answer", "text": f.Answer},
			})
		}
		out = append(out, map[string]any{
			"@type":      "FAQPage",
			"@id":        meta.Canonical + "#faq",
			"url":        meta.Canonical,
			"mainEntity": entities,
		})
	}
	return out
}

func seoLangCodeFromSuffix(langSuffix string) string {
	return strings.TrimPrefix(langSuffix, "?lang=")
}

func renderSEOCompareBody(ctx seoBodyContext) string {
	page := ctx.comparePage
	if page == nil {
		return ""
	}
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "OpenMo"
	}
	origin := ctx.settings.FrontendURL
	if origin == "" {
		origin = "https://openmo.dev"
	}
	langSuffix := seoLangSuffix(ctx.language.code)
	isZH := seoIsChineseLang(ctx.language.code)
	comp := page.Competitor
	today := time.Now().UTC().Format("2006-01-02")
	labels := seoModelDetailShellCopy(ctx.language.code)
	mc := seoModelLocaleCopy(ctx.language.code)

	summary := comp.SummaryEN
	bestOpenMo := comp.BestForOpenMoEN
	bestOther := comp.BestForOtherEN
	faqs := comp.FAQsEN
	h1 := fmt.Sprintf("OpenMo vs %s — %s Alternatives (%s)", comp.Name, comp.Name, time.Now().UTC().Format("2006"))
	disclosure := fmt.Sprintf("Published by %s · Pricing & feature comparison verified %s.", siteName, today)
	matrixHeading := fmt.Sprintf("Feature & Billing Comparison: %s vs %s", siteName, comp.Name)
	livePricingHeading := "Live Verified Gateway Token Rates vs Official List Pricing"
	migrationHeading := fmt.Sprintf("3-Line Migration from %s to %s", comp.Name, siteName)
	chooseOpenMoHeading := fmt.Sprintf("When to Choose %s", siteName)
	chooseOtherHeading := fmt.Sprintf("When %s May Fit Better", comp.Name)
	faqHeading := "Frequently Asked Questions"
	otherCompareHeading := "More AI API Gateway Comparisons"

	if isZH {
		summary = comp.SummaryZH
		bestOpenMo = comp.BestForOpenMoZH
		bestOther = comp.BestForOtherZH
		faqs = comp.FAQsZH
		h1 = fmt.Sprintf("OpenMo 对比 %s — %s 替代方案（2026）", comp.Name, comp.Name)
		disclosure = fmt.Sprintf("由 %s 团队整理发布 · 价格与能力核验日期：%s。", siteName, today)
		matrixHeading = fmt.Sprintf("核心能力与计费对比：%s vs %s", siteName, comp.Name)
		livePricingHeading = "公开模型实时网关价格 vs 官方原价"
		migrationHeading = fmt.Sprintf("从 %s 3 行代码迁移至 %s", comp.Name, siteName)
		chooseOpenMoHeading = fmt.Sprintf("更适合选择 %s 的场景", siteName)
		chooseOtherHeading = fmt.Sprintf("更适合选择 %s 的场景", comp.Name)
		faqHeading = "常见问题"
		otherCompareHeading = "更多 AI API 网关竞品对比"
	}

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="model-detail" data-ssr-page="compare-hub">`)
	writeSSRSiteHeader(&b, siteName, langSuffix)
	_, _ = b.WriteString(`<div class="ssr-model-shell">`)

	// Breadcrumb
	_, _ = b.WriteString(`<nav class="ssr-model-breadcrumb" aria-label="Breadcrumb"><ol>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoHomePath+langSuffix) + `">` + html.EscapeString(labels.homeLabel) + `</a></li>`)
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoComparePath("openrouter")+langSuffix) + `">Compare</a></li>`)
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li aria-current="page" class="ssr-crumb-current">` + html.EscapeString(comp.Name) + `</li>`)
	_, _ = b.WriteString(`</ol></nav>`)

	// Hero
	_, _ = b.WriteString(`<header class="ssr-model-hero"><div class="ssr-model-hero-top"><div class="ssr-model-hero-copy">`)
	_, _ = b.WriteString(`<div class="ssr-model-badges">`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-provider">` + html.EscapeString(siteName+" vs "+comp.Name) + `</span>`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-billing">` + html.EscapeString("Verified "+today) + `</span>`)
	_, _ = b.WriteString(`</div>`)
	writeTag(&b, "h1", h1)
	_, _ = b.WriteString(`<p class="ssr-model-subtitle">` + html.EscapeString(summary) + `</p>`)
	_, _ = b.WriteString(`<p>` + html.EscapeString(disclosure) + `</p>`)
	_, _ = b.WriteString(`</div></div><div class="ssr-model-ctas">`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-primary" href="/register">` + html.EscapeString(mc.navGetAPIKey) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-secondary" href="` + html.EscapeString(seoMarketPath+langSuffix) + `">` + html.EscapeString(mc.navAllModels) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-outline" href="` + html.EscapeString(seoQuickstartPath+langSuffix) + `">` + html.EscapeString(labels.ctaQuickstart) + `</a>`)
	_, _ = b.WriteString(`</div></header>`)

	// Feature Comparison Table
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", matrixHeading)
	_, _ = b.WriteString(`<div class="ssr-table-scroll"><table><thead><tr>`)
	writeTag(&b, "th", "Dimension")
	writeTag(&b, "th", siteName)
	writeTag(&b, "th", comp.Name)
	_, _ = b.WriteString(`</tr></thead><tbody>`)
	for _, row := range comp.Rows {
		_, _ = b.WriteString(`<tr>`)
		writeTag(&b, "td", row.Feature)
		writeTag(&b, "td", row.OpenMo)
		writeTag(&b, "td", row.Competitor)
		_, _ = b.WriteString(`</tr>`)
	}
	_, _ = b.WriteString(`</tbody></table></div></section>`)

	// Live Model Pricing Sample
	if len(page.Models) > 0 {
		_, _ = b.WriteString(`<section class="ssr-model-card">`)
		writeTag(&b, "h2", livePricingHeading)
		_, _ = b.WriteString(`<div class="ssr-table-scroll"><table><thead><tr>`)
		writeTag(&b, "th", "Model")
		writeTag(&b, "th", "Official (In / Out per 1M)")
		writeTag(&b, "th", siteName+" (In / Out per 1M)")
		writeTag(&b, "th", "Savings")
		_, _ = b.WriteString(`</tr></thead><tbody>`)
		for _, m := range page.Models {
			_, _ = b.WriteString(`<tr><td><a href="` + html.EscapeString(seoModelPath(m.Name)+langSuffix) + `">` + html.EscapeString(m.Name) + `</a></td>`)
			writeTag(&b, "td", formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode))
			writeTag(&b, "td", formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode))
			if pct := seoModelSavingsPercent(m); pct > 0 {
				writeTag(&b, "td", fmt.Sprintf("Save %d%%", pct))
			} else {
				writeTag(&b, "td", "—")
			}
			_, _ = b.WriteString(`</tr>`)
		}
		_, _ = b.WriteString(`</tbody></table></div></section>`)
	}

	// Migration snippet
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", migrationHeading)
	migrationCode := fmt.Sprintf("from openai import OpenAI\n\nclient = OpenAI(\n    base_url=\"%s/v1\",  # Previously: %s\n    api_key=\"sk-your-openmo-api-key\",\n)\n\nresp = client.chat.completions.create(\n    model=\"%s\",\n    messages=[{\"role\": \"user\", \"content\": \"Hello!\"}],\n)", origin, comp.MigrationOldURL, comp.MigrationSampleID)
	_, _ = b.WriteString(`<div class="ssr-code-scroll"><pre><code>` + html.EscapeString(migrationCode) + `</code></pre></div></section>`)

	// Balanced Pros / Fit
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", chooseOpenMoHeading)
	_, _ = b.WriteString(`<ul>`)
	for _, item := range bestOpenMo {
		writeTag(&b, "li", item)
	}
	_, _ = b.WriteString(`</ul>`)
	writeTag(&b, "h2", chooseOtherHeading)
	_, _ = b.WriteString(`<ul>`)
	for _, item := range bestOther {
		writeTag(&b, "li", item)
	}
	_, _ = b.WriteString(`</ul></section>`)

	// FAQ
	if len(faqs) > 0 {
		_, _ = b.WriteString(`<section class="ssr-model-card">`)
		writeTag(&b, "h2", faqHeading)
		for _, f := range faqs {
			writeTag(&b, "h3", f.Question)
			writeTag(&b, "p", f.Answer)
		}
		_, _ = b.WriteString(`</section>`)
	}

	// Sibling & Hub Internal Links
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", otherCompareHeading)
	_, _ = b.WriteString(`<nav class="ssr-shell-nav" aria-label="Related comparisons and hubs"><ul>`)
	for _, sib := range page.Siblings {
		writeNavLink(&b, seoComparePath(sib.Slug)+langSuffix, siteName+" vs "+sib.Name)
	}
	writeNavLink(&b, seoPricingPrefix+"deepseek"+langSuffix, "DeepSeek API Pricing")
	writeNavLink(&b, seoPricingPrefix+seoClaudeCodePricingKey+langSuffix, "Claude Code API Pricing")
	writeNavLink(&b, seoGuidePath("codex")+langSuffix, "Codex Custom API Guide")
	writeNavLink(&b, seoGuidePath("opencode")+langSuffix, "OpenCode API Provider Guide")
	writeNavLink(&b, seoMarketPath+langSuffix, mc.navAllModels)
	_, _ = b.WriteString(`</ul></nav></section></div></main>`)
	return b.String()
}

func renderSEOToolGuideBody(ctx seoBodyContext) string {
	page := ctx.toolGuide
	if page == nil {
		return ""
	}
	siteName := ctx.settings.SiteName
	if siteName == "" {
		siteName = "OpenMo"
	}
	origin := ctx.settings.FrontendURL
	if origin == "" {
		origin = "https://openmo.dev"
	}
	langSuffix := seoLangSuffix(ctx.language.code)
	isZH := seoIsChineseLang(ctx.language.code)
	guide := page.Guide
	today := time.Now().UTC().Format("2006-01-02")
	labels := seoModelDetailShellCopy(ctx.language.code)
	mc := seoModelLocaleCopy(ctx.language.code)

	summary := guide.SummaryEN
	steps := guide.StepsEN
	faqs := guide.FAQsEN
	h1 := fmt.Sprintf("%s: Connect %s to %s", guide.PrimaryKeywordEN, guide.Name, siteName)
	stepsHeading := fmt.Sprintf("How to Configure %s with %s", guide.Name, siteName)
	configHeading := "Verified Configuration (" + guide.ConfigFileLabel + ")"
	modelsHeading := fmt.Sprintf("Recommended Low-Cost Models for %s", guide.Name)
	faqHeading := "Troubleshooting & FAQ"
	moreGuidesHeading := "More Coding Tool API Guides"

	if isZH {
		summary = guide.SummaryZH
		steps = guide.StepsZH
		faqs = guide.FAQsZH
		h1 = fmt.Sprintf("%s 自定义 API 接入指南（%s）", guide.Name, siteName)
		stepsHeading = fmt.Sprintf("%s 接入 %s 步骤", guide.Name, siteName)
		configHeading = "实测可用配置（" + guide.ConfigFileLabel + "）"
		modelsHeading = fmt.Sprintf("%s 推荐低价编程模型实时价格", guide.Name)
		faqHeading = "常见问题与排查"
		moreGuidesHeading = "更多 AI 编程工具接入指南"
	}

	configCode := formatGuideSnippet(guide.ConfigSnippetFmt, origin)
	envCode := formatGuideSnippet(guide.EnvSnippetFmt, origin)

	var b strings.Builder
	_, _ = b.WriteString(`<main data-ssr-seo="true" data-ssr-shell="model-detail" data-ssr-page="tool-guide">`)
	writeSSRSiteHeader(&b, siteName, langSuffix)
	_, _ = b.WriteString(`<div class="ssr-model-shell">`)

	// Breadcrumb
	_, _ = b.WriteString(`<nav class="ssr-model-breadcrumb" aria-label="Breadcrumb"><ol>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoHomePath+langSuffix) + `">` + html.EscapeString(labels.homeLabel) + `</a></li>`)
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li><a href="` + html.EscapeString(seoQuickstartPath+langSuffix) + `">` + html.EscapeString(labels.ctaQuickstart) + `</a></li>`)
	_, _ = b.WriteString(`<li class="ssr-crumb-sep" aria-hidden="true">/</li>`)
	_, _ = b.WriteString(`<li aria-current="page" class="ssr-crumb-current">` + html.EscapeString(guide.Name) + `</li>`)
	_, _ = b.WriteString(`</ol></nav>`)

	// Hero
	_, _ = b.WriteString(`<header class="ssr-model-hero"><div class="ssr-model-hero-top"><div class="ssr-model-hero-copy">`)
	_, _ = b.WriteString(`<div class="ssr-model-badges">`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-provider">` + html.EscapeString(guide.Name) + `</span>`)
	_, _ = b.WriteString(`<span class="ssr-badge ssr-badge-billing">` + html.EscapeString("Verified "+today) + `</span>`)
	_, _ = b.WriteString(`</div>`)
	writeTag(&b, "h1", h1)
	_, _ = b.WriteString(`<p class="ssr-model-subtitle">` + html.EscapeString(summary) + `</p>`)
	_, _ = b.WriteString(`</div></div><div class="ssr-model-ctas">`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-primary" href="/register">` + html.EscapeString(mc.navGetAPIKey) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-secondary" href="` + html.EscapeString(seoMarketPath+langSuffix) + `">` + html.EscapeString(mc.navAllModels) + `</a>`)
	_, _ = b.WriteString(`<a class="ssr-cta ssr-cta-outline" href="` + html.EscapeString(seoPricingPrefix+seoClaudeCodePricingKey+langSuffix) + `">Claude Code Pricing</a>`)
	_, _ = b.WriteString(`</div></header>`)

	// Config block
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", configHeading)
	_, _ = b.WriteString(`<div class="ssr-code-scroll"><pre><code>` + html.EscapeString(configCode) + `</code></pre></div>`)
	if envCode != "" {
		_, _ = b.WriteString(`<div class="ssr-code-scroll"><pre><code>` + html.EscapeString(envCode) + `</code></pre></div>`)
	}
	_, _ = b.WriteString(`</section>`)

	// Steps
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", stepsHeading)
	_, _ = b.WriteString(`<ol>`)
	for _, step := range steps {
		writeTag(&b, "li", step)
	}
	_, _ = b.WriteString(`</ol></section>`)

	// Live Recommended Models
	if len(page.Models) > 0 {
		_, _ = b.WriteString(`<section class="ssr-model-card">`)
		writeTag(&b, "h2", modelsHeading)
		_, _ = b.WriteString(`<div class="ssr-table-scroll"><table><thead><tr>`)
		writeTag(&b, "th", "Model")
		writeTag(&b, "th", "Official (In / Out per 1M)")
		writeTag(&b, "th", siteName+" (In / Out per 1M)")
		writeTag(&b, "th", "Savings")
		_, _ = b.WriteString(`</tr></thead><tbody>`)
		for _, m := range page.Models {
			_, _ = b.WriteString(`<tr><td><a href="` + html.EscapeString(seoModelPath(m.Name)+langSuffix) + `">` + html.EscapeString(m.Name) + `</a></td>`)
			writeTag(&b, "td", formatModelPricePair(m.BaseInputPrice, m.BaseOutputPrice, m.BaseRequestPrice, m.BillingMode))
			writeTag(&b, "td", formatModelPricePair(m.InputPrice, m.OutputPrice, m.PerRequestPrice, m.BillingMode))
			if pct := seoModelSavingsPercent(m); pct > 0 {
				writeTag(&b, "td", fmt.Sprintf("Save %d%%", pct))
			} else {
				writeTag(&b, "td", "—")
			}
			_, _ = b.WriteString(`</tr>`)
		}
		_, _ = b.WriteString(`</tbody></table></div></section>`)
	}

	// FAQs
	if len(faqs) > 0 {
		_, _ = b.WriteString(`<section class="ssr-model-card">`)
		writeTag(&b, "h2", faqHeading)
		for _, f := range faqs {
			writeTag(&b, "h3", f.Question)
			writeTag(&b, "p", f.Answer)
		}
		_, _ = b.WriteString(`</section>`)
	}

	// Cross links
	_, _ = b.WriteString(`<section class="ssr-model-card">`)
	writeTag(&b, "h2", moreGuidesHeading)
	_, _ = b.WriteString(`<nav class="ssr-shell-nav" aria-label="Related tool guides"><ul>`)
	for _, sib := range page.Siblings {
		writeNavLink(&b, seoGuidePath(sib.Slug)+langSuffix, sib.Name+" API Guide")
	}
	writeNavLink(&b, seoComparePath("openrouter")+langSuffix, "OpenRouter Alternatives")
	writeNavLink(&b, seoPricingPrefix+"deepseek"+langSuffix, "DeepSeek API Pricing")
	writeNavLink(&b, seoPricingPrefix+seoClaudeCodePricingKey+langSuffix, "Claude Code API Pricing")
	writeNavLink(&b, seoQuickstartPath+langSuffix, mc.navQuickstart)
	_, _ = b.WriteString(`</ul></nav></section></div></main>`)
	return b.String()
}

func formatGuideSnippet(tmpl, origin string) string {
	count := strings.Count(tmpl, "%s")
	switch count {
	case 0:
		return tmpl
	case 1:
		return fmt.Sprintf(tmpl, origin)
	case 2:
		return fmt.Sprintf(tmpl, origin, origin)
	default:
		args := make([]any, count)
		for i := range args {
			args[i] = origin
		}
		return fmt.Sprintf(tmpl, args...)
	}
}
