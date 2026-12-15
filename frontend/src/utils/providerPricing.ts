import { DEFAULT_LOCALE, isLocaleCode, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'

const PROVIDER_SLUG_ALIASES: Record<string, string> = {
  claude: 'anthropic',
  'claude-code': 'claude-code',
  claudecode: 'claude-code',
  gpt: 'openai',
  glm: 'zhipu',
  moonshot: 'kimi',
  google: 'gemini',
  xai: 'grok',
  dashscope: 'qwen',
  happywan: 'qwen',
}

const PROVIDER_HUB_LABELS: Record<string, string> = {
  anthropic: 'Anthropic Claude',
  'claude-code': 'Claude Code',
  openai: 'OpenAI',
  deepseek: 'DeepSeek',
  zhipu: 'Zhipu GLM',
  kimi: 'Kimi',
  minimax: 'MiniMax',
  gemini: 'Google Gemini',
  grok: 'xAI Grok',
  qwen: 'Qwen',
}

export function normalizeProviderSlug(raw: string | undefined | null): string {
  const cleaned = (raw ?? '').trim().replace(/^\/+|\/+$/g, '').toLowerCase()
  if (!cleaned) return ''
  return PROVIDER_SLUG_ALIASES[cleaned] ?? cleaned
}

export function providerCatalogPlatform(slug: string | undefined | null): string {
  const normalized = normalizeProviderSlug(slug)
  if (normalized === 'claude-code') return 'anthropic'
  return normalized
}

export function providerPricingPath(platform: string, locale?: string): string {
  const slug = normalizeProviderSlug(platform)
  const base = slug ? `/pricing/${encodeURIComponent(slug)}` : '/model-plaza'
  return locale ? localizedPublicPath(base, locale) : base
}

export function providerHubDisplayName(platform: string, fallback?: string): string {
  const slug = normalizeProviderSlug(platform)
  if (slug && PROVIDER_HUB_LABELS[slug]) return PROVIDER_HUB_LABELS[slug]
  if (fallback) return fallback
  if (!slug) return ''
  return slug.charAt(0).toUpperCase() + slug.slice(1)
}

export interface ProviderPricingCopy {
  titleWithSavings: (provider: string, maxSavings: number) => string
  titlePlain: (provider: string) => string
  descWithSavings: (provider: string, count: number, maxSavings: number, lowestIn: string) => string
  descPlain: (provider: string, count: number) => string
  h1: (provider: string) => string
  modelsBadge: (count: number) => string
  saveUpToBadge: (pct: number) => string
  verifiedBadge: (date: string) => string
  tableHeading: string
  tableHint: (provider: string) => string
  colModel: string
  colOfficial: string
  colGateway: string
  colCacheRead: string
  colSavings: string
  saveCell: (pct: number) => string
  calcHeading: string
  calcSubtitle: string
  calcModelLabel: string
  calcInputLabel: string
  calcOutputLabel: string
  calcCacheLabel: string
  calcOfficialTotal: string
  calcGatewayTotal: string
  calcMonthlySavings: string
  calcPerMonth: string
  setupHeading: string
  setupSubtitle: string
  copySnippet: string
  copied: string
  otherHubsHeading: string
  otherHubsSubtitle: string
  notFoundTitle: string
  notFoundDesc: (provider: string) => string
  allProviderLink: (provider: string) => string
  hubStripLabel: string
  ratesNote: (date: string) => string
}

const COPY: Record<LocaleCode, ProviderPricingCopy> = {
  en: {
    titleWithSavings: (p, s) => `${p} API Pricing — Compare Token Costs & Save up to ${s}%`,
    titlePlain: (p) => `${p} API Pricing — Compare Live Token Costs & Models`,
    descWithSavings: (p, n, s, low) =>
      `Compare live ${p} API pricing across ${n} models — save up to ${s}% vs official rates (input from $${low}/1M tokens). Estimate monthly workload costs and connect via OpenAI & Anthropic compatible API.`,
    descPlain: (p, n) =>
      `Compare live ${p} API input, output, and cache token pricing across ${n} available models with transparent official rate references and quick API setup.`,
    h1: (p) => `${p} API Pricing & Token Cost Comparison`,
    modelsBadge: (n) => `${n} models`,
    saveUpToBadge: (s) => `Save up to ${s}%`,
    verifiedBadge: (d) => `Verified ${d}`,
    tableHeading: 'Available Models & Official vs Gateway Rates',
    tableHint: (p) => `Live USD per 1M tokens for public ${p} models. Click any model for full group offers and latency telemetry.`,
    colModel: 'Model',
    colOfficial: 'Official (In / Out per 1M)',
    colGateway: 'Gateway (In / Out per 1M)',
    colCacheRead: 'Cache Read / 1M',
    colSavings: 'Savings',
    saveCell: (s) => `Save ${s}%`,
    calcHeading: 'Monthly Workload Cost Calculator',
    calcSubtitle: 'Estimate monthly spend comparing official provider rates against live gateway pricing.',
    calcModelLabel: 'Model',
    calcInputLabel: 'Monthly input tokens (M)',
    calcOutputLabel: 'Monthly output tokens (M)',
    calcCacheLabel: 'Cached input share (%)',
    calcOfficialTotal: 'Official Monthly Cost',
    calcGatewayTotal: 'Gateway Monthly Cost',
    calcMonthlySavings: 'Estimated Monthly Savings',
    calcPerMonth: '/ mo',
    setupHeading: 'Quick API Setup',
    setupSubtitle: 'Switch any OpenAI-compatible SDK or coding agent by changing base_url and your API key.',
    copySnippet: 'Copy',
    copied: 'Copied',
    otherHubsHeading: 'Other Provider Pricing Hubs',
    otherHubsSubtitle: 'Compare live token rates across every active model provider.',
    notFoundTitle: 'Provider pricing not found',
    notFoundDesc: (p) => `No public models are currently listed for "${p}". Browse the full model catalog to see active providers.`,
    allProviderLink: (p) => `All ${p} API Pricing`,
    hubStripLabel: 'Provider pricing hubs',
    ratesNote: (d) => `Live public catalog rates verified on ${d}. Savings compare identical model IDs and per-1M-token billing units.`,
  },
  zh: {
    titleWithSavings: (p, s) => `${p} API 价格 — 对比 Token 单价，最高比官方省 ${s}%`,
    titlePlain: (p) => `${p} API 价格 — 实时 Token 单价与可用模型对比`,
    descWithSavings: (p, n, s, low) =>
      `对比 ${p} 全部 ${n} 个公开模型实时 API 定价，最高较官方立省 ${s}%（输入低至 $${low}/百万 Token）。内置月度用量成本计算器与 OpenAI/Anthropic 兼容接入示例。`,
    descPlain: (p, n) =>
      `实时对比 ${p} 全部 ${n} 个可用模型的输入、输出与缓存 Token 价格，附官方原价参考与快速 API 接入步骤。`,
    h1: (p) => `${p} API 定价中心与 Token 成本对比`,
    modelsBadge: (n) => `${n} 个模型`,
    saveUpToBadge: (s) => `最高省 ${s}%`,
    verifiedBadge: (d) => `实时同步 ${d}`,
    tableHeading: '可用模型与官方 / 网关单价对比',
    tableHint: (p) => `${p} 公开模型实时美元/百万 Token 报价。点击任意模型查看全部分组费率与实时延迟。`,
    colModel: '模型',
    colOfficial: '官方原价（输入 / 输出 1M）',
    colGateway: '网关实价（输入 / 输出 1M）',
    colCacheRead: '缓存读取 / 1M',
    colSavings: '节省比例',
    saveCell: (s) => `省 ${s}%`,
    calcHeading: '月度用量成本计算器',
    calcSubtitle: '按你的真实输入、输出与缓存命中比例，实时测算官方原价与网关月度花费差额。',
    calcModelLabel: '选择模型',
    calcInputLabel: '月输入 Token（百万）',
    calcOutputLabel: '月输出 Token（百万）',
    calcCacheLabel: '输入缓存命中比例（%）',
    calcOfficialTotal: '官方预估月费',
    calcGatewayTotal: '网关预估月费',
    calcMonthlySavings: '预计每月节省',
    calcPerMonth: '/ 月',
    setupHeading: '快速 API 接入',
    setupSubtitle: '只需替换 base_url 与 API Key，即可无缝接入 OpenAI SDK、Claude Code、Codex 或 Cursor。',
    copySnippet: '复制',
    copied: '已复制',
    otherHubsHeading: '其他模型厂商定价中心',
    otherHubsSubtitle: '横向对比其他在售大模型厂商的实时费率与折扣。',
    notFoundTitle: '未找到该厂商定价页',
    notFoundDesc: (p) => `公开模型目录中暂无 “${p}” 的在售模型，请前往模型广场查看当前可用厂商。`,
    allProviderLink: (p) => `查看 ${p} 全部模型定价`,
    hubStripLabel: '按厂商查看 API 定价',
    ratesNote: (d) => `费率同步自实时公开目录（核验日期：${d}），节省比例严格基于相同模型与相同百万 Token 计费口径计算。`,
  },
  'zh-TW': {
    titleWithSavings: (p, s) => `${p} API 價格 — 對比 Token 單價，最高較官方省 ${s}%`,
    titlePlain: (p) => `${p} API 價格 — 即時 Token 單價與可用模型對比`,
    descWithSavings: (p, n, s, low) =>
      `對比 ${p} 全部 ${n} 個公開模型即時 API 定價，最高較官方省 ${s}%（輸入低至 $${low}/百萬 Token），附月度成本計算器與統一 API 接入指南。`,
    descPlain: (p, n) =>
      `即時對比 ${p} 全部 ${n} 個可用模型的輸入、輸出與快取 Token 價格，附官方原價參考與快速 API 接入步驟。`,
    h1: (p) => `${p} API 定價中心與 Token 成本對比`,
    modelsBadge: (n) => `${n} 個模型`,
    saveUpToBadge: (s) => `最高省 ${s}%`,
    verifiedBadge: (d) => `即時同步 ${d}`,
    tableHeading: '可用模型與官方 / 閘道單價對比',
    tableHint: (p) => `${p} 公開模型即時美元/百萬 Token 報價。點擊任一模型查看完整分組費率與即時延遲。`,
    colModel: '模型',
    colOfficial: '官方原價（輸入 / 輸出 1M）',
    colGateway: '閘道實價（輸入 / 輸出 1M）',
    colCacheRead: '快取讀取 / 1M',
    colSavings: '節省比例',
    saveCell: (s) => `省 ${s}%`,
    calcHeading: '月度用量成本計算器',
    calcSubtitle: '依實際輸入、輸出與快取命中比例，即時試算官方原價與閘道每月花費差異。',
    calcModelLabel: '選擇模型',
    calcInputLabel: '月輸入 Token（百萬）',
    calcOutputLabel: '月輸出 Token（百萬）',
    calcCacheLabel: '輸入快取命中比例（%）',
    calcOfficialTotal: '官方預估月費',
    calcGatewayTotal: '閘道預估月費',
    calcMonthlySavings: '預計每月節省',
    calcPerMonth: '/ 月',
    setupHeading: '快速 API 接入',
    setupSubtitle: '只需替換 base_url 與 API Key，即可無縫接入 OpenAI SDK、Claude Code、Codex 或 Cursor。',
    copySnippet: '複製',
    copied: '已複製',
    otherHubsHeading: '其他模型廠商定價中心',
    otherHubsSubtitle: '對比其他公開模型廠商的即時費率與折扣。',
    notFoundTitle: '找不到該廠商定價頁',
    notFoundDesc: (p) => `公開模型目錄中暫無「${p}」的在售模型，請前往模型廣場查看目前可用廠商。`,
    allProviderLink: (p) => `查看 ${p} 全部模型定價`,
    hubStripLabel: '依廠商查看 API 定價',
    ratesNote: (d) => `費率同步自即時公開目錄（核驗日期：${d}），節省比例嚴格依相同模型與相同計費口徑計算。`,
  },
  ja: {
    titleWithSavings: (p, s) => `${p} API 料金 — トークン単価比較・公式比最大 ${s}% オフ`,
    titlePlain: (p) => `${p} API 料金 — リアルタイム トークン単価と対応モデル比較`,
    descWithSavings: (p, n, s, low) =>
      `${p} の公開 ${n} モデルの API 料金を公式単価と比較。最大 ${s}% 節約（入力 $${low}/1M トークン〜）。月額コスト試算と OpenAI/Anthropic 互換エンドポイント対応。`,
    descPlain: (p, n) =>
      `${p} の利用可能な ${n} モデルの入力・出力・キャッシュトークン単価をリアルタイム比較。公式料金との比較とクイックセットアップを提供。`,
    h1: (p) => `${p} API 料金・トークン単価比較`,
    modelsBadge: (n) => `${n} モデル`,
    saveUpToBadge: (s) => `最大 ${s}% オフ`,
    verifiedBadge: (d) => `更新日 ${d}`,
    tableHeading: '利用可能モデルと公式 / ゲートウェイ単価比較',
    tableHint: (p) => `公開 ${p} モデルの 1M トークンあたり USD 単価。各モデルから詳細・レイテンシを確認できます。`,
    colModel: 'モデル',
    colOfficial: '公式単価 (入力 / 出力 1M)',
    colGateway: 'ゲートウェイ (入力 / 出力 1M)',
    colCacheRead: 'キャッシュ読取 / 1M',
    colSavings: '割引率',
    saveCell: (s) => `${s}% オフ`,
    calcHeading: '月額コスト試算ツール',
    calcSubtitle: '月間の入力・出力トークン数とキャッシュヒット率から、公式料金とゲートウェイ料金を比較します。',
    calcModelLabel: 'モデル',
    calcInputLabel: '月間入力トークン (M)',
    calcOutputLabel: '月間出力トークン (M)',
    calcCacheLabel: 'キャッシュヒット率 (%)',
    calcOfficialTotal: '公式の月額目安',
    calcGatewayTotal: 'ゲートウェイの月額目安',
    calcMonthlySavings: '月間削減見込み',
    calcPerMonth: '/ 月',
    setupHeading: 'クイック API セットアップ',
    setupSubtitle: 'base_url と API キーを切り替えるだけで OpenAI SDK や Claude Code から利用できます。',
    copySnippet: 'コピー',
    copied: 'コピー済み',
    otherHubsHeading: '他のプロバイダー料金ハブ',
    otherHubsSubtitle: '他の主要プロバイダーのリアルタイム API 料金を比較します。',
    notFoundTitle: 'プロバイダー料金が見つかりません',
    notFoundDesc: (p) => `公開カタログに「${p}」のモデルが見つかりませんでした。全モデル一覧をご確認ください。`,
    allProviderLink: (p) => `${p} API 料金一覧`,
    hubStripLabel: 'プロバイダー別 API 料金',
    ratesNote: (d) => `公開カタログのリアルタイム料金（確認日: ${d}）。割引率は同一モデル・同一単位で算出しています。`,
  },
  ko: {
    titleWithSavings: (p, s) => `${p} API 가격 — 토큰 단가 비교 및 공식 대비 최대 ${s}% 절감`,
    titlePlain: (p) => `${p} API 가격 — 실시간 토큰 단가 및 모델 비교`,
    descWithSavings: (p, n, s, low) =>
      `${p} 공개 모델 ${n}개의 실시간 API 토큰 가격을 공식 요금과 비교하세요. 최대 ${s}% 절감(입력 $${low}/1M 토큰부터), 월간 비용 계산기와 OpenAI/Anthropic 호환 게이트웨이 제공.`,
    descPlain: (p, n) =>
      `${p} 사용 가능한 모델 ${n}개의 입력·출력·캐시 토큰 가격을 실시간으로 비교하고 공식 단가 및 API 연동 방법을 확인하세요.`,
    h1: (p) => `${p} API 가격 및 토큰 비용 비교`,
    modelsBadge: (n) => `모델 ${n}개`,
    saveUpToBadge: (s) => `최대 ${s}% 절감`,
    verifiedBadge: (d) => `기준일 ${d}`,
    tableHeading: '지원 모델 및 공식 vs 게이트웨이 단가',
    tableHint: (p) => `공개 ${p} 모델의 1M 토큰당 USD 실시간 요금입니다. 모델을 클릭해 세부 그룹 요금을 확인하세요.`,
    colModel: '모델',
    colOfficial: '공식 단가 (입력 / 출력 1M)',
    colGateway: '게이트웨이 (입력 / 출력 1M)',
    colCacheRead: '캐시 읽기 / 1M',
    colSavings: '절감률',
    saveCell: (s) => `${s}% 절감`,
    calcHeading: '월간 워크로드 비용 계산기',
    calcSubtitle: '월간 입력·출력 토큰과 캐시 적중률로 공식 요금 대비 절감액을 계산해 보세요.',
    calcModelLabel: '모델 선택',
    calcInputLabel: '월간 입력 토큰 (M)',
    calcOutputLabel: '월간 출력 토큰 (M)',
    calcCacheLabel: '캐시 적중률 (%)',
    calcOfficialTotal: '공식 예상 월 비용',
    calcGatewayTotal: '게이트웨이 예상 월 비용',
    calcMonthlySavings: '월간 예상 절감액',
    calcPerMonth: '/ 월',
    setupHeading: '빠른 API 연동',
    setupSubtitle: 'base_url과 API 키만 변경하면 OpenAI SDK, Claude Code, Cursor에서 바로 사용할 수 있습니다.',
    copySnippet: '복사',
    copied: '복사됨',
    otherHubsHeading: '다른 제공업체 가격 허브',
    otherHubsSubtitle: '다른 AI 제공업체의 실시간 토큰 단가를 비교해 보세요.',
    notFoundTitle: '제공업체 가격 정보를 찾을 수 없습니다',
    notFoundDesc: (p) => `공개 카탈로그에 "${p}" 모델이 없습니다. 전체 모델 디렉토리에서 지원 제공업체를 확인하세요.`,
    allProviderLink: (p) => `${p} 전체 API 가격`,
    hubStripLabel: '제공업체별 API 가격',
    ratesNote: (d) => `실시간 공개 카탈로그 기준(${d} 확인). 절감률은 동일 모델과 1M 토큰 단위로 비교했습니다.`,
  },
  es: {
    titleWithSavings: (p, s) => `Precios de la API de ${p} — Compara costos por token y ahorra hasta ${s}%`,
    titlePlain: (p) => `Precios de la API de ${p} — Compara tarifas por token y modelos`,
    descWithSavings: (p, n, s, low) =>
      `Compara precios en vivo de la API de ${p} en ${n} modelos y ahorra hasta ${s}% frente a tarifas oficiales (entrada desde $${low}/1M tokens). Incluye calculadora de costos mensuales y acceso OpenAI/Anthropic.`,
    descPlain: (p, n) =>
      `Compara precios de entrada, salida y caché de la API de ${p} en ${n} modelos disponibles con referencia oficial y configuración rápida.`,
    h1: (p) => `Precios de la API de ${p} y comparación de costos`,
    modelsBadge: (n) => `${n} modelos`,
    saveUpToBadge: (s) => `Ahorra hasta ${s}%`,
    verifiedBadge: (d) => `Verificado ${d}`,
    tableHeading: 'Modelos disponibles y tarifas oficiales vs gateway',
    tableHint: (p) => `Tarifas en vivo por 1M de tokens en USD para modelos públicos de ${p}. Haz clic en un modelo para ver detalles.`,
    colModel: 'Modelo',
    colOfficial: 'Oficial (Entrada / Salida 1M)',
    colGateway: 'Gateway (Entrada / Salida 1M)',
    colCacheRead: 'Caché / 1M',
    colSavings: 'Ahorro',
    saveCell: (s) => `-${s}%`,
    calcHeading: 'Calculadora de costo mensual',
    calcSubtitle: 'Estima tu gasto mensual comparando tarifas oficiales con el precio del gateway.',
    calcModelLabel: 'Modelo',
    calcInputLabel: 'Tokens de entrada mensuales (M)',
    calcOutputLabel: 'Tokens de salida mensuales (M)',
    calcCacheLabel: 'Porcentaje en caché (%)',
    calcOfficialTotal: 'Costo oficial mensual',
    calcGatewayTotal: 'Costo mensual en gateway',
    calcMonthlySavings: 'Ahorro mensual estimado',
    calcPerMonth: '/ mes',
    setupHeading: 'Configuración rápida de API',
    setupSubtitle: 'Cambia solo base_url y tu API key en cualquier SDK compatible con OpenAI o Anthropic.',
    copySnippet: 'Copiar',
    copied: 'Copiado',
    otherHubsHeading: 'Otros centros de precios',
    otherHubsSubtitle: 'Compara tarifas por token en todos los proveedores activos.',
    notFoundTitle: 'Proveedor no encontrado',
    notFoundDesc: (p) => `No hay modelos públicos disponibles para "${p}". Explora el catálogo completo de modelos.`,
    allProviderLink: (p) => `Todos los precios de ${p}`,
    hubStripLabel: 'Precios por proveedor',
    ratesNote: (d) => `Tarifas del catálogo público verificadas el ${d}. El ahorro compara modelos y unidades idénticas.`,
  },
  fr: {
    titleWithSavings: (p, s) => `Tarifs API ${p} — Comparez les prix par token et économisez jusqu'à ${s}%`,
    titlePlain: (p) => `Tarifs API ${p} — Comparez les prix par token et modèles`,
    descWithSavings: (p, n, s, low) =>
      `Comparez les tarifs en direct de l'API ${p} sur ${n} modèles — économisez jusqu'à ${s}% par rapport aux prix officiels (entrée dès $${low}/1M tokens), avec calculateur mensuel et zéro rétention.`,
    descPlain: (p, n) =>
      `Comparez les tarifs d'entrée, de sortie et de cache de l'API ${p} sur ${n} modèles disponibles avec référence officielle et intégration rapide.`,
    h1: (p) => `Tarifs API ${p} et comparaison des coûts par token`,
    modelsBadge: (n) => `${n} modèles`,
    saveUpToBadge: (s) => `Jusqu'à -${s}%`,
    verifiedBadge: (d) => `Vérifié le ${d}`,
    tableHeading: 'Modèles disponibles : tarifs officiels vs passerelle',
    tableHint: (p) => `Tarifs en direct en USD par million de tokens pour ${p}. Cliquez sur un modèle pour voir ses détails.`,
    colModel: 'Modèle',
    colOfficial: 'Officiel (Entrée / Sortie 1M)',
    colGateway: 'Passerelle (Entrée / Sortie 1M)',
    colCacheRead: 'Lecture cache / 1M',
    colSavings: 'Économie',
    saveCell: (s) => `-${s}%`,
    calcHeading: 'Calculateur de coût mensuel',
    calcSubtitle: 'Estimez votre facture mensuelle entre tarifs officiels et tarifs passerelle.',
    calcModelLabel: 'Modèle',
    calcInputLabel: "Tokens d'entrée mensuels (M)",
    calcOutputLabel: 'Tokens de sortie mensuels (M)',
    calcCacheLabel: 'Part en cache (%)',
    calcOfficialTotal: 'Coût mensuel officiel',
    calcGatewayTotal: 'Coût mensuel passerelle',
    calcMonthlySavings: 'Économie mensuelle estimée',
    calcPerMonth: '/ mois',
    setupHeading: 'Intégration API rapide',
    setupSubtitle: 'Remplacez simplement base_url et votre clé API dans tout SDK compatible OpenAI ou Anthropic.',
    copySnippet: 'Copier',
    copied: 'Copié',
    otherHubsHeading: 'Autres grilles tarifaires',
    otherHubsSubtitle: 'Comparez les tarifs par token de tous les fournisseurs actifs.',
    notFoundTitle: 'Fournisseur introuvable',
    notFoundDesc: (p) => `Aucun modèle public n'est actuellement listé pour « ${p} ». Consultez le catalogue complet.`,
    allProviderLink: (p) => `Tous les tarifs API ${p}`,
    hubStripLabel: 'Tarifs API par fournisseur',
    ratesNote: (d) => `Tarifs publics en direct vérifiés le ${d}. Les économies comparent des modèles et unités identiques.`,
  },
  de: {
    titleWithSavings: (p, s) => `${p} API Preise & Kosten — Token-Tarife vergleichen & bis zu ${s}% sparen`,
    titlePlain: (p) => `${p} API Preise & Kosten — Aktuelle Token-Tarife im Vergleich`,
    descWithSavings: (p, n, s, low) =>
      `Vergleichen Sie aktuelle ${p} API Kosten für ${n} Modelle und sparen Sie bis zu ${s}% gegenüber offiziellen Preisen (Input ab $${low}/1M Token). Inkl. Monatskosten-Rechner & Zero Data Retention.`,
    descPlain: (p, n) =>
      `Vergleichen Sie Input-, Output- und Cache-Token-Preise der ${p} API für ${n} verfügbare Modelle mit offiziellen Referenzpreisen und schneller API-Anbindung.`,
    h1: (p) => `${p} API Preise & Token-Kosten im Vergleich`,
    modelsBadge: (n) => `${n} Modelle`,
    saveUpToBadge: (s) => `Bis zu ${s}% sparen`,
    verifiedBadge: (d) => `Stand ${d}`,
    tableHeading: 'Verfügbare Modelle: Offizielle vs. Gateway-Preise',
    tableHint: (p) => `Aktuelle USD-Preise pro 1M Token für öffentliche ${p}-Modelle. Klicken Sie ein Modell für Details an.`,
    colModel: 'Modell',
    colOfficial: 'Offiziell (Input / Output 1M)',
    colGateway: 'Gateway (Input / Output 1M)',
    colCacheRead: 'Cache Read / 1M',
    colSavings: 'Ersparnis',
    saveCell: (s) => `-${s}%`,
    calcHeading: 'Monatskosten-Rechner',
    calcSubtitle: 'Berechnen Sie Ihre monatlichen API-Kosten im direkten Vergleich zu den offiziellen Preisen.',
    calcModelLabel: 'Modell',
    calcInputLabel: 'Monatliche Input-Token (M)',
    calcOutputLabel: 'Monatliche Output-Token (M)',
    calcCacheLabel: 'Cache-Anteil (%)',
    calcOfficialTotal: 'Offizielle Monatskosten',
    calcGatewayTotal: 'Gateway-Monatskosten',
    calcMonthlySavings: 'Geschätzte Monatsersparnis',
    calcPerMonth: '/ Monat',
    setupHeading: 'Schneller API-Start',
    setupSubtitle: 'Einfach base_url und API-Key in jedem OpenAI- oder Anthropic-kompatiblen SDK austauschen.',
    copySnippet: 'Kopieren',
    copied: 'Kopiert',
    otherHubsHeading: 'Weitere Anbieter-Preisübersichten',
    otherHubsSubtitle: 'Vergleichen Sie Live-Tokenpreise aller verfügbaren KI-Anbieter.',
    notFoundTitle: 'Anbieter nicht gefunden',
    notFoundDesc: (p) => `Für „${p}“ sind derzeit keine öffentlichen Modelle gelistet. Alle aktiven Anbieter finden Sie im Katalog.`,
    allProviderLink: (p) => `Alle ${p} API Preise`,
    hubStripLabel: 'API-Preise nach Anbieter',
    ratesNote: (d) => `Live-Tarife aus dem öffentlichen Katalog (Stand: ${d}). Ersparnisse beziehen sich auf identische Modelle und Einheiten.`,
  },
  'pt-BR': {
    titleWithSavings: (p, s) => `Preços da API ${p} — Compare Custos por Token e Economize até ${s}%`,
    titlePlain: (p) => `Preços da API ${p} — Compare Valor por Token e Modelos Disponíveis`,
    descWithSavings: (p, n, s, low) =>
      `Compare preços e custo real da API ${p} em ${n} modelos — economize até ${s}% sobre o valor oficial (entrada a partir de $${low}/1M tokens). Inclui calculadora mensal e gateway compatível com OpenAI e Anthropic.`,
    descPlain: (p, n) =>
      `Compare preços de entrada, saída e cache da API ${p} em ${n} modelos disponíveis com referência oficial e configuração rápida em minutos.`,
    h1: (p) => `Preços e Custos da API ${p} por Token`,
    modelsBadge: (n) => `${n} modelos`,
    saveUpToBadge: (s) => `Economize até ${s}%`,
    verifiedBadge: (d) => `Atualizado em ${d}`,
    tableHeading: 'Modelos disponíveis: preço oficial vs gateway',
    tableHint: (p) => `Valores em tempo real em USD por 1 milhão de tokens para modelos públicos da ${p}. Clique em qualquer modelo para detalhes.`,
    colModel: 'Modelo',
    colOfficial: 'Oficial (Entrada / Saída 1M)',
    colGateway: 'Gateway (Entrada / Saída 1M)',
    colCacheRead: 'Leitura cache / 1M',
    colSavings: 'Economia',
    saveCell: (s) => `-${s}%`,
    calcHeading: 'Calculadora de Custo Mensal',
    calcSubtitle: 'Simule seu consumo mensal em milhões de tokens e veja o valor oficial comparado ao gateway.',
    calcModelLabel: 'Modelo',
    calcInputLabel: 'Tokens de entrada por mês (M)',
    calcOutputLabel: 'Tokens de saída por mês (M)',
    calcCacheLabel: 'Taxa de cache na entrada (%)',
    calcOfficialTotal: 'Custo mensal oficial',
    calcGatewayTotal: 'Custo mensal no gateway',
    calcMonthlySavings: 'Economia mensal estimada',
    calcPerMonth: '/ mês',
    setupHeading: 'Configuração rápida da API',
    setupSubtitle: 'Troque apenas base_url e sua chave API em qualquer SDK compatível com OpenAI ou Anthropic.',
    copySnippet: 'Copiar',
    copied: 'Copiado',
    otherHubsHeading: 'Outros hubs de preços por provedor',
    otherHubsSubtitle: 'Compare preços por token entre todos os provedores públicos ativos.',
    notFoundTitle: 'Provedor não encontrado',
    notFoundDesc: (p) => `Não há modelos públicos listados para "${p}" no momento. Veja todos os provedores no catálogo.`,
    allProviderLink: (p) => `Todos os preços da API ${p}`,
    hubStripLabel: 'Preços da API por provedor',
    ratesNote: (d) => `Tarifas do catálogo público verificadas em ${d}. Economias calculadas para o mesmo modelo e mesma unidade por 1M tokens.`,
  },
}

export function getProviderPricingCopy(locale: string): ProviderPricingCopy {
  return isLocaleCode(locale) ? COPY[locale] : COPY[DEFAULT_LOCALE]
}

export interface ClaudeCodePricingCopy {
  title: (maxSavings: number) => string
  description: (maxSavings: number, lowestIn: string) => string
  h1: string
  subVsApiHeading: string
  subVsApiSubtitle: string
  colPlan: string
  colMonthly: string
  colLimits: string
  colBestFor: string
  proPlan: string
  proMonthly: string
  proLimits: string
  proBestFor: string
  maxPlan: string
  maxMonthly: string
  maxLimits: string
  maxBestFor: string
  gatewayPlan: string
  gatewayMonthly: (maxSavings: number) => string
  gatewayLimits: string
  gatewayBestFor: string
  verdictUnderPro: (cost: string) => string
  verdictBetweenProAndMax: (cost: string) => string
  verdictAboveMax: (cost: string) => string
  envTabLabel: string
  faqHeading: string
  faqs: { q: string; a: string }[]
}

const CLAUDE_CODE_COPY_EN: ClaudeCodePricingCopy = {
  title: (s) => (s > 0 ? `Claude Code API Pricing — Pay-As-You-Go vs Pro/Max & Save up to ${s}%` : 'Claude Code API Pricing — Pay-As-You-Go vs Subscription'),
  description: (s, low) =>
    s > 0 && low
      ? `Compare Claude Code API pricing vs Claude Pro ($20/mo) and Max ($100–$200/mo). Run Claude Sonnet & Opus via ANTHROPIC_BASE_URL at up to ${s}% off official rates (input from $${low}/1M) with native prompt caching.`
      : 'Compare Claude Code pay-as-you-go API pricing vs Claude Pro and Max subscriptions with native prompt caching and ANTHROPIC_BASE_URL setup.',
  h1: 'Claude Code API Pricing: Pay-As-You-Go vs Pro / Max Subscription',
  subVsApiHeading: 'Subscription Plans vs Pay-As-You-Go API',
  subVsApiSubtitle: 'Choose fixed monthly subscription quotas or pay strictly for tokens used — with zero 5-hour rolling lockouts.',
  colPlan: 'Billing Mode',
  colMonthly: 'Monthly Cost',
  colLimits: 'Usage Caps & Caching',
  colBestFor: 'Best For',
  proPlan: 'Claude Pro (Official)',
  proMonthly: '$20 / mo fixed',
  proLimits: 'Strict 5-hour rolling session cap; no API key portability',
  proBestFor: 'Light personal chat + occasional short terminal tasks',
  maxPlan: 'Claude Max (Official)',
  maxMonthly: '$100 – $200 / mo fixed',
  maxLimits: 'Higher 5x–20x quota windows; still subject to weekly caps',
  maxBestFor: 'Solo developers hitting heavy daily quota every month',
  gatewayPlan: 'OpenMo Pay-As-You-Go API',
  gatewayMonthly: (s) => (s > 0 ? `From $1 top-up (up to ${s}% off API)` : 'From $1 top-up (pay per token)'),
  gatewayLimits: 'No 5-hour cap; native prompt caching; works across teams & CI',
  gatewayBestFor: 'Bursty coding sessions, teams, CI/CD agents & budget control',
  verdictUnderPro: (cost) => `At ~$${cost}/mo, OpenMo Pay-As-You-Go costs less than a $20/mo Claude Pro subscription with zero 5-hour caps.`,
  verdictBetweenProAndMax: (cost) => `At ~$${cost}/mo, OpenMo Pay-As-You-Go stays well below Claude Max ($100–$200/mo) while removing Pro session lockouts.`,
  verdictAboveMax: (cost) => `At ~$${cost}/mo, compare heavy steady usage vs Claude Max — or pair Sonnet/Haiku with DeepSeek V4.1 & GPT-6.3 to cut costs further.`,
  envTabLabel: 'Claude Code Env',
  faqHeading: 'Claude Code API Pricing FAQ',
  faqs: [
    {
      q: 'Does Claude Code support custom API endpoints like OpenMo?',
      a: 'Yes. Set ANTHROPIC_BASE_URL to your gateway root URL (without a trailing /v1) and ANTHROPIC_AUTH_TOKEN to your OpenMo API key before running claude.',
    },
    {
      q: 'Does prompt caching still work with Claude Code on OpenMo?',
      a: 'Yes. Claude Code automatically sends cache_control breakpoints on system prompts and repository context, and OpenMo bills cache-read tokens at the discounted group multiplier (currently 0.3x).',
    },
    {
      q: 'Is pay-as-you-go API cheaper than Claude Pro ($20) or Claude Max ($100–$200)?',
      a: 'For intermittent developers, teams sharing a budget, or engineers using high prompt cache hit rates (60%–85%), discounted pay-as-you-go API frequently beats $100–$200 Max plans while avoiding 5-hour rolling caps.',
    },
  ],
}

const CLAUDE_CODE_COPY_ZH: ClaudeCodePricingCopy = {
  title: (s) => (s > 0 ? `Claude Code API 价格 — 按量付费 vs Pro/Max 订阅，最高省 ${s}%` : 'Claude Code API 价格 — 按量付费 vs 官方订阅对比'),
  description: (s, low) =>
    s > 0 && low
      ? `对比 Claude Code 官方 Pro ($20/月) / Max ($100–$200/月) 订阅与按量 API 成本。通过 ANTHROPIC_BASE_URL 接入 OpenMo，享 Claude 官方最高省 ${s}%（输入低至 $${low}/1M），完整支持提示词缓存。`
      : '对比 Claude Code 按量 API 与官方 Pro/Max 订阅成本，附 macOS/Linux 与 Windows PowerShell 环境变量一键配置。',
  h1: 'Claude Code API 定价：按量付费 vs 官方 Pro / Max 订阅',
  subVsApiHeading: '官方订阅套餐 vs OpenMo 按量付费 API',
  subVsApiSubtitle: '告别 5 小时滚动限额锁死，用多少付多少，余额永不过期并完整保留原生提示词缓存。',
  colPlan: '计费方案',
  colMonthly: '月度花费',
  colLimits: '额度限制与缓存',
  colBestFor: '适用人群',
  proPlan: 'Claude Pro（官方订阅）',
  proMonthly: '固定 $20 / 月',
  proLimits: '严格 5 小时窗口限流，无法共享给团队或 CI',
  proBestFor: '轻度个人聊天与偶尔短时间终端辅助',
  maxPlan: 'Claude Max（官方订阅）',
  maxMonthly: '固定 $100 – $200 / 月',
  maxLimits: '更高 5x–20x 窗口额度，仍有周度限额且闲置月照常扣费',
  maxBestFor: '每天持续高强度写代码的个人重度用户',
  gatewayPlan: 'OpenMo 按量付费 API',
  gatewayMonthly: (s) => (s > 0 ? `$1 起按量直付（较官方 API 最高省 ${s}%）` : '$1 起按量直付（无月费）'),
  gatewayLimits: '无 5 小时限流窗口、原生提示词缓存叠加折扣、支持团队与 CI',
  gatewayBestFor: '按需突发编程、团队共享额度、多工具混用与预算可控场景',
  verdictUnderPro: (cost) => `当前测算约 $${cost}/月，低于 $20/月 Claude Pro 订阅且无 5 小时限流。`,
  verdictBetweenProAndMax: (cost) => `当前测算约 $${cost}/月，远低于 $100–$200/月 Claude Max 订阅，同时免去 Pro 限额中断。`,
  verdictAboveMax: (cost) => `当前测算约 $${cost}/月，重度稳定月耗可对照 Max 方案，或将日常编辑切到 DeepSeek V4.1 / GPT-6.3 进一步降本。`,
  envTabLabel: 'Claude Code 环境变量',
  faqHeading: 'Claude Code API 定价常见问题',
  faqs: [
    {
      q: 'Claude Code 如何配置 OpenMo 自定义 API 端点？',
      a: '设置 ANTHROPIC_BASE_URL 为 OpenMo 根域名（末尾不带 /v1）并将 ANTHROPIC_AUTH_TOKEN 设为你的 OpenMo API Key 后运行 claude 即可。',
    },
    {
      q: '通过 OpenMo 使用 Claude Code 还能触发提示词缓存吗？',
      a: '可以。Claude Code 自动附加的缓存断点会透传到上游，缓存读取 Token 在官方低价基础上再叠 OpenMo 0.3x 分组折扣。',
    },
    {
      q: '官方 Pro ($20) / Max ($100–$200) 和按量 API 哪个更划算？',
      a: '在 70% 左右真实缓存命中率下，很多中重度开发者通过 OpenMo 3 折 API 的月账单远低于 $100 Max 订阅，且余额永不过期、不限 5 小时窗口。',
    },
  ],
}

export function getClaudeCodePricingCopy(locale: string): ClaudeCodePricingCopy {
  if (locale === 'zh' || locale === 'zh-TW') return CLAUDE_CODE_COPY_ZH
  return CLAUDE_CODE_COPY_EN
}
