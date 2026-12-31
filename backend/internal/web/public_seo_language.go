package web

type seoText struct {
	title       string
	description string
}

type seoFAQItem struct {
	question string
	answer   string
}

type seoMarketShellCopy struct {
	heading  string
	subtitle string
	apiDocs  string
}

type seoSSRCopy struct {
	capabilitiesHeading string
	featuredHeading     string
	faqHeading          string
	publicModelsHeading string
	colModel            string
	colProvider         string
	colOfficialPrice    string
	colDiscountedPrice  string
	colSavings          string
}

type seoLanguage struct {
	code         string
	tag          string
	openGraph    string
	home         seoText
	market       seoText
	plans        seoText
	marketShell  seoMarketShellCopy
	ssr          seoSSRCopy
	docs         seoText
	blog         seoText
	quickstart   seoText
	download     seoText
	status       seoText
	support      seoText
	partners     seoText
	terms        seoText
	privacy      seoText
	refundPolicy seoText
	tokushoho    seoText
	faq          []seoFAQItem
}

// Keep these labels aligned with frontend/src/i18n locale metadata and
// frontend/src/components/public/home/gatewayDetailsCopy.ts.
var seoLanguages = []seoLanguage{
	{
		code: "en", tag: "en", openGraph: "en_US",
		home:         seoText{"Unified AI API Gateway — Claude, GPT-6 & DeepSeek", "Unified AI API for Claude, GPT-6, DeepSeek, GLM, Kimi & MiniMax — save 30%–80% vs official rates with Zero Data Retention (ZDR LLM) and native Claude Code & Codex CLI support."},
		market:       seoText{"Unified AI API Pricing & Cheap LLM Comparison", "Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention."},
		plans:        seoText{"AI API Subscription Plans & Included Models", "Compare monthly AI API subscription plans, included models, rolling burst limits, and discounted deduction rates across DeepSeek, GPT, Claude, GLM, and more."},
		marketShell:  seoMarketShellCopy{"Model Market", "Compare models and pricing across available groups.", "API docs"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "Key Capabilities",
			featuredHeading:     "Featured AI Model API Pricing",
			faqHeading:          "Frequently Asked Questions",
			publicModelsHeading: "Public AI Models & Pricing",
			colModel:            "Model",
			colProvider:         "Provider",
			colOfficialPrice:    "Official Price",
			colDiscountedPrice:  "Discounted Price",
			colSavings:          "Savings",
		},
		docs:         seoText{"API Documentation", "Connect to the unified AI API, configure OpenAI, Anthropic, and Gemini SDKs, integrate coding agents, and manage scoped API keys."},
		blog:         seoText{"Blog", "Product updates, AI engineering notes, benchmarks, and integration guides from our team."},
		quickstart:   seoText{"Quickstart Guide — Claude Code, Cursor & Codex CLI", "Go from API key creation to your first streaming request in minutes. Drop-in setup guides for Claude Code, Cursor, Codex CLI, OpenAI, and Anthropic SDKs."},
		download:     seoText{"Download OpenMo — Desktop & Mobile Apps", "Download OpenMo for macOS, Windows and Linux. Check mobile availability, installation instructions and SHA-256 checksums for official releases."},
		status:       seoText{"Service Status", "Check live API gateway availability, ingress readiness, and latency status across inference endpoints."},
		support:      seoText{"Support & Help Center", "Get technical and billing assistance with Request ID troubleshooting, documentation links, and support channels."},
		partners:     seoText{"Partner & Reseller Program — Unified AI API Gateway", "Become an AI API reseller, channel distributor, or community partner with unified multi-model routing, live channel monitoring, Zero Data Retention, and dedicated onboarding support."},
		terms:        seoText{"Customer Terms & Agreements", "Review customer terms of service, acceptable use policies, and legal agreements governing API gateway usage."},
		privacy:      seoText{"ZDR LLM Privacy Policy — Zero Data Retention AI API", "Zero Data Retention (ZDR) LLM API policy: prompts and completions are never stored or used for model training, with minimal billing metadata and GDPR controls."},
		refundPolicy: seoText{"Refund Policy", "Transparent rules for refunding unused prepaid API credits, self-service refund requests, eligibility criteria, and processing timelines."},
		tokushoho:    seoText{"Specified Commercial Transactions Act Disclosure", "Statutory commercial disclosure (Tokushoho) for customers in Japan covering operator details, pricing, payment methods, delivery, and refunds."},
		faq: []seoFAQItem{
			{"How do I send my first request?", "Sign in and create an API key. Set the gateway as your base URL, then use an available model ID in your request."},
			{"Which models can I use?", "Access depends on your account and assigned model groups. Check the models and prices available to you after signing in."},
			{"How is usage charged?", "Billing rules depend on the model and group and can be based on tokens, requests, images, or videos. Check your usage history for the charge on each call."},
			{"Where can I check channel availability?", "When channel monitoring is enabled, the status page shows recent measurements for the configured channels and models."},
		},
	},
	{
		code: "zh", tag: "zh-Hans", openGraph: "zh_CN",
		home:         seoText{"统一 AI API 网关 — Claude、GPT-6 与 DeepSeek 折扣接口", "一个统一 AI API 接入 Claude、GPT-6、DeepSeek、GLM、Kimi 与 MiniMax，支持 Claude Code、Codex CLI 与 OpenCode，较官方低至 2–4 折且坚持零数据留存（ZDR LLM）。"},
		market:       seoText{"统一 AI API 模型定价与低价大模型价格对比", "实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。"},
		plans:        seoText{"AI API 订阅套餐与包含模型定价", "查看全部可购 AI API 订阅套餐、套餐包含的模型清单、滚动周期额度与各模型折后扣费单价，轻松对比选择最适合的包月方案。"},
		marketShell:  seoMarketShellCopy{"模型市场", "按分组对比模型与计费，找到适合业务的选择。", "API 文档"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "核心能力",
			featuredHeading:     "热门 AI 模型 API 定价",
			faqHeading:          "常见问题",
			publicModelsHeading: "公开 AI 模型与定价",
			colModel:            "模型",
			colProvider:         "厂商",
			colOfficialPrice:    "官方参考价",
			colDiscountedPrice:  "折后价",
			colSavings:          "节省比例",
		},
		docs:         seoText{"API 文档", "了解如何接入统一 AI API、配置 OpenAI/Anthropic/Gemini SDK、连接编程助手并管理 API 密钥。"},
		blog:         seoText{"博客", "查看产品更新、AI 工程实践、性能评测与开发者接入指南。"},
		quickstart:   seoText{"快速开始指南 — Claude Code、Cursor 与 Codex CLI", "几分钟内完成创建 API 密钥到发送首个流式请求，提供 Claude Code、Cursor、Codex CLI 及主流 SDK 接入教程。"},
		download:     seoText{"下载 OpenMo — 桌面端与移动端", "下载适用于 macOS、Windows 和 Linux 的 OpenMo 稳定版，查看移动端发布状态、安装说明及 SHA-256 校验值。"},
		status:       seoText{"服务状态", "实时查看 AI API 网关可用性、入口就绪探针状态及推理端点响应延迟。"},
		support:      seoText{"技术支持与帮助中心", "通过 Request ID 排查、文档指引与工单或社区支持渠道获取技术与账单帮助。"},
		partners:     seoText{"代理商与渠道合作计划 — 统一 AI API 网关", "加入 AI API 代理商与渠道合作计划：一套接口覆盖主流前沿大模型，提供实时渠道状态监控、零数据留存（ZDR）保障与 1 对 1 商务技术对接。"},
		terms:        seoText{"客户条款与协议", "查阅适用于本 AI API 网关的服务条款、合规使用规范及客户法律协议。"},
		privacy:      seoText{"ZDR LLM 零数据留存与隐私政策", "严格的零数据留存（ZDR LLM）API 政策：不保存或用于训练任何提示词与模型输出，仅记录必要计费元数据并支持 GDPR 数据权利。"},
		refundPolicy: seoText{"退款政策", "透明说明未使用预付 API 额度的退款规则、自助退款流程、适用条件与原路退回到账时效。"},
		tokushoho:    seoText{"基于特定商业交易法的公示", "面向日本客户的特定商业交易法法定信息公示，涵盖运营方信息、定价、支付方式、交付时间与退款政策。"},
		faq: []seoFAQItem{
			{"怎样发送第一个请求？", "登录后创建 API 密钥，将网关地址设为 Base URL，再在请求中填写账号可用的模型 ID。"},
			{"我可以使用哪些模型？", "可用模型取决于账号权限和所属分组。登录后可以查看当前可用的模型与分组价格。"},
			{"调用费用如何计算？", "计费取决于模型和分组的规则，可以按 Token、请求、图片或视频计费。每次实际扣费可在使用记录中查看。"},
			{"在哪里查看渠道可用性？", "启用渠道监控时，状态页会显示已配置渠道和模型的近期检测结果。"},
		},
	},
	{
		code: "zh-TW", tag: "zh-Hant", openGraph: "zh_TW",
		home:         seoText{"統一 AI API 閘道 — Claude、GPT、Gemini 介面", "透過統一 OpenAI 與 Anthropic 相容 API 存取 Claude、GPT 與 Gemini 模型，支援 Claude Code、Cursor 與 Codex CLI，提供低於官方的優惠定價與零資料留存。"},
		market:       seoText{"AI 模型定價與 API 價格比較", "對比公開 AI 模型的輸入、輸出與快取 Token 價格。登入後可查看帳戶所屬群組的可用模型與費率。"},
		plans:        seoText{"AI API 訂閱方案與包含模型定價", "比較所有可購 AI API 訂閱方案、各方案包含的模型清單、滾動週期額度與折扣扣費單價，快速選擇最適合的方案。"},
		marketShell:  seoMarketShellCopy{"模型市場", "按群組對比模型與計費，找到適合業務的選擇。", "API 文件"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "核心能力",
			featuredHeading:     "熱門 AI 模型 API 定價",
			faqHeading:          "常見問題",
			publicModelsHeading: "公開 AI 模型與定價",
			colModel:            "模型",
			colProvider:         "供應商",
			colOfficialPrice:    "官方定價",
			colDiscountedPrice:  "折後價",
			colSavings:          "節省比例",
		},
		docs:         seoText{"API 文件", "了解如何串接統一 AI API、設定 OpenAI、Anthropic 與 Gemini SDK、整合開發代理並管理 API 金鑰。"},
		blog:         seoText{"部落格", "瀏覽產品更新、AI 工程實踐、效能評測與開發者串接指南。"},
		quickstart:   seoText{"快速開始指南 — Claude Code、Cursor 與 Codex CLI", "數分鐘內完成建立 API 金鑰到送出首個串流請求，提供 Claude Code、Cursor、Codex CLI 與各語言 SDK 範例。"},
		download:     seoText{"下載 OpenMo — 桌面與行動裝置應用程式", "直接從官方 GitHub Releases 下載最新穩定版 OpenMo 安裝套件，支援 macOS（Apple Silicon 與 Intel）、Windows、Linux 與 Android，提供 SHA-256 校驗。"},
		status:       seoText{"服務狀態", "即時檢查 AI API 閘道可用性、入口就緒狀態與推論端點回應延遲。"},
		support:      seoText{"技術支援與說明中心", "透過 Request ID 排查、文件資源與客服支援管道取得技術與帳務協助。"},
		partners:     seoText{"代理商與通路合作計畫 — 統一 AI API 閘道", "加入 AI API 代理商與通路合作計畫：一套介面涵蓋主流前沿大模型，提供即時渠道狀態監控、零資料留存（ZDR）保障與 1 對 1 商務技術對接。"},
		terms:        seoText{"客戶條款與協議", "檢閱適用於本 AI API 閘道的服務條款、使用規範與法律協議。"},
		privacy:      seoText{"隱私與零資料留存政策", "了解我們如何透過嚴格的零資料留存（Zero Data Retention）保護 API 提示詞與回應隱私，並提供 GDPR 自助資料管理。"},
		refundPolicy: seoText{"退款政策", "透明說明未使用預付 API 額度的退款資格、自助退款步驟與款項處理時程。"},
		tokushoho:    seoText{"特定商業交易法相關標示", "面向日本客戶的特定商業交易法法定揭露，包含營運商資訊、費用、付款方式、交付時程與退款說明。"},
		faq: []seoFAQItem{
			{"如何送出第一個請求？", "登入後建立 API 金鑰，將閘道位址設為 Base URL，再在請求中填寫帳戶可用的模型 ID。"},
			{"我可以使用哪些模型？", "可用模型取決於帳戶權限和所屬群組。登入後可以查看目前可用的模型與群組價格。"},
			{"呼叫費用如何計算？", "計費依模型和群組的規則而定，可按 Token、請求、圖片或影片計費。每次實際扣費可在用量紀錄中查看。"},
			{"在哪裡查看渠道可用性？", "啟用渠道監控時，狀態頁會顯示已設定渠道和模型的近期檢測結果。"},
		},
	},
	{
		code: "ja", tag: "ja", openGraph: "ja_JP",
		home:         seoText{"Claude・GPT・Gemini対応 統合AI APIゲートウェイ", "Claude・GPT・Geminiを1つのOpenAI/Anthropic互換APIで統合利用。Claude Code・Cursor・Codex CLI対応、公式よりお得な料金とゼロデータ保持（ZDR）を実現。"},
		market:       seoText{"AIモデル料金比較・API価格", "公開 AI モデルの入力・出力・キャッシュトークン単価を比較できます。ログインするとアカウントのグループで利用可能なモデルとレートを確認できます。"},
		plans:        seoText{"AI API サブスクリプションプラン・対象モデル一覧", "AI API サブスクリプションプランの料金、利用可能なモデル一覧、ローリング上限、各モデルの割引単価を分かりやすく比較できます。"},
		marketShell:  seoMarketShellCopy{"モデルマーケット", "利用可能なグループのモデルと料金を比較できます。", "APIドキュメント"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "主な機能",
			featuredHeading:     "主要 AI モデル API 料金",
			faqHeading:          "よくある質問",
			publicModelsHeading: "公開 AI モデルと料金",
			colModel:            "モデル",
			colProvider:         "プロバイダー",
			colOfficialPrice:    "公式価格",
			colDiscountedPrice:  "割引価格",
			colSavings:          "割引率",
		},
		docs:         seoText{"APIドキュメント", "統合AI APIの接続手順、OpenAI/Anthropic/Gemini SDK設定、コーディングエージェント連携、APIキー管理方法を解説。"},
		blog:         seoText{"ブログ", "製品アップデート、AIエンジニアリング記事、ベンチマーク、導入ガイドをお届けします。"},
		quickstart:   seoText{"クイックスタート — Claude Code・Cursor・Codex CLI対応", "APIキー発行から最初のストリーミング呼び出しまで数分で完了。Claude Code・Cursor・Codex CLIや主要SDKの設定手順を掲載。"},
		download:     seoText{"OpenMo をダウンロード — デスクトップ＆モバイルアプリ", "公式 GitHub Releases から最新の安定版 OpenMo インストーラー（macOS Apple Silicon・Intel、Windows、Linux、Android）を SHA-256 検証付きでダウンロードできます。"},
		status:       seoText{"サービスステータス", "AI APIゲートウェイのリアルタイム稼働状況、イングレス準備状態、推論エンドポイントの応答レイテンシを確認できます。"},
		support:      seoText{"サポート・ヘルプセンター", "Request IDを使ったトラブルシューティング、ドキュメント案内、技術・請求に関するお問い合わせ窓口をご案内します。"},
		partners:     seoText{"パートナー・代理店プログラム — 統合AI APIゲートウェイ", "統合マルチモデルAPIゲートウェイの代理店・リセラー・コミュニティパートナーを募集。リアルタイム監視、ゼロデータ保持（ZDR）、専任オンボーディング支援を提供します。"},
		terms:        seoText{"利用規約・同意文書", "AI APIゲートウェイのご利用に適用される利用規約、適正利用ポリシー、および法的同意文書をご確認いただけます。"},
		privacy:      seoText{"プライバシーとゼロデータ保持ポリシー", "APIプロンプトや出力を保存・学習利用しない厳格なゼロデータ保持（ZDR）方針、最小限の課金ログ、GDPR対応について説明します。"},
		refundPolicy: seoText{"返金ポリシー", "未使用プリペイドAPIクレジットの返金条件、セルフサービス返金手順、対象外項目、および返金処理期間の明確なルールをご案内します。"},
		tokushoho:    seoText{"特定商取引法に基づく表記", "日本のお客様向けの特定商取引法に基づく法定表記。事業者情報、サービス料金、支払方法、提供時期、返金規定を掲載しています。"},
		faq: []seoFAQItem{
			{"最初のリクエストはどう送信しますか？", "ログインして API キーを作成します。ゲートウェイをベース URL に指定し、利用可能なモデル ID をリクエストに設定します。"},
			{"どのモデルが利用できますか？", "利用できるモデルはアカウントの権限とグループによって異なります。ログインして対象モデルと料金を確認できます。"},
			{"料金はどう計算されますか？", "モデルとグループのルールに応じて、トークン、リクエスト、画像、動画単位で課金されます。各呼び出しの料金は利用履歴で確認できます。"},
			{"チャネルの稼働状況はどこで見られますか？", "チャネル監視が有効な場合、ステータスページで設定されたチャネルとモデルの最近の測定結果を確認できます。"},
		},
	},
	{
		code: "ko", tag: "ko", openGraph: "ko_KR",
		home:         seoText{"Claude·GPT·Gemini 통합 AI API 게이트웨이", "하나의 OpenAI 및 Anthropic 호환 API로 Claude, GPT, Gemini 모델을 이용하세요. Claude Code, Cursor, Codex CLI 지원, 공식 대비 할인 요금과 제로 데이터 보존을 제공합니다."},
		market:       seoText{"AI 모델 요금 비교 및 API 가격", "공개 AI 모델의 입력·출력·캐시 토큰 요금을 비교하세요. 로그인하면 계정에 배정된 그룹의 사용 가능한 모델과 요율을 확인할 수 있습니다."},
		plans:        seoText{"AI API 구독 요금제 및 포함 모델 안내", "구매 가능한 AI API 구독 요금제, 포함된 모델 목록, 롤링 한도 및 모델별 할인 차감 단가를 한눈에 비교해 보세요."},
		marketShell:  seoMarketShellCopy{"모델 마켓", "사용 가능한 그룹의 모델과 요금을 비교하세요.", "API 문서"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "핵심 기능",
			featuredHeading:     "주요 AI 모델 API 요금",
			faqHeading:          "자주 묻는 질문",
			publicModelsHeading: "공개 AI 모델 및 요금",
			colModel:            "모델",
			colProvider:         "제공자",
			colOfficialPrice:    "공식 요금",
			colDiscountedPrice:  "할인 요금",
			colSavings:          "절감률",
		},
		docs:         seoText{"API 문서", "통합 AI API 연동 방법, OpenAI·Anthropic·Gemini SDK 설정, 코딩 에이전트 구성 및 API 키 관리 가이드를 확인하세요."},
		blog:         seoText{"블로그", "제품 업데이트, AI 엔지니어링 노트, 성능 분석 및 실전 연동 가이드를 확인하세요."},
		quickstart:   seoText{"빠른 시작 가이드 — Claude Code·Cursor·Codex CLI", "API 키 생성부터 첫 스트리밍 요청까지 몇 분 만에 시작하세요. Claude Code, Cursor, Codex CLI 및 주요 SDK 설정 예제를 제공합니다."},
		download:     seoText{"OpenMo 다운로드 — 데스크톱 및 모바일 앱", "공식 GitHub Releases에서 macOS(Apple Silicon 및 Intel), Windows, Linux, Android용 최신 안정 OpenMo 설치 파일을 SHA-256 검증과 함께 다운로드하세요."},
		status:       seoText{"서비스 상태", "AI API 게이트웨이의 실시간 가용성, 인그레스 준비 상태 및 추론 엔드포인트 응답 지연을 확인하세요."},
		support:      seoText{"지원 및 도움말 센터", "Request ID 기반 문제 해결, 문서 안내 및 기술·결제 문의 지원 채널을 확인하세요."},
		partners:     seoText{"파트너 및 리셀러 프로그램 — 통합 AI API 게이트웨이", "통합 멀티모델 AI API 게이트웨이 파트너·리셀러·커뮤니티 제휴 프로그램. 실시간 채널 모니터링, 제로 데이터 보존(ZDR), 1:1 온보딩 지원을 제공합니다."},
		terms:        seoText{"고객 이용약관 및 동의서", "AI API 게이트웨이 이용에 적용되는 서비스 약관, 허용 사용 정책 및 법적 동의 문서를 확인하세요."},
		privacy:      seoText{"개인정보 처리방침 및 제로 데이터 보존 정책", "API 프롬프트와 응답을 저장하거나 학습에 사용하지 않는 엄격한 제로 데이터 보존(ZDR) 원칙과 최소 과금 로그, GDPR 권리를 안내합니다."},
		refundPolicy: seoText{"환불 정책", "미사용 선불 API 크레딧 환불 기준, 셀프 서비스 환불 절차 및 결제 수단별 처리 기간을 투명하게 안내합니다."},
		tokushoho:    seoText{"특정상거래법에 따른 표기 (일본)", "일본 고객을 위한 특정상거래법 법정 고지사항으로 사업자 정보, 요금, 결제 수단, 제공 시점 및 환불 정책을 안내합니다."},
		faq: []seoFAQItem{
			{"첫 요청은 어떻게 보내나요?", "로그인하여 API 키를 만든 뒤 게이트웨이를 기본 URL로 설정하고 요청에 사용 가능한 모델 ID를 입력하세요."},
			{"어떤 모델을 사용할 수 있나요?", "모델은 계정 권한과 그룹에 따라 달라집니다. 로그인한 후 사용 가능한 모델과 그룹별 요금을 확인하세요."},
			{"요금은 어떻게 계산되나요?", "모델과 그룹 규칙에 따라 토큰, 요청, 이미지 또는 동영상 단위로 과금됩니다. 호출별 실제 요금은 사용 내역에서 확인할 수 있습니다."},
			{"채널 가용성은 어디에서 확인하나요?", "채널 모니터링이 켜져 있으면 상태 페이지에 설정된 채널과 모델의 최근 측정 결과가 표시됩니다."},
		},
	},
	{
		code: "es", tag: "es", openGraph: "es_ES",
		home:         seoText{"Pasarela API Unificada para Claude, GPT y Gemini", "Accede a Claude, GPT y Gemini mediante una API compatible con OpenAI y Anthropic. Funciona con Claude Code, Cursor y Codex CLI con tarifas con descuento y Cero Retención de Datos."},
		market:       seoText{"Precios de Modelos de IA y Comparativa de API", "Compara los precios de tokens de entrada, salida y caché de los modelos de IA públicos. Inicia sesión para ver los modelos y tarifas disponibles para tu cuenta."},
		plans:        seoText{"Planes de Suscripción de API de IA y Modelos Incluidos", "Compara planes de suscripción de API de IA, modelos incluidos, límites de ventana móvil y tarifas con descuento por modelo."},
		marketShell:  seoMarketShellCopy{"Mercado de modelos", "Compara modelos y precios entre los grupos disponibles.", "Documentación API"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "Capacidades principales",
			featuredHeading:     "Precios destacados de API de modelos de IA",
			faqHeading:          "Preguntas frecuentes",
			publicModelsHeading: "Modelos de IA públicos y precios",
			colModel:            "Modelo",
			colProvider:         "Proveedor",
			colOfficialPrice:    "Precio oficial",
			colDiscountedPrice:  "Precio con descuento",
			colSavings:          "Ahorro",
		},
		docs:         seoText{"Documentación de la API", "Conéctate a la API unificada de IA, configura los SDK de OpenAI, Anthropic y Gemini, integra agentes de código y gestiona claves API."},
		blog:         seoText{"Blog", "Novedades del producto, notas de ingeniería de IA, comparativas y guías prácticas de integración."},
		quickstart:   seoText{"Guía de Inicio Rápido — Claude Code, Cursor y Codex CLI", "Pasa de crear tu clave API a tu primera solicitud en streaming en minutos. Guías directas para Claude Code, Cursor, Codex CLI y SDKs."},
		download:     seoText{"Descargar OpenMo — Apps de Escritorio y Móvil", "Descarga los instaladores estables más recientes de OpenMo para macOS (Apple Silicon e Intel), Windows, Linux y Android desde GitHub Releases con verificación SHA-256."},
		status:       seoText{"Estado del Servicio", "Consulta la disponibilidad en vivo de la pasarela API, el estado de preparación del ingress y la latencia de los endpoints."},
		support:      seoText{"Soporte y Centro de Ayuda", "Obtén asistencia técnica y de facturación con diagnóstico por Request ID, documentación y canales de soporte."},
		partners:     seoText{"Programa de Socios y Distribuidores — Pasarela API de IA Unificada", "Únete como distribuidor de API de IA, operador de canal o socio comunitario con enrutamiento multimodelo, monitoreo en vivo, Cero Retención de Datos y soporte dedicado."},
		terms:        seoText{"Términos y Acuerdos del Cliente", "Consulta los términos de servicio, políticas de uso aceptable y acuerdos legales que rigen el uso de la pasarela API."},
		privacy:      seoText{"Política de Privacidad y Cero Retención de Datos", "Descubre cómo protegemos tu privacidad con Cero Retención de Datos para prompts y respuestas, metadatos mínimos de facturación y controles RGPD."},
		refundPolicy: seoText{"Política de Reembolsos", "Reglas claras para reembolsar créditos prepago no utilizados, solicitudes de autoservicio, requisitos y plazos de procesamiento."},
		tokushoho:    seoText{"Divulgación Legal Comercial de Japón (Tokushoho)", "Divulgación comercial obligatoria conforme a la Ley de Transacciones Comerciales Específicas de Japón: operador, tarifas, pagos, entrega y reembolsos."},
		faq: []seoFAQItem{
			{"¿Cómo envío mi primera solicitud?", "Inicia sesión y crea una clave API. Configura la pasarela como URL base y usa un ID de modelo disponible en tu solicitud."},
			{"¿Qué modelos puedo usar?", "El acceso depende de tu cuenta y de los grupos asignados. Consulta los modelos y tarifas disponibles tras iniciar sesión."},
			{"¿Cómo se factura el uso?", "Las reglas dependen del modelo y del grupo: por tokens, por solicitud, por imagen o por video. Revisa el cargo de cada llamada en el historial de uso."},
			{"¿Dónde puedo consultar la disponibilidad de canales?", "Cuando el monitoreo de canales está habilitado, la página de estado muestra mediciones recientes de los canales y modelos configurados."},
		},
	},
	{
		code: "fr", tag: "fr", openGraph: "fr_FR",
		home:         seoText{"Passerelle API IA Unifiée pour Claude, GPT et Gemini", "Accédez à Claude, GPT et Gemini via une API compatible OpenAI et Anthropic. Compatible Claude Code, Cursor et Codex CLI, tarifs réduits et Zéro Rétention de Données."},
		market:       seoText{"Tarifs des Modèles IA et Comparatif API", "Comparez les tarifs des jetons d’entrée, de sortie et de cache des modèles d’IA publics. Connectez-vous pour voir les modèles et tarifs disponibles pour votre compte."},
		plans:        seoText{"Abonnements API IA et Modèles Inclus", "Comparez nos formules d’abonnement API IA, les modèles inclus, les quotas glissants et les tarifs remisés par modèle."},
		marketShell:  seoMarketShellCopy{"Catalogue des modèles", "Comparez les modèles et les tarifs selon les groupes disponibles.", "Documentation API"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "Fonctionnalités clés",
			featuredHeading:     "Tarifs API des principaux modèles IA",
			faqHeading:          "Questions fréquentes",
			publicModelsHeading: "Modèles d’IA publics et tarifs",
			colModel:            "Modèle",
			colProvider:         "Fournisseur",
			colOfficialPrice:    "Tarif officiel",
			colDiscountedPrice:  "Tarif remisé",
			colSavings:          "Économie",
		},
		docs:         seoText{"Documentation de l’API", "Connectez-vous à l’API IA unifiée, configurez les SDK OpenAI, Anthropic et Gemini, intégrez des agents de code et gérez vos clés API."},
		blog:         seoText{"Blog", "Actualités produit, notes d’ingénierie IA, benchmarks et guides d’intégration de notre équipe."},
		quickstart:   seoText{"Guide de Démarrage Rapide — Claude Code, Cursor & Codex CLI", "Créez votre clé API et envoyez votre première requête en streaming en quelques minutes. Configuration directe pour Claude Code, Cursor, Codex CLI et SDK."},
		download:     seoText{"Télécharger OpenMo — Applications Bureau et Mobile", "Téléchargez les derniers installeurs stables d’OpenMo pour macOS (Apple Silicon et Intel), Windows, Linux et Android depuis GitHub Releases avec vérification SHA-256."},
		status:       seoText{"État du Service", "Vérifiez en direct la disponibilité de la passerelle API, l’état de préparation de l’ingress et la latence des points de terminaison."},
		support:      seoText{"Support et Centre d’Aide", "Obtenez une assistance technique et de facturation grâce au suivi par Request ID, à la documentation et à nos canaux de support."},
		partners:     seoText{"Programme Partenaires & Revendeurs — Passerelle API IA Unifiée", "Devenez revendeur API IA, distributeur ou partenaire communautaire avec routage multi-modèles, supervision en direct, Zéro Rétention de Données et accompagnement dédié."},
		terms:        seoText{"Conditions Générales et Accords Clients", "Consultez les conditions générales d’utilisation, les règles d’usage acceptable et les accords légaux de la passerelle API."},
		privacy:      seoText{"Politique de Confidentialité et Zéro Rétention de Données", "Découvrez notre engagement Zéro Rétention de Données pour vos prompts et complétions API, la journalisation minimale de facturation et vos droits RGPD."},
		refundPolicy: seoText{"Politique de Remboursement", "Règles transparentes de remboursement des crédits prépayés non utilisés, demande en libre-service, conditions d’éligibilité et délais."},
		tokushoho:    seoText{"Mentions Légales Commerciales Japon (Tokushoho)", "Informations légales obligatoires pour les clients au Japon (Tokushoho) : opérateur, tarification, moyens de paiement, livraison et remboursements."},
		faq: []seoFAQItem{
			{"Comment envoyer ma première requête ?", "Connectez-vous et créez une clé API. Définissez la passerelle comme URL de base, puis indiquez un identifiant de modèle disponible."},
			{"Quels modèles puis-je utiliser ?", "L’accès dépend de votre compte et de vos groupes attribués. Consultez les modèles et tarifs disponibles après connexion."},
			{"Comment l’utilisation est-elle facturée ?", "La facturation dépend du modèle et du groupe (par jetons, requêtes, images ou vidéos). Vérifiez le coût réel de chaque appel dans l’historique d’utilisation."},
			{"Où vérifier la disponibilité des canaux ?", "Lorsque la surveillance des canaux est activée, la page d’état affiche les mesures récentes des canaux et modèles configurés."},
		},
	},
	{
		code: "de", tag: "de", openGraph: "de_DE",
		home:         seoText{"Einheitliches KI-API-Gateway für Claude, GPT & Gemini", "Nutzen Sie Claude, GPT und Gemini über eine OpenAI- und Anthropic-kompatible API. Läuft mit Claude Code, Cursor & Codex CLI zu vergünstigten Preisen und Zero Data Retention."},
		market:       seoText{"KI-Modellpreise & API-Preisvergleich", "Vergleichen Sie Eingabe-, Ausgabe- und Cache-Token-Preise öffentlicher KI-Modelle. Melden Sie sich an, um die für Ihr Konto verfügbaren Modelle und Tarife zu sehen."},
		plans:        seoText{"KI-API-Abo-Tarife & Enthaltene Modelle", "Vergleichen Sie KI-API-Abo-Pläne, enthaltene Modelle, rollierende Kontingente und rabattierte Verbrauchsraten je Modell."},
		marketShell:  seoMarketShellCopy{"Modellmarkt", "Vergleichen Sie Modelle und Preise über verfügbare Gruppen hinweg.", "API-Dokumentation"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "Kernfunktionen",
			featuredHeading:     "KI-Modell-API-Preise im Überblick",
			faqHeading:          "Häufige Fragen",
			publicModelsHeading: "Öffentliche KI-Modelle & Preise",
			colModel:            "Modell",
			colProvider:         "Anbieter",
			colOfficialPrice:    "Offizieller Preis",
			colDiscountedPrice:  "Vergünstigter Preis",
			colSavings:          "Ersparnis",
		},
		docs:         seoText{"API-Dokumentation", "Verbinden Sie sich mit dem einheitlichen KI-API-Gateway, konfigurieren Sie OpenAI-, Anthropic- und Gemini-SDKs sowie Coding-Agenten und API-Schlüssel."},
		blog:         seoText{"Blog", "Produkt-Updates, KI-Engineering-Notizen, Benchmarks und Integrationsleitfäden von unserem Team."},
		quickstart:   seoText{"Schnellstart-Anleitung — Claude Code, Cursor & Codex CLI", "Vom API-Schlüssel bis zur ersten Streaming-Anfrage in wenigen Minuten. Direkte Einrichtung für Claude Code, Cursor, Codex CLI und SDKs."},
		download:     seoText{"OpenMo herunterladen — Desktop- & Mobile-Apps", "Laden Sie die neuesten stabilen OpenMo-Installer für macOS (Apple Silicon & Intel), Windows, Linux und Android direkt von GitHub Releases mit SHA-256-Prüfung herunter."},
		status:       seoText{"Dienststatus", "Prüfen Sie die Live-Verfügbarkeit des KI-API-Gateways, den Ingress-Bereitschaftsstatus und die Latenz der Inferenz-Endpunkte."},
		support:      seoText{"Support & Hilfe-Center", "Erhalten Sie technische Hilfe und Abrechnungs-Support mit Request-ID-Diagnose, Dokumentation und direkten Support-Kanälen."},
		partners:     seoText{"Partner- & Reseller-Programm — Einheitliches KI-API-Gateway", "Werden Sie KI-API-Reseller, Kanalpartner oder Community-Partner mit einheitlichem Multi-Modell-Routing, Live-Monitoring, Zero Data Retention und direktem Onboarding."},
		terms:        seoText{"Kundenbedingungen & Vereinbarungen", "Lesen Sie die Nutzungsbedingungen, Richtlinien zur zulässigen Nutzung und rechtlichen Vereinbarungen für das KI-API-Gateway."},
		privacy:      seoText{"Datenschutz- & Zero-Data-Retention-Richtlinie", "Erfahren Sie, wie wir Entwicklerdaten mit strikter Zero Data Retention für API-Prompts und Antworten, minimalen Abrechnungslogs und DSGVO-Kontrollen schützen."},
		refundPolicy: seoText{"Rückerstattungsrichtlinie", "Transparente Regeln für die Rückerstattung ungenutzter Prepaid-API-Guthaben, Self-Service-Anträge, Bedingungen und Bearbeitungszeiten."},
		tokushoho:    seoText{"Angaben nach japanischem Handelsrecht (Tokushoho)", "Gesetzliche Pflichtangaben für Kunden in Japan (Tokushoho) zu Betreiber, Preisen, Zahlungsmethoden, Bereitstellung und Rückerstattungen."},
		faq: []seoFAQItem{
			{"Wie sende ich meine erste Anfrage?", "Melden Sie sich an und erstellen Sie einen API-Schlüssel. Setzen Sie das Gateway als Basis-URL und verwenden Sie eine verfügbare Modell-ID."},
			{"Welche Modelle kann ich nutzen?", "Der Zugriff hängt von Ihrem Konto und Ihren zugewiesenen Gruppen ab. Prüfen Sie verfügbare Modelle und Preise nach der Anmeldung."},
			{"Wie wird die Nutzung abgerechnet?", "Die Abrechnung richtet sich nach Modell und Gruppe (Tokens, Anfragen, Bilder oder Videos). Die tatsächlichen Kosten pro Aufruf sehen Sie im Nutzungsverlauf."},
			{"Wo sehe ich die Kanalverfügbarkeit?", "Bei aktivierter Kanalüberwachung zeigt die Statusseite aktuelle Messungen für die konfigurierten Kanäle und Modelle."},
		},
	},
	{
		code: "pt-BR", tag: "pt-BR", openGraph: "pt_BR",
		home:         seoText{"Gateway de API de IA Unificado para Claude, GPT e Gemini", "Acesse Claude, GPT e Gemini por uma API compatível com OpenAI e Anthropic. Funciona com Claude Code, Cursor e Codex CLI com preços com desconto e Zero Retenção de Dados."},
		market:       seoText{"Preços de Modelos de IA e Comparativo de API", "Compare os preços de tokens de entrada, saída e cache dos modelos de IA públicos. Faça login para ver os modelos e tarifas disponíveis para sua conta."},
		plans:        seoText{"Planos de Assinatura de API de IA e Modelos Incluídos", "Compare planos de assinatura de API de IA, modelos incluídos, limites de janela móvel e tarifas com desconto por modelo."},
		marketShell:  seoMarketShellCopy{"Catálogo de modelos", "Compare modelos e preços entre os grupos disponíveis.", "Documentação API"},
		ssr: seoSSRCopy{
			capabilitiesHeading: "Principais recursos",
			featuredHeading:     "Preços em destaque da API de modelos de IA",
			faqHeading:          "Perguntas frequentes",
			publicModelsHeading: "Modelos de IA públicos e preços",
			colModel:            "Modelo",
			colProvider:         "Provedor",
			colOfficialPrice:    "Preço oficial",
			colDiscountedPrice:  "Preço com desconto",
			colSavings:          "Economia",
		},
		docs:         seoText{"Documentação da API", "Conecte-se à API unificada de IA, configure os SDKs OpenAI, Anthropic e Gemini, integre agentes de código e gerencie chaves de API."},
		blog:         seoText{"Blog", "Novidades do produto, notas de engenharia de IA, comparativos e guias de integração da nossa equipe."},
		quickstart:   seoText{"Guia de Início Rápido — Claude Code, Cursor e Codex CLI", "Vá da criação da chave de API à primeira requisição em streaming em minutos. Guias prontos para Claude Code, Cursor, Codex CLI e SDKs."},
		download:     seoText{"Baixar OpenMo — Apps para Desktop e Celular", "Baixe os instaladores estáveis mais recentes do OpenMo para macOS (Apple Silicon e Intel), Windows, Linux e Android direto do GitHub Releases com verificação SHA-256."},
		status:       seoText{"Status do Serviço", "Acompanhe em tempo real a disponibilidade do gateway de API, a prontidão do ingress e a latência dos endpoints de inferência."},
		support:      seoText{"Suporte e Central de Ajuda", "Obtenha suporte técnico e de cobrança com diagnóstico por Request ID, links de documentação e canais de atendimento."},
		partners:     seoText{"Programa de Parceiros e Revendedores — Gateway de API de IA Unificado", "Torne-se revendedor de API de IA, distribuidor ou parceiro comunitário com roteamento multimodelo, monitoramento ao vivo, Zero Retenção de Dados e onboarding dedicado."},
		terms:        seoText{"Termos e Acordos do Cliente", "Consulte os termos de serviço, políticas de uso aceitável e acordos legais aplicáveis ao uso do gateway de API."},
		privacy:      seoText{"Política de Privacidade e Zero Retenção de Dados", "Saiba como protegemos sua privacidade com Zero Retenção de Dados para prompts e respostas da API, logs mínimos de cobrança e controles de privacidade."},
		refundPolicy: seoText{"Política de Reembolso", "Regras claras para reembolso de créditos pré-pagos não utilizados, solicitação em autoatendimento, elegibilidade e prazos de processamento."},
		tokushoho:    seoText{"Divulgação Comercial do Japão (Tokushoho)", "Divulgação comercial obrigatória para clientes no Japão (Tokushoho), incluindo dados do operador, preços, formas de pagamento, entrega e reembolsos."},
		faq: []seoFAQItem{
			{"Como envio minha primeira requisição?", "Entre na sua conta e crie uma chave de API. Defina o gateway como URL base e use um ID de modelo disponível na requisição."},
			{"Quais modelos posso usar?", "O acesso depende da sua conta e dos grupos atribuídos. Confira os modelos e preços disponíveis após fazer login."},
			{"Como o uso é cobrado?", "As regras dependem do modelo e do grupo, podendo cobrar por tokens, requisições, imagens ou vídeos. Confira o valor de cada chamada no histórico de uso."},
			{"Onde verifico a disponibilidade dos canais?", "Quando o monitoramento de canais está ativado, a página de status mostra medições recentes dos canais e modelos configurados."},
		},
	},
}
