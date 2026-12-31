// Public-facing Japanese. Untranslated admin screens fall back to English.
import festival from './festival/ja'

export default {
  "publicSite": {
    "nav": {
      "homeLabel": "{siteName} ホーム",
      "mainNavigation": "メインナビゲーション",
      "console": "コンソール",
      "models": "モデル",
      "subscriptions": "サブスク料金",
      "quickStart": "クイックスタート",
      "helpCenter": "ヘルプセンター",
      "apiDocs": "APIドキュメント",
      "enterConsole": "コンソールを開く",
      "login": "ログイン",
      "register": "新規登録",
      "lightMode": "ライトモードに切り替え",
      "darkMode": "ダークモードに切り替え",
      "openNavigation": "ナビゲーションを開く",
      "closeNavigation": "ナビゲーションを閉じる",
      "switchLanguage": "言語を変更：{language}"
    },
    "footer": {
      "subtitle": "統一APIでAIモデルに接続。開発者やチームのためのAPIキー管理と利用状況の確認機能を備えています。",
      "help": "ヘルプ",
      "platform": "プラットフォーム",
      "agreements": "規約とポリシー",
      "contact": "お問い合わせ",
      "usage": "利用状況の確認",
      "copyright": "© {year} {siteName}. All rights reserved.",
      "notice": "AIサービスを責任を持って利用し、お住まいの地域の法律と本サービスの利用規約を遵守してください。"
    },
    "auth": {
      "thirdPartyTitle": "外部アカウントで続行",
      "thirdPartyHint": "認証プロバイダーを通じた安全な認証",
      "welcomeDescription": "1つのアカウントでAIワークスペースを管理。APIキーや利用状況を確認し、さまざまなモデルに接続できます。",
      "recoveryTitle": "アカウントへのアクセスを復旧",
      "recoveryDescription": "登録したメールアドレスで本人確認を行い、新しいパスワードを設定して再度ログインできます。",
      "passwordTab": "パスワード",
      "passkeyTab": "パスキー",
      "loginMethod": "ログイン方法を選択",
      "passkeyDescription": "登録済みのパスキーを使い、指紋、顔認証、または端末の画面ロックでログインできます。",
      "registrationClosed": "新規登録は停止中です",
      "securityHint": "アカウントと認証情報を安全に管理してください",
      "loginEyebrow": "ログイン",
      "registerEyebrow": "新規登録",
      "recoveryEyebrow": "パスワードの再設定",
      "or": "または",
      "hidePassword": "パスワードを非表示",
      "showPassword": "パスワードを表示",
      "loginHeading": "アカウントにログイン",
      "loginSocialSubtitle": "外部アカウント、またはメールアドレスとパスワードでログインしてください。",
      "loginEmailSubtitle": "メールアドレスとパスワードでログインしてください。",
      "loginSubmit": "ログイン",
      "registerHeading": "アカウントを作成",
      "registerSocialSubtitle": "外部アカウント、またはメールアドレスで登録してください。",
      "registerEmailSubtitle": "メールアドレスでアカウントを作成してください。",
      "registerOAuthOnlySubtitle": "有効な外部ログインプロバイダーでアカウントを作成してください。",
      "registerOAuthOnlyNotice": "メールアドレスとパスワードでの直接登録は無効になっています。外部アカウントから新規登録してください。",
      "registerOAuthOnlyNoProviders": "外部アカウント専用登録が有効ですが、利用可能な外部ログインプロバイダーがありません。管理者にお問い合わせください。",
      "registerSubmit": "アカウントを作成",
      "forgotHeading": "パスワードを再設定",
      "forgotSubtitle": "登録したメールアドレスでパスワードを再設定できます。",
      "forgotSubmit": "再設定メールを送信"
    },
    "market": {
      "home": "ホーム",
      "heading": "モデルマーケット",
      "homeTitle": "1つのAPIで、さまざまなAIモデルへ",
      "explore": "モデルを探す",
      "featured": "注目のモデル",
      "featuredDescription": "利用可能なグループのモデルと料金を比較できます。",
      "overview": "プロバイダー別のモデル",
      "overviewDescription": "モデルカタログに掲載されているプロバイダーを確認できます。",
      "availableModels": "利用可能なモデル",
      "providers": "プロバイダー",
      "groups": "利用可能なグループ",
      "search": "モデル、プロバイダー、グループを検索",
      "type": "課金方式",
      "allTypes": "すべての方式",
      "text": "トークン",
      "images": "画像",
      "video": "動画",
      "sort": "並び順",
      "defaultSort": "グループの料金倍率",
      "latest": "新着順",
      "byName": "モデル名",
      "byInputPrice": "入力単価が安い順",
      "byOutputPrice": "出力単価が安い順",
      "bySavings": "割引率が高い順",
      "input": "入力料金",
      "output": "出力料金",
      "cache": "キャッシュ読み取り料金",
      "billing": "課金方式",
      "details": "詳細を見る",
      "priceNote": "カードには掲載グループの基本料金を表示しています。他の対応グループや詳しい課金ルールは詳細画面で確認できます。",
      "offerCount": "{count} 件のグループ料金",
      "comparisonPriceNote": "表には通常時間帯の料金を表示しています。モデルを選択すると、詳しい課金ルールを確認できます。",
      "unitPrice": "単価",
      "originalPrice": "通常価格",
      "discountedPrice": "割引価格",
      "appliedPrice": "適用価格",
      "scrollPrices": "横にスワイプしてすべての料金を表示"
    },
    "modelDetail": {
      "provider": "プロバイダー",
      "availableGroups": "利用可能なグループ",
      "apiDescription": "モデルIDとエンドポイントをコピーして、クライアントに設定してください。",
      "overviewTitle": "モデルの概要",
      "overviewIntro": "グループを選択すると、料金と課金ルールを確認できます。",
      "pricingSummary": "基本料金",
      "pricingSummaryHint": "選択したグループの通常時間帯の基本料金です。詳しい課金ルールは下記をご覧ください。",
      "fullPricing": "課金ルールの詳細",
      "pricingUnavailable": "料金情報がありません",
      "perMillionTokens": "/ 100万トークン",
      "requestUnitPrice": "リクエスト単価",
      "groupInformation": "グループ情報",
      "overview": "概要",
      "performance": "パフォーマンス",
      "api": "API",
      "apiBase": "APIベースURL",
      "modelId": "モデルID",
      "dynamicBilling": "変動料金",
      "copy": "{item}をコピー"
    },
    "modelPage": {
      "breadcrumbLabel": "パンくずリスト",
      "breadcrumbPricing": "AIモデル料金一覧",
      "heading": "{model} API料金・ゲートウェイ",
      "saveVsOfficial": "公式比 {percent}% OFF",
      "seoTitle": "{model} API料金",
      "seoTitleWithSavings": "{model} API料金 — 公式比 {percent}% OFF",
      "seoDescription": "{model}（{provider}）を統合APIゲートウェイ経由で利用。明確なトークン単価、リアルタイムTTFT/TPS計測、即時APIキー発行に対応。",
      "seoDescriptionWithPrice": "{model}（{provider}）を入力 {input}/1M・出力 {output}/1Mトークンから統合APIゲートウェイで利用。リアルタイム遅延計測とゼロデータ保持に対応。",
      "seoDescriptionWithSavings": "{model}（{provider}）を公式比 {percent}% OFFで利用 — 入力 {input}/1M・出力 {output}/1Mトークンから統合APIゲートウェイで即接続。",
      "subtitle": "{model}（{provider}）の公式料金と割引料金、利用可能グループ、リアルタイムレイテンシ、すぐ使えるAPI設定を比較できます。",
      "ctaPlayground": "Playgroundで試す",
      "ctaGetKey": "APIキーを取得",
      "ctaQuickstart": "クイックスタート",
      "pricingSectionTitle": "料金・グループ別プラン",
      "offersTableTitle": "利用可能な全グループ料金",
      "offersTableHint": "{model} を提供するすべてのルーティンググループの実効レートを比較できます。",
      "performanceSectionTitle": "リアルタイム性能・稼働率",
      "apiSectionTitle": "クイックAPI設定",
      "apiSectionSubtitle": "ゲートウェイBase URLとモデルIDをOpenAI SDK・Anthropic SDK・Claude Code・Codex CLI・Cursorにそのまま設定できます。",
      "curlExampleLabel": "cURLサンプル",
      "copyCurl": "cURLをコピー",
      "relatedTitle": "関連AIモデル",
      "relatedSubtitle": "{siteName} で提供中の他モデルの料金とリアルタイム性能を比較。",
      "notFoundTitle": "モデルが見つかりません",
      "notFoundDescription": "公開モデル一覧に「{model}」が見つかりませんでした。名称変更・提供終了、またはログインが必要な場合があります。",
      "backToCatalog": "すべてのAIモデルを見る",
      "backToHome": "ホームへ戻る",
      "loadErrorTitle": "モデル料金を読み込めませんでした",
      "loadErrorDescription": "現在モデルカタログに接続できません。しばらくしてから再試行してください。",
      "pageLink": "料金ページ",
      "openDedicatedPage": "{model} の専用料金ページを開く"
    },
    "performance": {
      "range": "期間",
      "ranges": {
        "24h": "過去24時間",
        "7d": "過去7日間",
        "30d": "過去30日間"
      },
      "autoRefresh": "自動更新",
      "refresh": "今すぐ更新",
      "updatedAt": "{time}に更新",
      "allGroups": "すべてのグループ",
      "group": "グループ",
      "tps": "TPS",
      "tpsHint": "1秒あたりの出力トークン数",
      "averageLatency": "平均応答時間",
      "latencyHint": "リクエスト開始から応答完了まで",
      "successRate": "成功率",
      "successRateHint": "選択した期間とグループの集計",
      "averageTtft": "最初のトークンまでの平均時間",
      "groupTitle": "グループ別のパフォーマンス",
      "groupDescription": "平均応答時間、TTFT、TPS、成功率",
      "latencyTitle": "レイテンシの推移（{range}）",
      "latencyDescription": "最初のトークンまでの平均時間",
      "availabilityTitle": "可用性（{range}）",
      "availabilityDescription": "成功率は監視設定で除外されたエラーを含みません。集計には現在の時間区間も含まれます。",
      "incidents": "異常が発生した時間区間：{count}",
      "failures": "失敗したリクエスト：{count}件",
      "abnormal": "異常が発生した時間区間",
      "noData": "データがありません",
      "loading": "パフォーマンスデータを読み込み中…",
      "loadError": "パフォーマンスデータを読み込めませんでした",
      "retry": "再試行"
    },
    "models": {
      "filter": "絞り込み",
      "searchLabel": "モデルを検索",
      "searchPlaceholder": "モデルを検索…",
      "title": "モデル",
      "subtitle": "AIモデルを探し、比較して、用途に合ったモデルを選べます",
      "priceDescription": "料金について",
      "allProviders": "すべてのプロバイダー",
      "modelCount": "{count}モデル",
      "groupCount": "{count}グループ",
      "exportCsv": "CSVを書き出す",
      "exportCsvLabel": "現在表示中のモデルをCSVで書き出す",
      "rate": "料金倍率",
      "viewMode": "モデルの表示形式",
      "cardView": "カード表示",
      "tableView": "表形式",
      "clearFilters": "絞り込みを解除",
      "copyName": "モデル名をコピー",
      "copyNameLabel": "{model}のモデル名をコピー",
      "priceDetails": "料金の詳細を見る",
      "priceDetailsLabel": "{model}の料金詳細を見る",
      "mediaPriceLabel": "通常時間帯の単価",
      "tokenPriceLabel": "通常時間帯の100万トークンあたりの入力・出力料金",
      "tieredPricing": "コンテキスト長別料金",
      "timePricing": "時間帯別料金",
      "subscription": "サブスクリプション",
      "exclusive": "専用",
      "priceNote": "カードには通常時間帯の基本料金を表示しています。モデルを選択すると、キャッシュ、コンテキスト長別、時間帯別の料金を確認できます。",
      "filterModels": "モデルを絞り込む",
      "closeFilters": "絞り込みを閉じる",
      "provider": "プロバイダー",
      "group": "グループ",
      "allGroups": "すべてのグループ",
      "baseContextPrice": "このグループでは基本コンテキスト料金が適用されます。",
      "allRates": "すべての料金倍率",
      "resetFilters": "絞り込みをリセット",
      "showModels": "{count}件のモデルを表示",
      "modelDetails": "モデルの詳細",
      "closeDetails": "モデルの詳細を閉じる",
      "imageBilling": "画像ごとの課金",
      "videoBilling": "動画課金",
      "requestBilling": "リクエストごとの課金",
      "tokenBilling": "従量課金",
      "inputLabel": "入力",
      "outputLabel": "出力",
      "csv": {
        "provider": "プロバイダー",
        "model": "モデル",
        "group": "グループ",
        "billingMode": "課金方式",
        "effectiveRate": "適用料金倍率",
        "inputPrice": "チャネル入力料金 USD/トークン",
        "outputPrice": "チャネル出力料金 USD/トークン",
        "cacheWritePrice": "チャネルのキャッシュ書き込み料金 USD/トークン",
        "cacheReadPrice": "チャネルのキャッシュ読み取り料金 USD/トークン",
        "requestPrice": "チャネルのリクエスト単価 USD",
        "pricing": "チャネル料金の完全なJSON",
        "longContextBasis": "長文コンテキストの課金基準",
        "timePricing": "時間帯別料金JSON",
        "peakPricing": "ピーク料金JSON",
        "officialPricing": "公式参考料金JSON"
      }
    },
    "subscriptionPlans": {
      "documentTitle": "サブスクリプション料金",
      "eyebrow": "サブスクリプション",
      "heading": "サブスクリプションプランと対象モデル",
      "subtitle": "月額またはローリング枠の AI API プランを選択し、対象モデル一覧と各モデルの割引消化レートを一覧で確認できます。",
      "plansCountBadge": "{count} プラン",
      "modelsCountBadge": "{count} モデル",
      "browsePaygCta": "従量課金モデル一覧",
      "manageSubscriptionsCta": "契約中のプラン",
      "getStartedCta": "無料で始める",
      "loadErrorTitle": "プランを読み込めませんでした",
      "loadErrorDescription": "ネットワーク接続をご確認のうえ、再度お試しください。",
      "retry": "再試行",
      "emptyTitle": "利用可能なサブスクリプションプランはありません",
      "emptyDescription": "プランは現在準備中です。従量課金のモデルマーケットで公開モデルのリアルタイム単価をご確認いただけます。",
      "disabledTitle": "サブスクリプション機能は現在無効です",
      "disabledDescription": "残高チャージによる従量課金 API をすぐにご利用いただけます。",
      "offBadge": "{percent}% OFF",
      "approxCny": "約 ¥{amount}",
      "validityDay": "{count}日",
      "validityDays": "{count}日",
      "validityWeek": "週",
      "validityMonth": "月",
      "validityYear": "年",
      "quotaHeading": "利用枠と倍率",
      "rollingWindowLabel": "ローリング上限",
      "rollingWindowValue": "{limit} / {hours}時間",
      "dailyLimitLabel": "1日上限",
      "weeklyLimitLabel": "週間上限",
      "monthlyLimitLabel": "月間上限",
      "unlimitedQuota": "無制限",
      "deductionRateLabel": "グループ倍率",
      "peakRateBadge": "ピーク ×{rate} ({start}–{end})",
      "extraUsageBadge": "超過時は残高へ自動切替",
      "autoRenewBadge": "自動更新対応",
      "multiModelBadge": "マルチモデル統合",
      "includedModelsHeading": "対象モデル（{count}）",
      "viewModelPricing": "レートを見る",
      "moreModels": "ほか {count} 件",
      "modelsByGroupFallback": "このサブスクリプショングループにルーティングされたすべての有効モデルが含まれます。",
      "subscribeNowCta": "今すぐ購読",
      "signUpToSubscribeCta": "登録して購読",
      "contactToSubscribeCta": "サポートに連絡",
      "matrixHeading": "対象モデルとサブスク消化レート一覧",
      "matrixSubtitle": "各 API 呼び出しは以下の実効単価でプラン利用枠から消化されます。公式参考価格と直接比較できます。",
      "allPlansTab": "すべてのプラン",
      "searchPlaceholder": "モデル、プロバイダー、プランを検索...",
      "searchLabel": "対象モデルを検索",
      "allProviders": "すべてのプロバイダー",
      "clearFilters": "フィルターをリセット",
      "colModel": "モデル",
      "colProvider": "プロバイダー",
      "colPlans": "対象プラン",
      "colSubscriptionRate": "サブスク消化レート",
      "colOfficialPrice": "公式参考価格",
      "colSavings": "公式比割引",
      "inputShort": "入力",
      "outputShort": "出力",
      "cacheShort": "キャッシュ",
      "perMillionUnit": "/ 1M",
      "saveBadge": "-{percent}%",
      "noMatchingModelsTitle": "一致するモデルがありません",
      "noMatchingModelsDesc": "検索キーワードをクリアするか、別のプランやプロバイダーをお選びください。",
      "matrixFootNote": "サブスク利用枠は USD 建てで計算され、各プランのグループ倍率とモデル別単価設定が適用されます。公式参考価格は比較用です。"
    }
  },
  "publicHome": {
    "documentTitle": "ホーム",
    "siteSubtitle": "AI APIゲートウェイ",
    "announcement": {
      "newModel": "新しいモデル",
      "label": "新モデル {model} を見る",
      "unifiedApi": "1つのAPI",
      "simplifyDevelopment": "AIアプリの開発をもっと手軽に"
    },
    "hero": {
      "title": "たった1つのAPIで",
      "subtitle": "世界の主要モデルにつながる",
      "description": "統一APIで主要なAIモデルに接続。連携設定の手間を減らし、アイデアを形にすることに集中できます。"
    },
    "actions": {
      "dashboard": "コンソールを開く",
      "getStarted": "はじめる",
      "documentation": "ドキュメント"
    },
    "getStarted": {
      "title": "{siteName}をはじめる",
      "description": "APIキーを作成して、選択したモデルをアプリケーションから呼び出せます。"
    },
    "services": {
      "eyebrow": "開発者のために",
      "title": "開発に必要な機能を、ひとつに",
      "description": "モデルへの接続から利用状況の管理まで、アイデアを形にするための機能を提供します",
      "unifiedApi": {
        "title": "統一APIで接続",
        "description": "使い慣れたAPI形式で複数のプロバイダーに接続し、連携の手間を減らせます。"
      },
      "modelSelection": {
        "title": "用途に合わせたモデル選択",
        "description": "会話、コーディング、制作など、アカウントで利用可能なモデルから選べます。"
      },
      "usage": {
        "title": "利用状況をひと目で確認",
        "description": "リクエスト数、トークン消費量、料金の内訳をコンソールで確認できます。"
      },
      "costs": {
        "title": "料金を把握し、管理",
        "description": "モデルの料金、実際の利用量、アカウントの上限を確認しながらリクエストを計画できます。"
      },
      "keys": {
        "title": "用途別のAPIキー",
        "description": "権限と利用上限を設定したAPIキーを作成・管理し、アプリからのアクセスを制御できます。"
      },
      "multimodal": {
        "title": "マルチモーダルな体験を",
        "description": "テキスト、画像など、対応モデルの機能をプロダクトに組み込めます。"
      }
    },
    "quickstart": {
      "eyebrow": "クイックスタート",
      "title": "数行のコードで接続",
      "description": "使い慣れたワークフローのまま、3ステップでアプリにAIを追加できます",
      "dashboard": {
        "title": "コンソールを開く",
        "description": "アカウント情報を確認し、AIサービスの管理をはじめましょう。"
      },
      "register": {
        "title": "アカウントを作成",
        "description": "登録すると、コンソールでモデルとリクエストを管理できます。"
      },
      "login": {
        "title": "アカウントにログイン",
        "description": "ログインして、コンソールでモデルとリクエストを管理しましょう。"
      },
      "createKey": {
        "title": "APIキーを作成",
        "description": "専用のキーを作成し、権限と利用上限を設定します。"
      },
      "connectApp": {
        "title": "アプリケーションを接続",
        "description": "エンドポイントとキーを設定し、アカウントで利用可能なモデルを選択します。"
      },
      "apiEndpoint": "APIエンドポイント",
      "copyEndpoint": "APIエンドポイントをコピー"
    },
    "examples": {
      "protocolsLabel": "APIプロトコルのサンプル",
      "protocols": {
        "chat": "Chat",
        "responses": "Responses",
        "claude": "Claude",
        "gemini": "Gemini"
      },
      "request": "リクエスト",
      "response": "レスポンス",
      "copy": "コピー",
      "copied": "コピーしました",
      "copyRequest": "リクエスト例をコピー",
      "requestCopied": "リクエスト例をコピーしました",
      "requestLabel": "リクエスト形式の例",
      "responseLabel": "レスポンス形式の例",
      "example": "サンプル",
      "note": "形式を示すサンプルです。キーとモデルIDはご自身のものに置き換えてください。",
      "prompt": "こんにちは！",
      "reply": "こんにちは！何かお手伝いできることはありますか？"
    },
    "applications": {
      "eyebrow": "アイデアを形に",
      "title": "ひとつのプラットフォーム、多彩な使い方",
      "description": "毎日の作業から新しいプロダクトまで、さまざまな用途に活用できます",
      "chat": {
        "title": "AIとの会話",
        "description": "自然な対話を実現するアシスタント、カスタマーサポート、ナレッジツールを構築できます。"
      },
      "coding": {
        "title": "ソフトウェア開発",
        "description": "コードの生成、理解、デバッグを支援し、開発を効率化できます。"
      },
      "writing": {
        "title": "コンテンツ制作",
        "description": "執筆、翻訳、情報の整理を支援し、アイデアを原稿に仕上げられます。"
      },
      "images": {
        "title": "画像制作",
        "description": "利用可能な画像モデルを使って、アイデアをビジュアルにできます。"
      },
      "analysis": {
        "title": "データ分析",
        "description": "複雑な情報の要約、詳細の抽出、データの解釈に活用できます。"
      }
    },
    "capabilities": {
      "label": "プラットフォームの機能",
      "unifiedApi": {
        "title": "一度の接続",
        "description": "主要なAPIプロトコルに対応"
      },
      "models": {
        "title": "モデルを選択",
        "description": "用途に合う利用可能なモデルを選択"
      },
      "usage": {
        "title": "利用状況を把握",
        "description": "リクエストと料金を確認"
      },
      "control": {
        "title": "管理を集約",
        "description": "キーと利用上限を一元管理"
      }
    }
  },
  "modelPlaza": {
    "title": "モデル広場",
    "description": "グループ別に利用可能なモデルと料金を確認できます",
    "loading": "読み込み中…",
    "empty": "表示できるグループがありません",
    "loadFailed": "モデル広場を読み込めませんでした",
    "noSearchResult": "一致するモデルがありません",
    "anonymousHint": "公開中のモデルのみ表示しています。ログインすると追加のフラッグシップモデル・専用グループ・個別料金が利用可能になる場合があります。",
    "filters": {
      "platformLabel": "プラットフォーム",
      "groupLabel": "グループ",
      "allGroups": "すべてのグループ",
      "rateLabel": "料金倍率",
      "allRates": "すべての倍率",
      "modelLabel": "モデル",
      "searchPlaceholder": "モデルを検索",
      "all": "すべて",
      "resetFilters": "フィルターをリセット",
      "clearFilters": "フィルターをクリア",
      "autoRelaxedHint": "競合するフィルターを自動的に「すべて」に戻しました"
    },
    "badges": {
      "exclusive": "専用",
      "subscription": "サブスクリプション"
    },
    "detail": {
      "noModels": "このグループにはモデルが設定されていません",
      "noPricing": "料金が設定されていません",
      "peakNote": "ピーク時間帯 {window}：料金倍率 ×{multiplier}",
      "independentRateItemImage": "画像 ×{multiplier}",
      "independentRateItemVideo": "動画 ×{multiplier}",
      "independentRateItemTool": "ツール ×{multiplier}",
      "independentRateNote": "独立課金倍率：{items}（固定倍率のためグループまたは個別倍率を継承しません）",
      "longContextDisabledNote": "このグループでは長文コンテキストの段階別料金が無効です。しきい値を超えるリクエストも基本段階で課金されます。公式の段階別料金は参考情報です"
    },
    "table": {
      "model": "モデル",
      "input": "入力",
      "output": "出力",
      "cache": "キャッシュ",
      "cacheWrite": "書き込み",
      "cacheRead": "読み取り",
      "cacheWriteShort": "書",
      "cacheReadShort": "読",
      "tierHint": "コンテキスト合計（入力＋キャッシュ書き込み＋キャッシュ読み取り）に該当する段階の単価でリクエスト全体が課金されます",
      "tierHintMarginal": "しきい値を超えた部分だけにこの段階の単価が適用されます。出力料金は変わりません",
      "reasoningMultiplierBadge": "{effort} ×{multiplier}",
      "reasoningMultiplierHint": "転送時の推論強度が {effort} の場合、リクエストの料金と利用枠の消費量に {multiplier} 倍が適用されます。未設定の強度は1倍です",
      "marginalBadge": "超過分のみ段階料金",
      "timePricingHint": "この時間帯（{timezone}）のリクエストは {rate}x で課金されます（基本倍率 {base} × 時間帯倍率 {multiplier}）",
      "timePricingHintWeekdays": "平日（月～金）のこの時間帯（{timezone}）に限り {rate}x で課金されます（基本倍率 {base} × 時間帯倍率 {multiplier}）。週末は通常料金です",
      "timePricingHintPeak": "。この倍率にはピーク倍率を含みません。ピーク時間帯 {window} と重なる時間にはさらに ×{multiplier} が適用されます",
      "timePricingRowHint": "この時間帯（{timezone}）のリクエストには、この行の料金が適用されます",
      "timePricingRowHintWeekdays": "平日（月～金）のこの時間帯（{timezone}）のリクエストに限り、この行の料金が適用されます。週末は通常料金です",
      "timePricingRowHintPeak": "。この行の料金にはピーク倍率を含みません。ピーク時間帯 {window} と重なる時間には、さらに ×{multiplier} が適用されます",
      "timePricingPeak": "ピーク",
      "timePricingWeekdays": "平日",
      "timePricingRateHint": "適用料金倍率 {rate} × 時間帯倍率 {multiplier}",
      "paidPrice": "適用料金（割引後）",
      "officialPrice": "公式料金",
      "rate": "料金倍率",
      "unitPerMillion": "$ / 100万トークン",
      "unitPerMillionCny": "¥ / 100万トークン",
      "unitPerMillionNeutral": "/ 100万トークン",
      "perUnitRequest": "/ リクエスト",
      "perUnitImage": "/ 枚",
      "perUnitVideo": "/ 秒",
      "perUnitPage": "/ ページ",
      "perUnitMillionChars": "/ 100万文字",
      "perUnitHour": "/ 時間",
      "perRequest": "リクエストごと",
      "perImage": "画像ごと",
      "perVideo": "秒単位課金",
      "perTool": "ツール課金",
      "billingLabel": "課金 ID",
      "toolSearch": "Web・画像検索",
      "toolFetch": "Web ページ取得",
      "toolOcr": "ドキュメント OCR",
      "toolTts": "音声合成 TTS",
      "toolAsr": "音声認識 ASR",
      "customReference": "カスタム価格",
      "customReferenceHint": "このグループにはカスタム価格が設定されています。参考列にはカスタム基準価格を表示し、長文コンテキスト段階は公式設定を引き継ぎます。",
      "copyModelId": "モデルID {model} をコピー"
    },
    "nav": {
      "login": "ログイン",
      "backToDashboard": "コンソールに戻る"
    }
  },
  "pagination": { "previous": "前のページ", "next": "次のページ" },
  "common": {
    "loading": "読み込み中…",
    "submitting": "送信中…",
    "justNow": "たった今",
    "peakRateTooltip": "ピーク時間帯：{window}",
    "peakRateImageNote": "。トークン課金の画像トークンにも適用されます。画像単位の課金には適用されません",
    "save": "保存",
    "saved": "保存しました",
    "deleted": "削除しました",
    "cancel": "キャンセル",
    "delete": "削除",
    "edit": "編集",
    "create": "作成",
    "apply": "適用",
    "clear": "クリア",
    "creating": "作成中…",
    "required": "必須",
    "sending": "送信中…",
    "tryAgain": "もう一度お試しください",
    "update": "更新",
    "confirm": "確認",
    "reset": "リセット",
    "search": "検索",
    "filter": "絞り込み",
    "export": "エクスポート",
    "import": "インポート",
    "actions": "操作",
    "status": "状態",
    "name": "名前",
    "email": "メールアドレス",
    "password": "パスワード",
    "submit": "送信",
    "back": "戻る",
    "next": "次へ",
    "yes": "はい",
    "no": "いいえ",
    "all": "すべて",
    "none": "なし",
    "selectAll": "すべて選択",
    "noData": "データがありません",
    "expand": "展開",
    "collapse": "折りたたむ",
    "success": "成功",
    "error": "エラー",
    "critical": "重大",
    "warning": "警告",
    "info": "情報",
    "active": "有効",
    "inactive": "無効",
    "more": "もっと見る",
    "close": "閉じる",
    "toggleMenu": "メニューを切り替え",
    "userMenu": "ユーザーメニュー",
    "pageNotFound": "ページが見つかりません",
    "enabled": "有効",
    "disabled": "無効",
    "total": "合計",
    "balance": "残高",
    "availableBalance": "利用可能残高",
    "frozenBalance": "凍結残高",
    "totalBalance": "総残高",
    "available": "利用可能",
    "copiedToClipboard": "クリップボードにコピーしました",
    "copied": "コピーしました",
    "copyFailed": "コピーできませんでした",
    "verifying": "確認中…",
    "processing": "処理中…",
    "contactSupport": "サポートに問い合わせ",
    "add": "追加",
    "invalidEmail": "有効なメールアドレスを入力してください",
    "optional": "任意",
    "selectOption": "選択してください",
    "selectKeyboardHint": "↑↓ 選択 · Enter 決定 · Esc 閉じる",
    "sortAscending": "昇順",
    "sortDescending": "降順",
    "todayUsed": "本日の利用額",
    "quickRecharge": {
      "heading": "クイック操作",
      "online": "チャージ",
      "redeemCode": "コード引き換え",
      "billing": "注文履歴",
    },
    "searchPlaceholder": "検索…",
    "noOptionsFound": "該当する選択肢がありません",
    "noGroupsAvailable": "利用可能なグループがありません",
    "unknownError": "不明なエラーが発生しました",
    "saving": "保存中…",
    "selectedCount": "（{count}件選択中）",
    "refresh": "更新",
    "autoRefresh": {
      "title": "自動更新",
      "enable": "自動更新を有効にする",
      "countdown": "自動更新まで {seconds}秒",
      "seconds": "{n}秒"
    },
    "view": "表示",
    "settings": "設定",
    "chooseFile": "ファイルを選択",
    "upload": "アップロード",
    "remove": "削除",
    "noFileSelected": "ファイルが選択されていません",
    "selectedFile": "選択済み：{name}",
    "fileReadFailed": "ファイルを読み込めませんでした",
    "selectImageFile": "画像ファイルを選択してください",
    "fileTooLargeKb": "ファイルが大きすぎます（{size} KB）。上限は {max} KBです",
    "copy": "コピー",
    "notAvailable": "該当なし",
    "now": "現在",
    "today": "今日",
    "tomorrow": "明日",
    "unknown": "不明",
    "minutes": "分",
    "time": {
      "never": "なし",
      "justNow": "たった今",
      "minutesAgo": "{n}分前",
      "hoursAgo": "{n}時間前",
      "daysAgo": "{n}日前",
      "countdown": {
        "daysHours": "{d}日 {h}時間",
        "hoursMinutes": "{h}時間 {m}分",
        "minutes": "{m}分",
        "withSuffix": "解除まで {time}"
      }
    }
  },
  "docs": {
    "title": "ドキュメント",
    "adminTitle": "ドキュメント管理",
    "console": "コンソール",
    "categories": "カテゴリー",
    "onThisPage": "このページの内容",
    "search": "ドキュメントを検索",
    "searchPlaceholder": "ドキュメント全体を検索",
    "searchHint": "タイトル、本文、コード例を検索できます。",
    "noResults": "一致するドキュメントがありません",
    "notFound": "このドキュメントは利用できません",
    "empty": "公開されているドキュメントはまだありません",
    "unavailable": "現在のサイトモードではドキュメントへのアクセスが制限されています",
    "loadFailed": "ドキュメントを読み込めませんでした",
    "retry": "再試行",
    "back": "ドキュメントに戻る",
    "public": "公開",
    "authenticated": "ログインユーザー限定",
    "previous": "前へ",
    "next": "次へ",
    "more": "続きを読む",
    "copy": "コピー",
    "copied": "コピーしました",
    "copyFailed": "コピーできませんでした",
    "note": "注記",
    "tip": "ヒント",
    "important": "重要",
    "warning": "警告",
    "caution": "注意",
    "articles": "記事",
    "categoryTranslateAll": "全カテゴリーを自動翻訳",
    "categoryI18nTitle": "カテゴリーの多言語名",
    "categoryI18nHint": "空欄の場合はデフォルトのカテゴリー名が表示されます。",
    "categoryAutoTranslate": "自動翻訳",
    "categoryTranslating": "翻訳中...",
    "categoryTranslateProgress": "カテゴリーを翻訳中 ({current}/{total})...",
    "categoryTranslateSuccess": "カテゴリーの翻訳を入力しました。保存して適用してください。",
    "categoryTranslateFailed": "カテゴリーの翻訳に失敗しました。翻訳設定を確認して再試行してください。",
    "categoryTranslateAllSuccess": "カテゴリーの翻訳が完了しました：{translated} 件更新、{skipped} 件スキップ。",
    "categoryTranslateAllWithErrors": "カテゴリーの翻訳が完了しました（エラーあり）：{translated} 件更新、{skipped} 件スキップ、{failed} 件失敗。",
    "translation": {
      "title": "記事の多言語翻訳",
      "hint": "設定済みの翻訳プロバイダー（Bilibili または OpenAI 互換 API）を使用して、タイトル・概要・SEO 項目・Markdown 本文をバックグラウンドで翻訳します。記事の公開に合わせて各言語版も公開されます。",
      "settings": "翻訳エンジン設定",
      "source": "原文の言語",
      "queue": "翻訳をキューに追加",
      "queueing": "送信中...",
      "selectAll": "すべて選択",
      "selectNone": "選択解除",
      "missing": "未翻訳",
      "queued": "待機中",
      "running": "翻訳中",
      "ready": "公開待ち",
      "live": "公開中",
      "stale": "原文更新あり",
      "failed": "失敗",
      "retrying": "再試行待ち",
      "open": "翻訳を表示",
      "statusFailed": "翻訳ステータスを読み込めませんでした。",
      "queuedToast": "翻訳ジョブをキューに追加しました。バックグラウンドで実行されます。",
      "availableLanguages": "他の言語で読む"
    }
  },
  "home": {
    "viewOnGithub": "GitHubで見る",
    "viewDocs": "ドキュメントを見る",
    "docs": "ドキュメント",
    "switchToLight": "ライトモードに切り替え",
    "switchToDark": "ダークモードに切り替え",
    "dashboard": "ダッシュボード",
    "login": "ログイン",
    "getStarted": "はじめる",
    "goToDashboard": "ダッシュボードへ"
  },
  "operations": {
    "sourceQuestion": "どのようにして当サイトを知りましたか？",
    "optional": "任意",
    "noSourceSelected": "回答しない",
    "sourceNote": "きっかけを入力してください",
    "sourceLabels": {
      "google": "Google 検索",
      "bing": "Bing 検索",
      "friend": "友人の紹介",
      "blog_forum": "ブログ・技術フォーラム",
      "other": "その他",
      "unknown": "未回答"
    },
    "notifications": "通知センター",
    "notificationHistory": "すべての通知",
    "notificationPreferences": "グループの通知設定",
    "notificationPreferencesHint": "提供開始・終了や価格変更の通知を受け取る残高払いグループとサブスクリプショングループを選択できます。配信済みの通知は引き続き閲覧できます。",
    "subscribed": "購読中",
    "unsubscribed": "購読解除済み",
    "noAvailableGroups": "購読できるグループはありません。",
    "subscriptionGroup": "サブスクリプショングループ",
    "standardBalanceGroup": "標準の残高払いグループ",
    "notificationGroup": "グループ",
    "groupPreferencesPartial": "一部のグループを読み込めませんでした。",
    "clearGroupFilter": "グループの絞り込みを解除",
    "kind": {
      "price_increase": "価格引き上げ",
      "price_decrease": "価格引き下げ",
      "new_plan": "新しいプラン",
      "plan_unlisted": "プラン提供終了",
      "new_group": "新しいグループ",
      "group_unlisted": "グループ提供終了",
      "system": "システムのお知らせ",
      "activity": "イベント"
    },
    "unreadOnly": "未読のみ",
    "audienceModes": { "all": "すべてのユーザー", "groups": "指定グループ", "users": "指定ユーザー" },
    "selectGroups": "グループを1つ以上選択",
    "invalidAudience": "グループを選択するか、有効なユーザー ID を入力してください。",
    "linkedTarget": "関連グループまたはプラン",
    "linkedPlan": "サブスクリプションプラン",
    "noLinkedTarget": "グループやプランに関連付けない",
    "selectStandardGroup": "残高払いグループを選択",
    "openPlan": "サブスクリプションプランを見る",
    "openGroup": "グループを見る",
    "groupUnavailable": "このグループは現在利用できません。",
    "standardRateMultiplier": "グループの基本料金倍率",
    "noNotifications": "通知はありません",
    "planUnavailable": "このプランは現在利用できません。",
    "unreadCount": "未読通知"
  },
  "channelStatus": {
    "websiteStatus": "サイトの稼働状況",
    "uptime": { "up": "正常", "down": "障害発生", "maintenance": "メンテナンス中", "unknown": "状態不明" },
    "opensInNewTab": "（新しいタブで開きます）"
  },
  "nav": {
    "dashboard": "ダッシュボード",
    "emailBroadcasts": "メール一斉配信",
    "apiKeys": "APIキー",
    "playground": "プレイグラウンド",
    "playgroundDescription": "ストリーミング応答とコスト削減をリアルタイムでテスト",
    "teams": "チーム",
    "teamsDescription": "USD 残高プールを共有し、メンバー別の上限と利用状況を管理",
    "usage": "利用履歴",
    "profile": "プロフィール",
    "modelPlaza": "モデル広場",
    "lightMode": "ライトモード",
    "language": "言語",
    "darkMode": "ダークモード",
    "collapse": "折りたたむ",
    "expand": "展開",
    "logout": "ログアウト",
    "docs": "ドキュメント",
    "channelStatus": "チャネルの状態",
    "recharge": "チャージ",
    "mySubscriptions": "マイサブスクリプション",
    "sections": {
      "overview": "概要・監視",
      "resources": "ユーザー・リソース",
      "operations": "運用・財務",
      "system": "セキュリティ・システム",
      "workspace": "ワークスペース",
      "services": "サービス・チャネル",
      "billing": "請求・特典",
      "account": "アカウント設定"
    }
  },
  "errors": {
    "pageNotFound": "ページが見つかりません",
    "pageNotFoundDescription": "お探しのページは存在しないか、移動された可能性があります。",
    "goBack": "前のページへ戻る",
    "goToDashboard": "ダッシュボードへ",
    "goToHome": "ホームへ戻る",
    "needHelp": "お困りですか？",
    "contactSupport": "サポートに問い合わせる"
  },
  "seo": {
    "home": {
      "title": "Claude・GPT・Gemini対応 統合AI APIゲートウェイ",
      "description": "Claude・GPT・Geminiを1つのOpenAI/Anthropic互換APIで統合利用。Claude Code・Cursor・Codex CLI対応、公式よりお得な料金とゼロデータ保持（ZDR）を実現。"
    },
    "market": {
      "title": "AIモデル料金比較・API価格",
      "description": "公開 AI モデルの入力・出力・キャッシュトークン単価を比較できます。ログインするとアカウントのグループで利用可能なモデルとレートを確認できます。"
    },
    "plans": {
      "title": "AI API サブスクリプションプラン・対象モデル一覧",
      "description": "AI API サブスクリプションプランの料金、利用可能なモデル一覧、ローリング上限、各モデルの割引単価を分かりやすく比較できます。"
    },
    "docs": {
      "title": "APIドキュメント",
      "description": "統合AI APIの接続手順、OpenAI/Anthropic/Gemini SDK設定、コーディングエージェント連携、APIキー管理方法を解説。"
    },
    "quickstart": {
      "title": "クイックスタート — Claude Code・Cursor・Codex CLI対応",
      "description": "APIキー発行から最初のストリーミング呼び出しまで数分で完了。Claude Code・Cursor・Codex CLIや主要SDKの設定手順を掲載。"
    },
    "status": {
      "title": "サービスステータス",
      "description": "AI APIゲートウェイのリアルタイム稼働状況、イングレス準備状態、推論エンドポイントの応答レイテンシを確認できます。"
    },
    "support": {
      "title": "サポート・ヘルプセンター",
      "description": "Request IDを使ったトラブルシューティング、ドキュメント案内、技術・請求に関するお問い合わせ窓口をご案内します。"
    },
    "partners": {
      "title": "パートナー・代理店プログラム — 統合AI APIゲートウェイ",
      "description": "統合マルチモデルAPIゲートウェイの代理店・リセラー・コミュニティパートナーを募集。リアルタイム監視、ゼロデータ保持（ZDR）、専任オンボーディング支援を提供します。"
    },
    "terms": {
      "title": "利用規約・同意文書",
      "description": "AI APIゲートウェイのご利用に適用される利用規約、適正利用ポリシー、および法的同意文書をご確認いただけます。"
    },
    "privacy": {
      "title": "プライバシーとゼロデータ保持ポリシー",
      "description": "APIプロンプトや出力を保存・学習利用しない厳格なゼロデータ保持（ZDR）方針、最小限の課金ログ、GDPR対応について説明します。"
    },
    "refundPolicy": {
      "title": "返金ポリシー",
      "description": "未使用プリペイドAPIクレジットの返金条件、セルフサービス返金手順、対象外項目、および返金処理期間の明確なルールをご案内します。"
    },
    "tokushoho": {
      "title": "特定商取引法に基づく表記",
      "description": "日本のお客様向けの特定商取引法に基づく法定表記。事業者情報、サービス料金、支払方法、提供時期、返金規定を掲載しています。"
    }
  },
  "themeConfig": {
    "title": "外観設定",
    "description": "テーマモード、カラープリセット、角丸、フォント、レイアウトをカスタマイズします。",
    "openSettings": "テーマ設定",
    "theme": "テーマ",
    "appearance": "外観",
    "modes": {
      "system": "システム",
      "light": "ライト",
      "dark": "ダーク"
    },
    "colorPreset": "カラープリセット",
    "presets": {
      "default": "デフォルト",
      "anthropic": "Anthropic",
      "roseGarden": "ローズガーデン",
      "lakeView": "レイクビュー",
      "sunsetGlow": "サンセット",
      "forestWhisper": "フォレスト",
      "oceanBreeze": "オーシャン",
      "lavenderDream": "ラベンダー",
      "neutral": "モノクロ"
    },
    "radius": "角丸",
    "radiusOptions": {
      "none": "0",
      "sm": "SM",
      "md": "MD",
      "lg": "LG"
    },
    "font": "フォント",
    "fontOptions": {
      "system": "システム",
      "sans": "サンセリフ",
      "serif": "セリフ"
    },
    "sidebarStyle": "サイドバーのスタイル",
    "sidebarVariants": {
      "inset": "インセット",
      "floating": "フローティング",
      "sidebar": "クラシック"
    },
    "reset": "デフォルトに戻す"
  },
  "auth": {
    "defaultSubtitle": "統合 AI API ゲートウェイ",
  },
  "commandPalette": {
    "placeholder": "ページ、操作、パスを検索…",
    "currentPage": "現在のページ",
    "groups": {
      "recent": "最近のアクセス",
      "navigation": "ナビゲーション",
      "admin": "管理コンソール",
      "quickActions": "クイック操作",
    },
    "actions": {
      "toggleTheme": "ライト / ダーク切替",
      "toggleThemeDesc": "ライトとダークの外観を素早く切り替えます",
      "focusSearch": "ページ内検索にフォーカス",
      "focusSearchDesc": "現在のページの検索入力欄に移動します",
    },
    "emptyHint": "ページ名、パス、またはキーワード（例：キー、請求、テーマ）を入力してください",
    "clearSearch": "検索をクリア",
    "shortcuts": {
      "palette": "パレット",
      "theme": "テーマ",
      "pageSearch": "ページ検索",
      "navigate": "移動",
      "select": "選択",
      "close": "閉じる",
    },
  },
  "commandMenu": {
    "title": "コマンドメニュー",
    "placeholder": "ページやコマンドを検索...",
    "empty": "一致する結果が見つかりません。",
    "groups": {
      "navigation": "ナビゲーション",
      "theme": "テーマ"
    },
    "actions": {
      "switchToLight": "ライトモードに切り替え",
      "switchToDark": "ダークモードに切り替え",
      "switchToSystem": "システムテーマに従う",
      "openThemeSettings": "外観設定を開く"
    },
    "hints": {
      "navigate": "移動",
      "select": "選択",
      "close": "閉じる"
    }
  },
  "publicPortal": {
    "nav": {
      "quickstart": "クイックスタート",
      "download": "ダウンロード",
      "serviceStatus": "サービスステータス",
      "partners": "パートナー募集",
      "support": "サポート",
      "terms": "利用規約",
      "privacy": "プライバシーポリシー",
      "refundPolicy": "返金ポリシー",
      "tokushoho": "特定商取引法に基づく表記"
    },
    "quickstart": {
      "documentTitle": "クイックスタートガイド",
      "eyebrow": "導入ガイド",
      "title": "モデル料金の確認から最初のストリーミングリクエストまで",
      "subtitle": "以下の6ステップで、モデルと料金の確認、アカウント登録、入金、APIキー作成、ストリーミング送信、リクエストIDによる利用確認を行えます。",
      "primaryCtaAuthenticated": "コンソールを開く",
      "primaryCtaRegister": "アカウント作成",
      "primaryCtaLogin": "ログイン",
      "secondaryCtaModels": "モデル一覧を見る",
      "secondaryCtaDocs": "ドキュメントを読む",
      "copyBaseUrl": "Base URLをコピー",
      "baseUrlCopied": "Base URLをコピーしました",
      "firstRequestTitle": "最初のストリーミングリクエスト",
      "placeholdersHint": "プレースホルダー：YOUR_API_KEY は発行したキーに、MODEL_ID はモデル一覧の利用可能なIDに置き換えてください。架空のモデルや料金は表示しません。",
      "stepsOutlineTitle": "導入ステップ",
      "jumpToSnippet": "上部のコード例へ移動",
      "endpointsSummary": "互換エンドポイント：{openai} · {anthropic}",
      "registrationDisabledBadge": "セルフ登録停止中",
      "paymentDisabledBadge": "引き換えコードのみ",
      "stepShort": {
        "pricing": "モデルと料金",
        "account": "アカウント",
        "payment": "残高・引き換え",
        "apiKey": "APIキー作成",
        "stream": "初回ストリーミング",
        "usage": "利用履歴とID",
      },
      "stepLabel": "ステップ {step}",
      "steps": {
        "pricing": {
          "title": "1. 料金とモデル一覧を確認",
          "description": "リクエスト送信前に、利用可能なグループ、課金方式（トークン・リクエスト・画像・動画）、単価を確認します。",
          "actionModels": "モデル一覧を開く",
          "actionLoginModels": "ログインしてモデルを見る",
          "actionDocs": "ドキュメントを開く",
          "noteProtected": "この環境ではモデル一覧の閲覧にログインが必要です。"
        },
        "account": {
          "title": "2. アカウント登録またはログイン",
          "description": "アカウントを作成またはログインしてキー管理、支払い、利用履歴にアクセスします。続行前に公開中の規約を確認してください。",
          "actionRegister": "アカウント作成",
          "actionLogin": "ログイン",
          "actionConsole": "ダッシュボードへ",
          "actionTerms": "利用規約",
          "registrationClosedNote": "現在セルフ登録は停止中です。既存アカウントでログインしてください。"
        },
        "payment": {
          "title": "3. 残高チャージまたはプラン購入",
          "description": "本サイトで有効な決済方法を使って残高を追加するか、対象プランを購入します。",
          "actionPayment": "支払いページへ",
          "actionRedeem": "引き換えコードを使う",
          "actionOrders": "注文履歴を見る",
          "noteRedeemOnly": "オンライン決済はこの環境で無効です。引き換えコードを使用するかサポートへお問い合わせください。"
        },
        "apiKey": {
          "title": "4. APIキーを作成",
          "description": "コンソールでAPIキーを発行し、利用したいモデルを含むグループを選択します。",
          "actionKeys": "APIキーを作成",
          "tip": "APIキーはサーバーやローカル環境で安全に保管してください。アプリごとにキーを分けると上限管理や失効が容易です。"
        },
        "stream": {
          "title": "5. 最初のストリーミングリクエストを送信",
          "description": "OpenAIまたはAnthropic互換クライアントのベースURLにゲートウェイを指定し、streamを有効にして送信します。curlに-iを付けるとX-Client-Request-IDヘッダーを確認できます。",
          "baseUrlLabel": "ゲートウェイ ベースURL",
          "copySnippet": "コピー",
          "copied": "コピーしました",
          "openaiTab": "OpenAI Chat（ストリーミング）",
          "anthropicTab": "Anthropic Messages（ストリーミング）",
          "curlNote": "YOUR_API_KEY を発行したキーに、MODEL_ID を利用可能なモデルIDに置き換えてください。"
        },
        "usage": {
          "title": "6. 利用履歴を確認しリクエストIDをコピー",
          "description": "コンソールの「利用履歴」でトークン数、レイテンシ、課金額を確認します。問い合わせ時は各行の永続リクエストIDをコピーできます。",
          "actionUsage": "利用履歴を開く",
          "actionKeyUsage": "公開キー利用状況",
          "actionSupport": "お困りですか？サポートへ",
          "requestIdNote": "通常のHTTPリクエストはレスポンスヘッダーにX-Client-Request-IDを返し、利用履歴ではclient:<X-Client-Request-ID>として保存されます。WebSocketや非同期タスクでは固有のIDが記録される場合があります。"
        }
      },
      "resourcesTitle": "関連リソース",
      "resourcesSubtitle": "稼働状況の確認、公開中の規約、リクエストIDを添えたサポート問い合わせへ進めます。"
    },
    "status": {
      "documentTitle": "サービスステータス",
      "eyebrow": "リアルタイム準備状況",
      "title": "サービスステータス",
      "subtitle": "HAエッジの /ingress-ready を優先確認し、単機構成では /api/v1/status へフォールバックして観測範囲を明示します。",
      "refresh": "再チェック",
      "openExternalMonitor": "リアルタイム監視ページを開く",
      "checking": "確認中...",
      "probeTarget": "確認対象エンドポイント",
      "httpStatus": "HTTPステータス",
      "latency": "応答時間",
      "lastChecked": "最終確認",
      "notAvailable": "なし",
      "scopeBadges": {
        "haIngress": "HAエッジ入口",
        "nodeStatus": "応答ノードのみ"
      },
      "states": {
        "checking": {
          "badge": "確認中",
          "title": "ライブ準備状況を確認しています...",
          "description": "/ingress-ready を優先確認し、未設定の場合は /api/v1/status を確認します。"
        },
        "ready": {
          "badge": "準備完了"
        },
        "readyIngress": {
          "title": "HA入口は準備完了です",
          "description": "HAエッジの /ingress-ready が HTTP 200（ready）を返しました（管理・通常推論・Responses 対象）。"
        },
        "readyNode": {
          "title": "入口ゲートウェイノードは準備完了です",
          "description": "応答ノードが /api/v1/status から HTTP 200（ready）を返しました（当該ノード依存のみ確認）。"
        },
        "notReady": {
          "badge": "利用不可"
        },
        "notReadyIngress": {
          "title": "HA入口が利用不可を返しました",
          "description": "HAエッジの /ingress-ready が HTTP 503（unavailable）を返しました。"
        },
        "notReadyNode": {
          "title": "入口ノードが未準備を返しました",
          "description": "/api/v1/status が HTTP 503（not_ready）を返しました。依存障害・メンテナンス・ドレイン中の可能性があります。"
        },
        "unobserved": {
          "badge": "未観測",
          "title": "稼働シグナルを外部から観測できません",
          "description": "/ingress-ready と /api/v1/status のいずれも既定形式を返しませんでした（最終 HTTP {status}）。"
        },
        "timeout": {
          "badge": "タイムアウト",
          "title": "準備状況チェックがタイムアウトしました",
          "description": "/ingress-ready または /api/v1/status から制限時間内に応答がありませんでした。ネットワークを確認して再試行してください。",
        },
        "unreachable": {
          "badge": "到達不可",
          "title": "ステータスエンドポイントに接続できません",
          "description": "ブラウザからのリクエストが失敗またはタイムアウトしました。"
        }
      },
      "fallbackTrace": "/ingress-ready（HTTP {ingressStatus}）を確認し、/api/v1/status にフォールバックしました",
      "fallbackTraceError": "/ingress-ready に到達できないため /api/v1/status にフォールバックしました",
      "probeBreakdownTitle": "リアルタイム確認内訳",
      "probeRows": {
        "haIngressName": "HA エッジ入口",
        "nodeStatusName": "現在の入口ノード",
        "notConfiguredFallback": "未設定（HTTP {status}）・ノード確認へフォールバック",
        "skippedCovered": "HAエッジでカバー済み",
        "timeout": "タイムアウト",
        "failed": "接続失敗",
        "unexpected": "予期しない応答（HTTP {status}）",
      },
      "notObservedTag": "未観測",
      "monitorAuthNote": "チャネル監視の確認にはログインが必要です",
      "nextStepsTitle": "関連リンク",
      "scopeTitle": "観測範囲と未観測範囲",
      "observedTitle": "現在観測している内容",
      "observedItems": {
        "haIngress": "HAエッジ（/ingress-ready）：管理・通常推論・Responses 経路を対象とするキャッシュなしチェック。",
        "nodeStatus": "入口ノード状態（/api/v1/status）：応答ノード単体のDB・Redis・メンテナンス/ドレイン状態チェック。"
      },
      "unobservedTitle": "このページで未観測の内容",
      "unobservedItems": {
        "history": "過去の稼働率（SLA％）や障害タイムラインは記録・表示していません。",
        "upstreams": "個別の外部AIプロバイダーやモデル単位の稼働状況はここでは測定されません。",
        "regions": "リージョン別遅延やアカウント別レート制限残量はここでは観測されません。"
      },
      "channelMonitorCta": "チャネル監視を開く",
      "modelPlazaCta": "モデル料金を見る",
      "liveChannelsTitle": "チャネル・モデルのリアルタイム状態",
      "liveChannelsSubtitle": "公開グループと主要モデルを定期的にアクティブ監視し、稼働率・応答遅延・直近60回のチェック履歴を表示します。行をクリックするとモデル別の詳細推移を確認できます。",
      "observedChannels": "上流チャネル・モデル監視：公開グループと主要モデルの接続性・応答遅延・7/15/30日稼働率を定期プローブで確認しています。",
      "supportCta": "リクエストIDを添えて問題を報告",
      "quickstartCta": "クイックスタートへ戻る"
    },
    "support": {
      "documentTitle": "サポート",
      "eyebrow": "カスタマーサポート",
      "title": "サポートとリクエストIDの共有",
      "subtitle": "利用履歴からコピーしたリクエストIDを優先してお知らせください。記録前に失敗した場合は X-Request-ID と X-Client-Request-ID の両方を添えてください。",
      "contactTitle": "設定済みのサポート連絡先",
      "contactConfiguredHint": "サイト運営者が設定した公開連絡先です。",
      "contactEmptyTitle": "公開サポート連絡先は未設定です",
      "contactEmptyDescription": "管理者により contact_info がまだ公開されていません。コンソールのお知らせまたは組織管理者へご確認ください。",
      "copyContact": "連絡先をコピー",
      "copied": "コピーしました",
      "requestIdTitle": "リクエストIDの確認とコピー方法",
      "requestIdSteps": {
        "fromUsageTitle": "方法1：利用履歴ページからコピー（優先）",
        "fromUsageBody": "ログイン後に利用履歴を開き、対象行の「リクエストID」列からコピーしてください（通常HTTPは client:<X-Client-Request-ID>）。",
        "fromHeaderTitle": "方法2：失敗時は X-Request-ID と X-Client-Request-ID の両方を共有",
        "fromHeaderBody": "利用履歴に記録される前に失敗した場合は、HTTPレスポンスヘッダーの X-Request-ID と X-Client-Request-ID の両方を共有してください。"
      },
      "openUsageCta": "利用履歴を開く",
      "openKeyUsageCta": "公開キー利用状況",
      "openStatusCta": "サービスステータスを確認",
      "helperTitle": "サポート用サマリー作成",
      "helperDescription": "利用履歴のリクエストID（失敗時は X-Request-ID / X-Client-Request-ID）、モデル名、事象メモから問い合わせ要約をコピーできます。",
      "requestIdInputLabel": "利用履歴リクエストID（または X-Client-Request-ID / X-Request-ID）",
      "requestIdInputPlaceholder": "例: client:550e8400-e29b-41d4-a716-446655440000",
      "modelInputLabel": "モデル（任意）",
      "modelInputPlaceholder": "例: gpt-4o / claude-sonnet-4-5",
      "issueInputLabel": "発生した事象（任意）",
      "issueInputPlaceholder": "HTTPステータス、失敗時の X-Request-ID、エラー内容など",
      "copySummary": "サマリーをコピー",
      "summaryCopied": "コピーしました",
      "channelsLabel": "利用可能な連絡先",
      "operatorNoteLabel": "運営者メモ",
      "openLink": "リンクを開く",
      "sendEmail": "メールを送る",
      "selfServiceTitle": "利用可能なセルフ確認リンク",
      "openDocsCta": "ドキュメントを見る",
      "openHelpCenterCta": "ヘルプセンター",
      "copyValue": "コピー",
      "timeInputLabel": "発生日時（任意）",
      "timeInputPlaceholder": "例：2026-12-01 14:30 JST",
      "fillCurrentTime": "現在時刻を入力",
      "clearForm": "クリア",
      "copyFailed": "コピーに失敗しました。手動で選択してコピーしてください",
      "copyOnlyNote": "このフォームは問い合わせ用サマリーをコピーするための補助ツールです。チケットの自動送信は行いません。",
      "summaryPreviewLabel": "プレビュー"
    },
    "terms": {
      "documentTitle": "利用規約・同意文書",
      "eyebrow": "ポリシーと規約",
      "title": "利用規約",
      "subtitle": "{siteName} の利用に関する正式な法的規約です。製品利用ルール、課金・返金、ゼロデータ保持、免責事項および規約違反時の措置を定めます。",
      "updatedAt": "最終更新：{date}",
      "openDocument": "文書を読む",
      "availableDocumentsTitle": "公式規約文書一覧",
      "summaryTitle": "アカウント登録・ログインおよび API 利用による同意",
      "summaryBody": "アカウント登録、ログイン、プリペイドクレジットやサブスクリプションの購入、または {siteName} の API エンドポイントの利用を行うことにより、お客様は本利用規約ならびにプライバシー・ゼロデータ保持ポリシーおよび返金ポリシーに法的に拘束されることに同意したものとみなされます。",
      "sections": {
        "serviceAccount": {
          "title": "1. サービス範囲とアカウントセキュリティ",
          "body": "{siteName} は開発者・法人向けに統合プロトコル互換、リアルタイム従量計測、およびアクセス制御を提供する商用 AI API ゲートウェイです：",
          "itemEligibility": "お客様は 18 歳以上（または居住地域の成人年齢以上）であり、法人を代表して利用する場合は当該法人を本規約に拘束する正当な権限を有しているものとします。",
          "itemSecurity": "ログイン認証情報、二要素認証（TOTP/Passkey）、およびアカウントに発行されたすべての API キーの管理責任はお客様にあり、漏洩が疑われる場合は直ちにキーを失効させサポートへご連絡ください。"
        },
        "usageRules": {
          "title": "2. 製品利用ルールと禁止事項",
          "body": "{siteName} を経由するすべての API 通信は、適法かつ公正な利用基準を満たす必要があります：",
          "itemLawful": "適用される国内外の法令および輸出管理規制を遵守し、適法な商用・研究・ソフトウェア開発目的でのみ利用してください。",
          "itemNoAbuse": "違法行為、児童性的搾取（CSAM）、暴力・テロ、マルウェア、フィッシング、詐欺、プライバシー侵害、または知的財産権侵害に該当するコンテンツの生成・配布・支援を厳禁します。",
          "itemNoBypass": "レート制限・同時実行数・利用上限・課金計測の回避、複数アカウントによる無料枠の不正取得、DDoS・無断の侵入テスト、リバースエンジニアリング、または規約違反の再販・認証共有を禁止します。",
          "itemUpstream": "すべてのリクエストは、接続先の上流 AI モデルプロバイダーが定める利用規約および安全ガイドラインにも準拠する必要があります。"
        },
        "billingRefunds": {
          "title": "3. 課金・プリペイドクレジット・返金",
          "body": "{siteName} は公開モデルに対して透明性の高いリアルタイム計測と明確な課金を提供します：",
          "itemPricing": "トークン単価（入力・出力・キャッシュ）およびリクエスト単価は公開されており、API 処理完了時に実績に応じて自動課金されます。",
          "itemPayment": "決済は PCI 準拠の決済代行事業者または Merchant of Record により安全に処理され、適用税額は決済時に表示されます。電子領収書（Payment Receipt）は管理画面からダウンロード可能です。",
          "itemRefunds": "未使用残高や重複課金の返金条件・手続きは返金ポリシーに従います。消費済みクレジット、特典・プロモーション枠、規約違反に関連する残高は返金対象外です。",
          "refundPolicyCta": "返金ポリシーの全文を読む"
        },
        "privacyZdr": {
          "title": "4. データプライバシーとゼロデータ保持（ZDR）",
          "body": "{siteName} はプライバシー最優先のパススルー型 API ゲートウェイとして設計されています：",
          "itemZeroRetention": "API プロンプト、システム指示、ツール呼び出し、および生成結果はメモリ上でストリーミング処理され、永続ログには保存されず、AI モデルの学習にも一切使用されません。",
          "itemMetadata": "正確な課金・障害調査・不正防止のため、内容を含まない最小限のメタデータ（日時、モデル ID、トークン数、USD 課金額、HTTP ステータス、リクエスト ID、一時的セキュリティ情報）のみを記録します。プロフィール画面から GDPR に基づくデータエクスポートおよびアカウント削除が可能です。",
          "privacyPolicyCta": "プライバシー・ZDR ポリシーの全文を読む"
        },
        "disclaimers": {
          "title": "5. サービス可用性・免責事項・責任制限",
          "body": "{siteName} の利用に適用される免責および責任制限は以下のとおりです：",
          "itemAsIs": "本サービスおよびすべての API は「現状有姿（AS IS）」かつ「提供可能な範囲（AS AVAILABLE）」で提供され、商品性、特定目的適合性、非侵害、または無中断・無エラー動作について明示・黙示を問わず一切の保証を行いません。",
          "itemAiOutput": "AI モデルの出力は確率的であり誤りを含む可能性があります。生成結果の正確性・適法性・適合性は保証されず、本番環境や医療・法律・金融等の重要判断に使用する前にお客様自身の責任で検証する必要があります。",
          "itemUpstreamOutage": "上流プロバイダーの障害・レート制限・モデル廃止、計画メンテナンス、通信障害、または不可抗力に起因する遅延・中断について当プラットフォームは責任を負いません。",
          "itemLiabilityCap": "法令で許容される最大限の範囲において、間接損害・付随的損害・逸失利益について責任を負わず、当プラットフォームの賠償責任総額は請求事由発生前 12 か月間にお客様が実際に支払った利用料金（支払いがない場合は 100 米ドル）または法令上の最低限度を上限とします。"
        },
        "userBreach": {
          "title": "6. 規約違反時の措置と損害賠償責任",
          "body": "プラットフォームの安全性と決済コンプライアンスを守るため、{siteName} は違反行為に対して厳格に対処します：",
          "itemEnforcement": "本規約違反、不正利用、違法行為、または決済不正が確認あるいは合理的に疑われる場合、事前通知なく直ちにレート制限、API キー失効、残高凍結、アカウント停止または永久削除を行うことができ、違反関連費用は返金されません。",
          "itemChargeback": "API クレジット消費後に正当な理由なくチャージバック（決済異議申し立て）を行う行為は重大な規約違反となり、直ちにアカウント停止・キー失効・クレジット回収を行い、利用ログおよび領収書を決済ネットワークへ提出します。",
          "itemAccountability": "お客様のアカウントおよび発行された API キーを通じて実行されたすべてのリクエスト、送信内容、下流アプリおよび発生費用について、お客様が一切の法的・金銭的責任を負います。",
          "itemIndemnification": "お客様の規約違反、法令違反、または第三者の権利侵害に起因して当プラットフォームや運営者に生じた第三者からの請求、規制当局の制裁金、上流プロバイダーからの違約金、損害および合理的な弁護士費用について、お客様は当プラットフォームを防御・補償するものとします。"
        },
        "ipChanges": {
          "title": "7. 知的財産権・規約変更・紛争解決",
          "body": "{siteName} における権利帰属、規約改定および紛争解決手続きは以下のとおりです：",
          "itemOwnership": "適用法令および上流プロバイダーの規約の範囲内で、入力プロンプトおよび生成出力の権利はお客様に帰属します。プラットフォームのソフトウェア、UI、商標およびドキュメントに関する知的財産権は当プラットフォームおよびライセンサーに帰属します。",
          "itemModifications": "重要な規約改定についてはサイト上の告知、メール、または効力発生日の更新により事前通知します。発効日以降も継続して利用された場合、改定後の規約に同意したものとみなされます。",
          "itemDisputes": "本規約またはサービスに関する紛争は、まず公式サポート窓口を通じた誠実な協議により解決を図り、解決しない場合は運営事業者の所在法域の適用法に従って解決するものとします。"
        }
      },
      "contactNoteTitle": "規約や課金に関するお問い合わせ",
      "contactNoteEmpty": "公開連絡先はまだ設定されていません。",
      "corePoliciesTitle": "プライバシーおよび返金ポリシー",
      "privacyCardHint": "プロンプト・出力のゼロデータ保持ポリシー",
      "refundCardHint": "未使用クレジットの返金条件とセルフサービス手順",
      "backToQuickstart": "クイックスタート",
      "goToSupport": "サポート",
      "goToLogin": "ログイン"
    },
    "privacy": {
      "documentTitle": "プライバシーとゼロデータ保持ポリシー",
      "eyebrow": "プライバシーとデータ管理",
      "title": "プライバシーとゼロデータ保持ポリシー",
      "subtitle": "{siteName} における API トラフィック、課金メタデータ、およびアカウント情報の厳格なゼロデータ保持（Zero Data Retention）方針をご説明します。",
      "zdrHighlightTitle": "API プロンプトおよび生成結果のゼロデータ保持",
      "zdrHighlightBody": "{siteName} は API プロンプト、システム指示、モデルの生成結果を永続ログに保存せず、顧客の推論データを AI モデルの学習に使用することもありません。",
      "sections": {
        "noStorage": {
          "title": "1. 保存および学習に使用しないデータ",
          "body": "{siteName} は開発者のプライバシーを重視するパススルー API ゲートウェイとして動作します：",
          "itemPrompts": "プロンプト、チャットメッセージ、ツール呼び出し、生成された出力はメモリ上でストリーミング転送され、配信後直ちに破棄されます。",
          "itemTraining": "顧客の推論ペイロードがモデルの学習、ファインチューニング、またはデータセット作成のために保持されることはありません。",
          "itemTransit": "お客様のアプリケーション、当ゲートウェイ、および上流モデルプロバイダー間の通信はすべて TLS で暗号化されます。"
        },
        "metadataLogged": {
          "title": "2. 記録する課金・運用メタデータ",
          "body": "正確な課金計算、レート制限、障害調査のため、内容を含まない最小限のメタデータのみを記録します：",
          "itemUsage": "リクエスト日時、モデル ID、API キー参照、入力/出力/キャッシュトークン数、および USD 課金額。",
          "itemDiagnostics": "HTTP ステータスコード、レイテンシ、サポート調査用のリクエスト ID（X-Client-Request-ID / X-Request-ID）。",
          "itemSecurity": "ゲートウェイの可用性保護および ACL 適用に必要な一時的な IP・不正利用防止テレメトリ。"
        },
        "accountBilling": {
          "title": "3. アカウント・請求および決済情報",
          "body": "{siteName} でアカウントを作成または残高をチャージする際、サービス運営に必要な最小限の情報のみを保存します：",
          "itemProfile": "アカウントメール、認証連携、領収書（Payment Receipt）発行用の任意請求先情報（会社名/氏名、住所、国、VAT/税番号）、および注文履歴。",
          "itemProcessors": "カード番号などの機密決済情報は PCI 準拠の決済代行業者（Stripe、Airwallex 等）が直接処理し、当社サーバーには保存されません。"
        },
        "upstreamSecurity": {
          "title": "4. 上流 AI プロバイダーとセキュリティ管理",
          "body": "{siteName} 経由のリクエストは商用 AI API エンドポイントへ転送されます。スコープ付き API キー、利用上限、2 段階認証（TOTP）、パスキーでワークスペースを保護できます。"
        },
        "cookies": {
          "title": "5. 必須 Cookie のみを使用",
          "body": "{siteName} は認証セッション、セキュリティトークン、テーマ設定および言語選択に必要な最小限の Cookie・ローカルストレージのみを使用します。第三者の広告トラッカーやクロスサイト追跡 Cookie は使用しません。"
        },
        "dataRights": {
          "title": "6. お客様の管理権限と GDPR セルフサービス",
          "body": "プロフィール設定からいつでも請求先情報の更新・削除や API キーの即時失効が可能です。プライバシーに関するお問い合わせは {siteName} サポートまでご連絡ください。",
          "gdprSelfService": "GDPR および適用されるプライバシー法に基づき、プロフィール設定からアカウントデータの JSON エクスポートやアカウントの完全削除をセルフサービスで実行できます。",
          "managePrivacyCta": "プロフィールでプライバシー・データ設定を開く"
        }
      },
      "contactTitle": "プライバシーおよびデータ保護に関するお問い合わせ",
      "discordSupport": "Discord サポート"
    },
    "refundPolicy": {
      "documentTitle": "返金ポリシー",
      "eyebrow": "課金と返金",
      "title": "返金ポリシー",
      "subtitle": "{siteName} における未使用クレジットの返金条件、セルフサービス申請手順、および処理期間をご案内します。",
      "summaryTitle": "未使用プリペイドクレジットの透明な返金対応",
      "summaryBody": "{siteName} の返金対応決済手段でチャージされた未使用クレジットは、元の決済方法への返金対象となり、注文履歴ページから即座に返金見積もりを確認できます。",
      "sections": {
        "eligibility": {
          "title": "1. 返金対象となるケース",
          "body": "以下の場合に返金を申請できます：",
          "itemUnused": "返金対応決済手段（Stripe 等）で完了した残高チャージ注文のうち未使用のプリペイドクレジット。",
          "itemDuplicate": "誤操作による重複課金、または確認されたプラットフォーム側の課金エラー。",
          "itemPartial": "一部使用済み注文に対する部分返金にも対応しており、残存未使用クレジットに基づく見積もりが自動算出されます。"
        },
        "exclusions": {
          "title": "2. 返金対象外となる項目",
          "itemConsumed": "モデル API リクエストおよびトークン消費により既に使用されたクレジット。",
          "itemBonus": "プロモーションクレジット、チャージボーナス、紹介リベート、および引き換えコードによる付与分。",
          "itemAbuse": "不正行為、チャージバック悪用、または利用規約違反により停止されたアカウントの残高。"
        },
        "selfService": {
          "title": "3. セルフサービス返金手順",
          "body": "対象の残高チャージ注文はコンソールから直接返金申請できます：",
          "step1": "ログインしてダッシュボードの「注文履歴」を開きます。",
          "step2": "対象の完了済み残高注文で「返金を申請」をクリックし、即時に算出される返金対象クレジットと返金額を確認します。",
          "step3": "簡単な理由を入力して確定すると、未使用クレジットが差し引かれ、元の決済手段へ返金処理が開始されます。"
        },
        "processing": {
          "title": "4. 処理期間と決済手段について",
          "body": "承認されたカード/Stripe 返金は直ちに開始され、通常 5〜10 営業日以内にカード明細へ反映されます（発行会社により異なります）。暗号資産（USDT）等の決済手段はサポート確認が必要な場合があります。"
        },
        "disputes": {
          "title": "5. 請求に関するご質問と異議申し立て",
          "body": "{siteName} のご請求に心当たりがない場合や注文についてご不明点がある場合は、カード会社へチャージバックを申請する前にサポートまたはチケットでお問い合わせください。"
        }
      },
      "openOrdersCta": "注文履歴を開く",
      "contactTitle": "請求・返金サポート"
    },
    "tokushoho": {
      "documentTitle": "特定商取引法に基づく表記",
      "eyebrow": "法定表記（日本）",
      "title": "特定商取引法に基づく表記",
      "subtitle": "日本国内から {siteName} をご利用のお客様向けの特定商取引法に基づく表記です。",
      "fields": {
        "seller": "販売事業者",
        "serviceName": "サービス名称",
        "address": "所在地",
        "contact": "お問い合わせ先",
        "price": "販売価格",
        "priceValue": "モデル広場およびチャージ画面にて各モデル・プランの USD 価格を表示",
        "additionalFees": "商品代金以外の必要料金",
        "additionalFeesValue": "インターネット接続・通信費はお客様のご負担となります。決済手数料が発生する場合は決済画面にて事前に表示されます。",
        "paymentMethods": "お支払方法",
        "paymentMethodsValue": "クレジットカード・デビットカード（Stripe、対応時は Apple Pay / Google Pay / JCB を含む）および決済画面に表示される決済手段。",
        "paymentTiming": "お支払時期",
        "paymentTimingValue": "残高チャージまたはサブスクリプション購入時に前払い決済。オートチャージ有効時は設定しきい値を下回った際に自動決済されます。",
        "deliveryTiming": "サービスの提供時期",
        "deliveryTimingValue": "決済完了確認後、直ちに API クレジットまたはサブスクリプションが付与されます。",
        "returns": "返品・キャンセル・返金",
        "returnsValue": "未使用のプリペイド残高は当サイトの返金ポリシーに基づき返金申請が可能です。",
        "disclosedUponRequest": "サポート窓口までご請求いただいた場合、遅滞なく開示いたします。",
        "contactViaSupport": "サポートページよりお問い合わせください。"
      }
    },
    "partners": {
      "documentTitle": "パートナー・代理店プログラム",
      "eyebrow": "パートナー・代理店募集",
      "title": "{siteName} と共に AI API ビジネスを拡大",
      "subtitle": "API リセラー・中継チャネル、開発者コミュニティ・技術発信者、AI SaaS 開発スタジオ、システムインテグレーター向けにパートナープログラムを提供しています。マルチモデル統合API、稼働監視、ゼロデータ保持（ZDR）、1対1の技術支援で事業成長を支えます。",
      "applyTicketCta": "サポートチケットで申請",
      "applyEmailCta": "メールで相談 {email}",
      "ticketSubject": "パートナー・代理店提携のお申し込み",
      "quickOverviewTitle": "プログラムの特徴",
      "highlights": {
        "protocols": "OpenAI・Anthropic・Gemini ネイティブ互換エンドポイント",
        "stability": "リアルタイム稼働監視とマルチアップストリーム冗長ルーティング",
        "privacy": "厳格なゼロデータ保持（ZDR）：プロンプトと応答を保存・学習利用しない設計",
        "support": "1対1のビジネス相談とエンジニア直結のチケットサポート"
      },
      "tracksTitle": "募集パートナー区分",
      "tracksSubtitle": "下流API配信、開発者コミュニティ運営、顧客向けAIシステム構築など、事業形態に合わせて最適な提携をご案内します。",
      "tracks": {
        "resellers": {
          "title": "API リセラー・中継チャネル",
          "description": "中継サイトやAPIディストリビューター向けに、安定したマルチモデル供給と透明な従量計測を提供します。"
        },
        "creators": {
          "title": "コミュニティ・技術メディア・講師",
          "description": "開発者コミュニティや技術ブログ・講座で、実用性と定着率の高い統合APIゲートウェイを紹介いただけます。"
        },
        "studios": {
          "title": "AI アプリ・SaaS 開発スタジオ",
          "description": "受託開発やマルチテナント SaaS 向けに、単一ゲートウェイと案件別 API キー管理で運用を簡素化します。"
        },
        "integrators": {
          "title": "システムインテグレーター・代理店",
          "description": "先端 LLM やコーディング・画像・ツール機能を業務システムへ組み込む際、専任の技術相談をご利用いただけます。"
        }
      },
      "advantagesTitle": "{siteName} が選ばれる理由",
      "advantagesSubtitle": "本番トラフィックの安定性、透明な運用、強固なプライバシー保護を土台に長期的な信頼構築を支援します。",
      "advantages": {
        "unifiedApi": {
          "title": "主要モデル・プロトコルに完全対応",
          "description": "Claude、GPT、DeepSeek、Gemini、GLM、Kimi、MiniMax をネイティブ OpenAI / Anthropic 互換で提供。Claude Code、Cursor、Cline、OpenCode、Codex CLI に対応します。"
        },
        "pricing": {
          "title": "透明で競争力のある料金体系",
          "description": "公開モデル料金とリアルタイム従量課金により、隠れた手数料なしで健全なビジネス設計が可能です。"
        },
        "monitoring": {
          "title": "チャネル稼働状況の可視化",
          "description": "リアルタイムステータス監視と自動フェイルオーバーにより、遅延や障害対応の負担を大幅に軽減します。"
        },
        "privacy": {
          "title": "標準でゼロデータ保持（ZDR）",
          "description": "パススルー設計により入出力を保存・学習利用せず、セキュリティ要件の厳しい法人・開発者にも安心です。"
        },
        "management": {
          "title": "用途別キー発行と明確な利用履歴",
          "description": "顧客・プロジェクト単位の API キー管理とリアルタイムなトークン・課金ログで精算がスムーズです。"
        },
        "engineeringSupport": {
          "title": "Request ID による迅速な技術サポート",
          "description": "サポートチケットで Request ID を共有するだけで、接続テストから本番障害まで素早く原因を特定します。"
        }
      },
      "benefitsTitle": "パートナー特典",
      "benefitsSubtitle": "提携形態と利用規模に応じて、個別に最適な支援内容をご提案します。",
      "benefits": {
        "tailoredPlan": {
          "title": "事業形態に応じた柔軟な提携設計",
          "description": "リセラー供給、コミュニティ紹介、法人導入など目的に合わせて1対1で提携プランを調整します。"
        },
        "priorityRouting": {
          "title": "導入設計・ルーティング支援",
          "description": "モデルグループ選定、プロトコル互換性、キャッシュ活用や並列設計まで技術面をサポートします。"
        },
        "transparentBilling": {
          "title": "セルフサービスでの透明な照合",
          "description": "コンソール上で利用履歴・残高推移・請求情報をリアルタイムに確認できます。"
        },
        "enablement": {
          "title": "すぐに使える多言語ドキュメント",
          "description": "クイックスタート、SDK サンプル、モデル料金一覧を顧客オンボーディング資料として活用できます。"
        }
      },
      "processTitle": "提携開始までの流れ",
      "processSubtitle": "お問い合わせから本番運用開始まで、4ステップでスムーズに進行します。",
      "process": {
        "step1": {
          "title": "提携申請の送信",
          "description": "件名が自動入力されるサポートチケット、またはビジネスメールから事業概要をお送りください。"
        },
        "step2": {
          "title": "1対1ヒアリング・プランすり合わせ",
          "description": "対象モデルやプロトコル要件、配信・紹介フローを確認し最適な提携方法をご提案します。"
        },
        "step3": {
          "title": "接続検証・環境設定",
          "description": "検証キーとモデルアクセス権限を設定し、ストリーミングやキャッシュ・ツール呼び出しの動作を確認します。"
        },
        "step4": {
          "title": "本番開始・継続サポート",
          "description": "本番トラフィック開始後も継続的な稼働監視と技術チケット対応で安定運用を支援します。"
        }
      },
      "contactTitle": "パートナー申請・お問い合わせ",
      "contactSubtitle": "最速対応のオンラインチケット（件名自動入力）またはビジネスメールより {siteName} チームへご連絡ください。",
      "ticketCardTitle": "オンラインサポートチケット（推奨）",
      "ticketCardDescription": "「パートナー・代理店提携のお申し込み」の件名が自動入力され、コンソール上で返信を確認できます。",
      "emailCardTitle": "ビジネスお問い合わせメール",
      "emailCardDescription": "メールでのご連絡をご希望の場合は、下記アドレス宛てに提携概要をお送りください。",
      "checklistTitle": "お問い合わせ時にあるとスムーズな情報",
      "checklistHint": "以下の4点をご記載いただくと、初回返信から具体的なご提案が可能です：",
      "copyTemplateCta": "テンプレートをコピー",
      "checklist": {
        "role": "パートナー区分（リセラー／中継運営、コミュニティ・メディア、AI SaaS スタジオ、SIer 等）",
        "models": "主な利用予定モデル・プロトコル（Claude、GPT、DeepSeek、Gemini、OpenAI/Anthropic SDK 等）",
        "scenario": "想定用途と対象ユーザー（開発ツール、API 配信、自社サービス、コミュニティ紹介 等）",
        "contact": "ご希望の連絡手段とタイムゾーン（メール、コンソールアカウント等）"
      },
      "faqTitle": "よくある質問",
      "faq": {
        "who": {
          "question": "どのような法人・個人が応募できますか？",
          "answer": "適法な商用または開発者向けユースケースを持つ API リセラー、中継事業者、開発者コミュニティ、技術発信者、AI スタジオ、SIer の皆様にご応募いただけます。"
        },
        "protocols": {
          "question": "対応しているプロトコルや開発ツールは何ですか？",
          "answer": "標準 OpenAI 互換 API、ネイティブ Anthropic Messages API、Gemini API に対応し、Claude Code、Cursor、Cline、Roo Code、OpenCode、Codex CLI でスムーズに動作します。"
        },
        "terms": {
          "question": "具体的な提携条件や精算方法はどのように決まりますか？",
          "answer": "リセラー運営、SaaS 連携、コミュニティ紹介で運用形態が異なるため、申請内容を確認のうえ1対1で条件や精算方法をすり合わせます。"
        },
        "privacy": {
          "question": "エンドユーザーのデータ保護と安定性はどのように確保されますか？",
          "answer": "ゼロデータ保持（ZDR）方針に基づきプロンプトや出力を保存・学習利用せず、リアルタイム監視と Request ID 診断で安定稼働を支えます。"
        }
      }
    }
  },
  "blog": {
    "title": "ブログ",
    "description": "製品アップデート、AIエンジニアリング記事、ベンチマーク、導入ガイドをお届けします。",
    "readMore": "記事を読む",
    "publishedAt": "公開日：{date}",
    "backToList": "ブログ一覧に戻る",
    "onThisPage": "目次",
    "emptyTitle": "公開済みの記事はまだありません",
    "emptyDescription": "記事が公開されるとここに表示されます。",
    "emptyPageTitle": "このページには記事がありません",
    "backToFirstPage": "最初のページへ戻る",
    "notFoundTitle": "記事が見つかりません",
    "notFoundDescription": "この記事は非公開になったか、移動または削除された可能性があります。",
    "unavailableTitle": "ブログを利用できません",
    "unavailableDescription": "現在のサイトモードではブログ記事の公開アクセスが制限されています。",
    "loadFailedTitle": "ブログを読み込めませんでした",
    "loadFailedDescription": "ネットワーク接続を確認してもう一度お試しください。",
    "retry": "再試行",
    "prevPage": "前へ",
    "nextPage": "次へ",
    "pageOf": "{page} / {total} ページ",
    "totalPosts": "全 {count} 件",
    "translation": {
      "title": "記事の翻訳",
      "hint": "Bilibili Index-Translate でタイトル、概要、Markdown 本文をバックグラウンドで翻訳し、各言語の記事 URL を生成します。翻訳は原文の公開後に表示されます。",
      "source": "原文の言語",
      "queue": "選択した言語に翻訳",
      "selectAll": "すべて選択",
      "selectNone": "選択を解除",
      "missing": "未翻訳",
      "queued": "待機中",
      "running": "翻訳中",
      "ready": "公開待ち",
      "live": "公開済み",
      "stale": "原文が更新済み",
      "failed": "翻訳失敗",
      "retrying": "再試行待ち",
      "open": "翻訳を読む",
      "statusFailed": "翻訳の状況を取得できませんでした。",
      "queuedToast": "翻訳をリクエストしました。エディターを閉じても続行されます。",
    },
    "editorial": {
      "mastheadLabel": "公式ブログ",
      "mastheadHeadline": "開発ノートとリリース",
      "latestLabel": "最新",
      "subscribeRss": "RSS で購読",
      "rssFeed": "RSS フィード",
      "coverStory": "注目記事",
      "readStory": "記事を読む",
      "moreStories": "その他の記事",
      "publishedLabel": "公開日",
      "readingLabel": "読了目安",
      "readingMinutes": "約 {minutes} 分",
      "copyLink": "リンクをコピー",
      "copiedLink": "コピー済み",
      "allPosts": "すべての記事",
      "keepReading": "続けて読む",
      "backPagesDocsLabel": "ドキュメント",
      "backPagesDocsTitle": "{siteName} を活用するためのガイド、API リファレンス、設定手順。",
      "backPagesDocsAction": "ドキュメントを見る",
      "backPagesSupportLabel": "サポート",
      "backPagesSupportTitle": "{siteName} の運用に関する質問、稼働状況、サポート案内。",
      "backPagesSupportAction": "サポートへ",
      "backPagesSubscribeLabel": "購読",
      "backPagesSubscribeBody": "新しい記事を RSS リーダーで受け取れます。アカウント登録は不要です。",
      "backPagesQuickstartPrompt": "{siteName} は初めてですか？",
      "backPagesQuickstartAction": "クイックスタートを見る"
    }
  },
  "profile": {
    "balanceNotify": {
      "webhookUrl": "Webhook アラート URL（Discord / Slack / カスタム JSON）",
      "webhookUrlHint": "残高がしきい値を下回った際に Discord/Slack 互換の JSON 通知を受け取る任意の公開 HTTPS Webhook URL。空欄にすると無効になります。",
      "webhookUrlPlaceholder": "https://discord.com/api/webhooks/... または https://hooks.slack.com/services/...",
      "webhookUrlInvalid": "有効な http:// または https:// の Webhook URL を入力してください。",
      "webhookUrlTooLong": "Webhook URL は 500 文字以内で入力してください。",
      "webhookSaved": "Webhook アラート URL を保存しました",
      "webhookCleared": "Webhook アラート URL を削除しました",
      "webhookTestButton": "テスト通知を送信",
      "webhookTesting": "送信中...",
      "webhookTestSuccess": "テスト Webhook 通知を送信しました",
      "webhookTestFailed": "テスト Webhook 通知の送信に失敗しました"
    },
    "gdpr": {
      "title": "プライバシーとデータ管理（GDPR）",
      "description": "アカウントデータの JSON コピーをダウンロードするか、アカウントを完全に削除できます。",
      "exportTitle": "アカウントデータをエクスポート",
      "exportDescription": "プロフィール、請求情報、連携 ID、マスク済み API キー情報、注文履歴、チーム所属を含む JSON ファイルをダウンロードします（パスワードや秘密鍵は含まれません）。",
      "exportButton": "データをエクスポート（JSON）",
      "exporting": "エクスポート中...",
      "exportSuccess": "アカウントデータをダウンロードしました",
      "deleteTitle": "アカウントを削除",
      "deleteDescription": "アカウントを永久に無効化し、すべての API キーの失効と保存済み決済手段の解除を行います。この操作は取り消せません。",
      "deleteButton": "アカウントを削除",
      "deleteModalTitle": "アカウントを完全に削除",
      "deleteWarning": "すべての API キーが即時失効し、オートチャージ用カードが解除され、アカウントは永久に利用できなくなります。",
      "confirmEmailLabel": "確認のためアカウントのメールアドレスを入力してください",
      "confirmEmailPlaceholder": "登録メールアドレスを入力",
      "passwordLabel": "現在のパスワード（OAuth 専用アカウントは省略可）",
      "passwordPlaceholder": "現在のパスワードを入力",
      "confirmDeleteButton": "アカウント削除を確定",
      "deleting": "削除中...",
      "deleteSuccess": "アカウントを削除しました",
      "adminForbidden": "管理者アカウントはセルフ削除できません。",
      "teamOwnershipActive": "他のメンバーが参加している所有チームを削除または移譲してからアカウントを削除してください。",
      "emailMismatch": "入力されたメールアドレスが一致しません。"
    },
    "trialCredit": {
      "claimableTitle": "無料トライアルクレジットを受け取れます",
      "claimableDescription": "下記から {providers} を連携すると、最大 ${amount} USD の無料トライアルクレジットが自動付与されます。",
      "claimedBadge": "トライアル付与済み",
      "claimedDescription": "このアカウントでは合計 ${amount} USD のトライアルクレジットを受け取り済みです。",
      "allowedGroupsHint": "トライアルクレジットは指定グループのみで利用可能です：{groups}。"
    }
  },
  "teams": {
    "title": "チームワークスペース",
    "subtitle": "1 つの USD 残高プールをチーム全体で共有し、メンバー別の利用上限と利用状況を可視化します。",
    "createTeam": "チームを作成",
    "createModalTitle": "チームワークスペースを作成",
    "createSuccess": "チームを作成しました",
    "teamName": "チーム名",
    "teamNamePlaceholder": "例：Acme AI Engineering",
    "monthlyBudget": "チーム月間予算（USD）",
    "monthlyBudgetHint": "任意のチーム月間予算目標（0 = 無制限）。",
    "unlimited": "無制限",
    "sharedBalance": "共有残高プール",
    "membersCount": "{count} 名",
    "empty": {
      "title": "共有 USD 残高プールでチーム開発",
      "description": "軽量なチームワークスペースを作成すると、共通残高からメンバー別の利用上限付き API キーを発行し、利用量とコスト削減を追跡できます。",
      "featurePool": "オーナー残高から直接課金される共有 USD 残高プール",
      "featureCaps": "各メンバーの USD 上限をチーム API キーごとに自動適用",
      "featureUsage": "メンバー別のリクエスト数、トークン数、請求額、公式比の節約額を表示",
      "cta": "最初のチームを作成"
    },
    "roles": {
      "owner": "オーナー",
      "admin": "管理者",
      "member": "メンバー"
    },
    "tabs": {
      "members": "メンバーと招待",
      "keys": "チーム API キー",
      "usage": "利用状況と節約額"
    },
    "settings": {
      "button": "チーム設定",
      "title": "チーム設定",
      "saveSuccess": "チーム設定を更新しました",
      "dangerTitle": "危険ゾーン",
      "dangerDesc": "チームを削除すると、すべてのチーム API キーと保留中の招待が即時失効します。過去の利用履歴は保持されます。",
      "deleteButton": "チームを削除",
      "deleteConfirm": "「{name}」を削除しますか？すべてのチーム API キーが直ちに無効化されます。",
      "deleteSuccess": "チームを削除しました"
    },
    "members": {
      "title": "チームメンバー",
      "member": "メンバー",
      "role": "ロール",
      "budgetLimit": "利用上限（USD）",
      "joinedAt": "参加日",
      "actions": "操作",
      "editBudget": "メンバー編集",
      "updateSuccess": "メンバー設定を更新しました",
      "remove": "削除",
      "removeConfirm": "{name} をチームから削除しますか？該当メンバーのチーム API キーは失効します。",
      "removeSuccess": "メンバーを削除しました",
      "leave": "チームを退出",
      "leaveConfirm": "「{name}」を退出しますか？このチーム用の API キーは失効します。",
      "leaveSuccess": "チームを退出しました",
      "you": "あなた"
    },
    "invites": {
      "title": "メンバーを招待",
      "email": "招待先メール",
      "emailPlaceholder": "teammate{'@'}company.com",
      "role": "ロール",
      "budgetLimit": "メンバー利用上限（USD）",
      "budgetLimitHint": "0 = チーム残高内で無制限",
      "send": "招待リンクを作成",
      "createdSuccess": "招待を作成しました。リンクをコピーして共有してください",
      "pendingTitle": "保留中の招待",
      "empty": "保留中の招待はありません。",
      "expiresAt": "有効期限: {date}",
      "copyLink": "招待リンクをコピー",
      "linkCopied": "招待リンクをコピーしました",
      "revoke": "取り消す",
      "revokedSuccess": "招待を取り消しました"
    },
    "keys": {
      "title": "チーム API キー",
      "description": "チーム API キーは共有残高から課金され、各メンバーの USD 上限を厳格に適用します。",
      "create": "チームキーを作成",
      "createModalTitle": "チーム API キーを作成",
      "name": "キー名",
      "namePlaceholder": "例：Claude Code - Frontend",
      "group": "モデルグループ",
      "groupPlaceholder": "モデルグループを選択（任意）",
      "member": "割り当てメンバー",
      "quota": "キー利用上限（USD）",
      "quotaHint": "0 = 無制限（メンバーの利用上限以内）。",
      "quotaExceedsMemberCap": "キー上限はメンバーの予算上限（${limit}）を超えられません。",
      "keyColumn": "API キー",
      "ownerColumn": "メンバー",
      "spendColumn": "使用額 / 上限",
      "statusColumn": "ステータス",
      "empty": "チーム API キーはまだありません。",
      "copyKey": "キーをコピー",
      "copied": "コピーしました",
      "revoke": "無効化",
      "revokeConfirm": "チームキー「{name}」を無効化しますか？このキーでのリクエストは即座に失敗します。",
      "createdSuccess": "チーム API キーを作成しました",
      "revokedSuccess": "チーム API キーを無効化しました"
    },
    "usage": {
      "title": "メンバー別の利用状況と節約額",
      "description": "各メンバーの API 支出、トークン消費、公式価格比の節約額を確認できます。",
      "member": "メンバー",
      "requests": "リクエスト数",
      "tokens": "トークン数",
      "billedCost": "請求額",
      "savedCost": "公式比の節約額",
      "budgetUsage": "予算消化率",
      "empty": "チームの利用履歴はまだありません。",
      "totalBilled": "合計請求額",
      "totalSaved": "合計節約額",
      "totalRequests": "合計リクエスト数"
    },
    "invitePage": {
      "title": "チームへの招待",
      "subtitle": "以下のワークスペース詳細を確認し、招待を承諾して参加してください。",
      "invitedTo": "招待先ワークスペース",
      "roleLabel": "割り当てロール",
      "budgetLabel": "利用上限",
      "inviterLabel": "招待者",
      "invitedEmailLabel": "招待メール",
      "expiresLabel": "有効期限",
      "acceptButton": "承諾してチームに参加",
      "accepting": "参加処理中...",
      "acceptSuccess": "{name} へようこそ！",
      "goToTeams": "チームへ移動",
      "invalidTitle": "招待は無効です",
      "wrongEmailHint": "招待が送信されたメールアドレスでログインしているかご確認ください。",
      "statusExpired": "この招待リンクは期限切れです。",
      "statusRevoked": "この招待は取り消されました。",
      "statusAccepted": "この招待はすでに承諾されています。"
    }
  },
  "admin": {
    "accounts": {
      "deepSeekTemperatureCompat": "DeepSeek の temperature 互換（Bailian プロキシ）",
      "deepSeekTemperatureCompatHint": "Bailian へ転送するプロキシでのみ有効にしてください。DeepSeek リクエストで 0 未満は 0、2 以上は 1.99 に補正されます。オフのままにすると temperature をそのまま転送します。"
    },
    "groups": {
      "translationSettings": {
        "title": "翻訳エンジン設定",
        "description": "グループ・ブログ・ドキュメントで共有される翻訳プロバイダー（Bilibili Index-Translate または OpenAI 互換 API）を選択します。"
      },
      "batchTranslate": {
        "button": "一括翻訳",
        "title": "グループの一括自動翻訳",
        "description": "設定済みの翻訳プロバイダーを使用して、すべてのグループの未翻訳の名称と説明を自動で補完します。",
        "targetLocales": "対象言語",
        "selectAll": "すべて選択",
        "clearSelection": "クリア",
        "overwriteLabel": "既存の翻訳を上書きする",
        "overwriteHint": "デフォルトではオフになっており、既存の翻訳を保持したまま未入力の言語のみを補完します。",
        "start": "一括翻訳を開始",
        "running": "翻訳中...",
        "progressCurrent": "「{name}」を翻訳中 ({current}/{total})...",
        "summaryTitle": "一括翻訳の結果",
        "summaryTotal": "{total} 件のグループを処理",
        "statTranslated": "翻訳済み",
        "statSkipped": "スキップ",
        "statFailed": "失敗",
        "errorsTitle": "失敗したグループ",
        "completedSuccess": "一括翻訳が完了しました：{translated} 件翻訳、{skipped} 件スキップ。",
        "completedWithErrors": "一括翻訳が完了しました（エラーあり）：{translated} 件翻訳、{skipped} 件スキップ、{failed} 件失敗。",
        "failed": "一括翻訳に失敗しました。翻訳設定を確認して再試行してください。"
      },
      "limitHours": "{hours}時間",
      "subscription": {
        "windowHours": "ローリングバースト枠（時間）",
        "windowHoursHint": "0 で無効化。例：5時間にすると、5時間ごとのローリング上限を適用します（0〜168時間）。",
        "windowOff": "オフ",
        "windowHoursOption": "{hours}時間",
        "windowHoursInvalid": "ローリングウィンドウの時間数は 0〜168 の整数で入力してください",
        "windowLimit": "ローリング枠の上限（USD）",
        "windowLimitHint": "{hours}時間のローリング枠内で許可される最大利用額です。空欄の場合は無制限になります。",
        "allowBalanceOverflow": "追加利用を許可（残高オーバーフロー）",
        "allowBalanceOverflowHint": "サブスクリプションの上限に達した際、追加利用を有効にしたユーザーは HTTP 429 を返さず自動的にプリペイド残高から課金して継続できます。",
        "extraUsageBadge": "追加利用対応"
      },
      "explicitPricing": {
        "deepseekToolsTitle": "DeepSeek ツール料金設定",
        "deepseekToolsHint": "Search・Fetch・OCR・TTS・ASR の各ツールエンドポイントに適用されます。空欄は公式基準価格、0 は無料になります。Fetch が空欄の場合は Search の基準価格を引き継ぎます。既定ではグループ／ユーザーの実効倍率（ピーク倍率を除く）を適用し、独立ツール倍率も有効化できます。",
        "deepseekToolsEnableHint": "このグループで有効にする DeepSeek 独立ツールエンドポイントを選択します。無効にしたツールはモデルプラザに表示されず、/v1/tools/* の呼び出しは拒否されます。",
        "deepseekToolsSelectAll": "すべて選択",
        "deepseekToolsDisableAll": "すべて無効化",
        "deepseekToolsAllDisabledNotice": "このグループではすべての DeepSeek 独立ツールが無効です。モデルプラザに表示されず、/v1/tools/* リクエストは 403 を返します。",
        "deepseekToolPreviewDisabled": "無効",
        "toolRateIndependent": "ツール独立倍率を使用",
        "toolRateMultiplier": "ツール独立倍率",
        "deepseekSearchPricePer1k": "Search 基準価格（1,000 回あたり）",
        "deepseekSearchPricePlaceholder": "既定 5",
        "deepseekFetchPricePer1k": "Fetch 基準価格（1,000 回あたり）",
        "deepseekFetchPricePlaceholder": "既定は Search を継承（未設定時は 5）",
        "ocrPricePer1kPages": "OCR 基準価格（1,000 ページあたり）",
        "ocrPricePlaceholder": "既定 1.5",
        "deepseekTtsPerMillionChars": "TTS 基準価格（100 万文字あたり）",
        "deepseekTtsPlaceholder": "既定 300（1 万文字あたり 3）",
        "deepseekAsrPerHour": "ASR 基準価格（1 時間あたり）",
        "deepseekAsrPlaceholder": "既定 0.78",
        "deepseekToolPreviewTitle": "現在倍率の実効単価プレビュー（{multiplier}x）",
        "deepseekToolPreviewFree": "無料",
        "deepseekToolPreviewInherited": "Search 継承",
        "deepseekToolPreviewDefault": "既定",
        "invalidDeepseekToolPrice": "DeepSeek ツール価格およびツール独立倍率は 0 以上の数値を入力してください。空欄で既定値になります。",
        "searchProviderBaseUrl": "検索／取得専用ベース URL",
        "searchProviderBaseUrlPlaceholder": "空欄時はモデルアカウントの base_url を使用",
        "searchProviderApiKey": "検索／取得専用 API キー",
        "searchProviderApiKeyPlaceholder": "空欄時は変更しません（保存済みキーは再表示されません）",
        "searchProviderApiKeyConfigured": "キーが設定済みです。空欄のままにすると維持されます。",
        "searchProviderApiKeyClear": "保存済みの検索キーをクリア"
      }
    },
    "subscriptions": {
      "window": "ローリング枠",
      "windowHoursLabel": "{hours}h",
      "resetQuotaSelectWindows": "'{user}' のリセット対象クォータ枠を選択してください：",
      "resetRollingWindow": "ローリング枠をリセット",
      "resetRollingWindowHours": "ローリング枠をリセット（{hours}時間）",
      "resetQuotaSelectAtLeastOne": "リセットするクォータ枠を少なくとも1つ選択してください",
      "resetQuotaHint": "選択した枠の利用額は 0 にリセットされ、タイマーが再開されます。",
      "extraUsageOn": "追加利用：オン",
      "extraUsageOff": "追加利用：オフ",
      "autoRenewWaffo": "自動更新：Waffo",
      "autoRenewWaffoPastDue": "Waffo：支払い遅延",
      "autoRenewWaffoCanceling": "Waffo：期間末で解約",
      "autoRenewWaffoCanceled": "Waffo：解約済み",
      "autoRenewWallet": "自動更新：残高/カード",
      "autoRenewFailed": "更新失敗（{count}回）"
    },
    "channels": {
      "form": {
        "defaultPrices": "デフォルト料金（該当区間がない場合に適用）"
      }
    },
    "settings": {
      "emailProvider": {
        "label": "メールプロバイダー",
        "smtp": "SMTP",
        "resend": "Resend (HTTP API)",
        "smtpHint": "標準の SMTP サーバー経由でメールを送信します。",
        "resendHint": "SMTP ポートを開放せずに Resend の HTTP API 経由でメールを送信します。"
      },
      "resend": {
        "title": "Resend 設定",
        "description": "トランザクションメール配信のための Resend HTTP API を設定します",
        "apiKey": "Resend API キー",
        "apiKeyPlaceholder": "re_xxxxxxxxx",
        "apiKeyConfiguredPlaceholder": "設定済み（変更しない場合は空欄）",
        "apiKeyHint": "Resend ダッシュボードで API キーを作成してください：",
        "apiKeyConfiguredHint": "API キーは設定済みです。現在の値を維持する場合は空欄のままにしてください。管理先：",
        "apiKeysLink": "Resend API Keys",
        "fromEmail": "送信元メールアドレス",
        "fromEmailPlaceholder": "noreply{'@'}mail.yourdomain.com",
        "fromEmailHint": "認証済みドメインのアドレス（例：noreply{'@'}mail.yourdomain.com）、またはサンドボックステスト用の onboarding{'@'}resend.dev を使用してください。",
        "fromName": "送信元名",
        "fromNamePlaceholder": "Sub2API",
        "fromNameHint": "任意。受信者に表示される送信者名です。",
        "replyTo": "返信先メールアドレス（Reply-To）",
        "replyToPlaceholder": "support{'@'}yourdomain.com",
        "replyToHint": "任意。システムメールへの返信を受け取るメールアドレスです。",
        "connectionSuccess": "Resend API 接続を確認しました",
        "failedToTest": "Resend API 接続の確認に失敗しました",
        "broadcastSectionTitle": "ブロードキャストとサブドメイン分離（任意）",
        "broadcastSectionDescription": "一斉配信用に専用のサブドメイン（例：news{'@'}news.yourdomain.com）を使用することで、配信停止やバウンスが認証コード・パスワードリセットなどのトランザクションメール到達率に影響するのを防げます。空欄の場合は上記の送信元メールアドレスを再利用します。",
        "openBroadcastsLink": "メール一斉配信を開く",
        "broadcastFromEmail": "配信用送信元メールアドレス",
        "broadcastFromEmailPlaceholder": "news{'@'}news.yourdomain.com",
        "broadcastFromEmailHint": "任意の専用サブドメインアドレス（例：news{'@'}news.yourdomain.com）。空欄の場合は上記の送信元メールにフォールバックします。",
        "broadcastFromName": "配信用送信元名",
        "broadcastFromNamePlaceholder": "Sub2API お知らせ",
        "broadcastFromNameHint": "任意の配信用表示名。空欄の場合は送信元名またはサイト名を使用します。",
        "broadcastReplyTo": "配信用返信先（Reply-To）",
        "broadcastReplyToPlaceholder": "hello{'@'}yourdomain.com",
        "broadcastReplyToHint": "任意の配信メール向け返信先アドレス。空欄の場合は上記の返信先メールを使用します。"
      },
      "testEmail": {
        "descriptionResend": "Resend 経由でテストメールを送信し、API キーと送信元設定を確認します"
      },
      "payment": {
        "providerWaffo": "Waffo Pancake (MoR)",
        "field_taxCategory": "税務カテゴリ",
        "field_environment": "環境",
        "field_allowPromotionCodes": "プロモーションコードを許可",
        "field_webhookPublicKey": "Webhook 公開鍵",
        "field_waffoMerchantIdHint": "Waffo ダッシュボードで取得した Merchant ID（例: MER_xxx）。",
        "field_waffoStoreIdHint": "Waffo ダッシュボードで取得した Store ID（例: STO_xxx）。",
        "field_waffoPrivateKeyHint": "Waffo API リクエストの署名に使用するマーチャント RSA 秘密鍵（PEM または Base64 形式の PKCS#8 / PKCS#1）。編集時に空欄にすると保存済みの鍵を保持します。",
        "field_waffoProductIdHint": "任意の Waffo 商品 ID（例: PROD_xxx）。空欄にすると、デフォルトの動的価格商品を自動作成または再利用します。",
        "field_waffoTaxCategoryHint": "Waffo MoR のグローバル税金計算に使用される税務カテゴリ（デフォルト: saas）。",
        "field_waffoEnvironmentHint": "auto で API ベース URL に自動追従するか、prod / test を明示的に指定します。",
        "field_waffoAllowPromotionCodesHint": "ホスト型チェックアウト画面でプロモーションコードの入力を許可するかどうか（デフォルト: false）。",
        "field_waffoWebhookPublicKeyHint": "Webhook 署名検証用の任意の Waffo RSA 公開鍵（PEM または Base64）。空欄時は対象環境の組み込み公開鍵を使用します。",
        "field_waffoApiBaseHint": "Waffo Pancake API のベース URL。デフォルト: https://api.waffo.ai。",
        "waffoWebhookHint": "ホスト型チェックアウト完了後に注文を自動反映するため、以下の URL を Waffo ダッシュボードの Webhook エンドポイントとして設定してください:",
        "waffoGuideSummary": "Merchant of Record (MoR) 税務処理を備えた Waffo Pancake ホスト型チェックアウトでグローバル決済を受け付けます。",
        "waffoGuideStep1": "Waffo ダッシュボードから Merchant ID、Store ID、および RSA 秘密鍵を入力します。",
        "waffoGuideStep2": "以下の Webhook URL を Waffo ダッシュボードに登録します（必要に応じてカスタム Webhook 公開鍵も入力します）。",
        "waffoGuideStep3": "ホスト型チェックアウトのポップアップまたはリダイレクト方式を選択します。注文は検証済み Webhook 受信時に確定します。",
        "waffoGuideNote": "Waffo Pancake は Merchant of Record (MoR) として機能するため、自動 API 返金は無効です。返金は Waffo ダッシュボードから直接行ってください。",
        "waffoRefundDisabledNote": "Waffo Pancake (MoR) の返金は Waffo ダッシュボードで行う必要があるため、自動返金トグルは無効化されています。"
      }
    },
    "emailBroadcasts": {
      "title": "メール一斉配信",
      "description": "顧客セグメントを同期し、Resend Broadcasts を使って新モデル公開や製品アップデートのお知らせを配信します。",
      "actions": {
        "emailSettings": "メール設定",
        "openResendDashboard": "Resend ダッシュボードを開く",
        "refresh": "更新",
        "newBroadcast": "新規ブロードキャスト"
      },
      "status": {
        "fromLabel": "配信送信元",
        "replyToLabel": "返信先",
        "notConfigured": "未設定",
        "dedicatedDomainBadge": "専用配信ドメインを使用中",
        "subdomainTipBadge": "サブドメイン分離を推奨",
        "subdomainTipHint": "トランザクションメールと同じ送信元を使用しています。メール設定で専用サブドメイン（例：news{'@'}news.yourdomain.com）を設定すると到達率を保護できます。",
        "unsubscribedBadge": "{count} 件配信停止"
      },
      "alerts": {
        "notConfiguredTitle": "Resend API キーが未設定です",
        "notConfiguredDesc": "連絡先の同期やブロードキャスト送信を行う前に、メール設定で Resend API キーと認証済み送信元ドメインを設定してください。",
        "goToSettings": "メール設定へ移動",
        "fullAccessTitle": "Resend Full Access API キーが必要です",
        "fullAccessDesc": "Resend のブロードキャスト・セグメント・連絡先 API には Full Access 権限の API キーが必要です（送信専用キーでは利用できません）。Resend で作成してメール設定を更新してください。",
        "openResendApiKeys": "Resend API Keys を開く"
      },
      "tabs": {
        "broadcasts": "ブロードキャスト",
        "directBatch": "バッチ直接送信",
        "segmentsSync": "セグメントと顧客同期"
      },
      "table": {
        "name": "キャンペーン名",
        "subject": "件名",
        "segment": "セグメント",
        "status": "ステータス",
        "time": "予約 / 送信日時",
        "actions": "操作",
        "untitled": "無題のブロードキャスト",
        "sentAt": "送信済",
        "scheduledAt": "予約済",
        "createdAt": "作成日",
        "emptyTitle": "ブロードキャストはまだありません",
        "emptyDesc": "顧客セグメントを同期して、最初のメールブロードキャストを作成しましょう。",
        "viewDetail": "詳細",
        "sendNow": "今すぐ送信",
        "schedule": "予約送信",
        "delete": "削除"
      },
      "broadcastStatuses": {
        "draft": "下書き",
        "queued": "送信待ち",
        "sending": "送信中",
        "sent": "送信済み",
        "scheduled": "予約済み",
        "cancelled": "キャンセル済み"
      },
      "composer": {
        "title": "新規メールブロードキャスト",
        "starterTemplates": "クイックテンプレート",
        "templates": {
          "model_launch": "新モデル公開",
          "product_update": "製品アップデート",
          "promo_offer": "期間限定チャージ特典"
        },
        "nameLabel": "キャンペーン名",
        "namePlaceholder": "例：Q2 新モデル公開のお知らせ",
        "segmentLabel": "配信先セグメント",
        "segmentPlaceholder": "Resend セグメントを選択",
        "noSegmentsHint": "セグメントがまだありません。",
        "manageSegmentsLink": "セグメントを作成または同期する",
        "subjectLabel": "件名",
        "subjectPlaceholder": "メールの件名を入力",
        "previewTextLabel": "プレビューテキスト",
        "previewTextPlaceholder": "受信トレイに表示される短い要約（任意）",
        "senderOverridesToggle": "送信元の上書き設定（任意）",
        "fromEmailLabel": "送信元メールアドレス（上書き）",
        "fromNameLabel": "送信元名（上書き）",
        "replyToLabel": "返信先メールアドレス（上書き）",
        "htmlContentLabel": "HTML 本文",
        "htmlPlaceholder": "レスポンシブな HTML メール本文を貼り付けまたは入力...",
        "viewSplit": "分割",
        "viewHtml": "HTML",
        "viewPreview": "プレビュー",
        "mergeTagsLabel": "変数を挿入",
        "mergeTagFirstNameTitle": "フォールバック付きで受信者の名前を挿入",
        "mergeTagUnsubscribeTitle": "Resend ワンクリック配信停止 URL を挿入",
        "previewHeading": "サンドボックスライブプレビュー",
        "complianceNote": "すべてのブロードキャストに List-Unsubscribe ヘッダーとワンクリック配信停止フッターが自動で確保されます。",
        "testPreviewLabel": "テストプレビューを送信",
        "testPreviewPlaceholder": "admin{'@'}yourdomain.com",
        "sendTestPreview": "テスト送信",
        "sendingTest": "テスト送信中...",
        "scheduleAtLabel": "予約送信日時",
        "saveDraft": "下書き保存",
        "scheduleSend": "予約送信",
        "sendNow": "今すぐ送信",
        "saving": "保存中...",
        "sending": "送信中...",
        "validationRequired": "配信先セグメントを選択し、件名と HTML 本文を入力してください。",
        "validationTestEmail": "テストプレビュー用の有効なメールアドレスを入力してください。",
        "validationScheduleTime": "有効な予約日時を選択してください。"
      },
      "detail": {
        "title": "ブロードキャスト詳細",
        "from": "送信元",
        "replyTo": "返信先",
        "segment": "セグメント",
        "status": "ステータス",
        "subject": "件名",
        "previewText": "プレビューテキスト",
        "createdAt": "作成日時",
        "scheduledAt": "予約日時",
        "sentAt": "送信日時",
        "htmlPreview": "サンドボックス HTML プレビュー"
      },
      "confirmSend": {
        "title": "ブロードキャスト送信の確認",
        "message": "選択したセグメント内の購読中すべての連絡先へ直ちに送信キューへ登録します。",
        "segmentLabel": "配信先セグメント",
        "subjectLabel": "件名",
        "confirmButton": "確認して今すぐ送信"
      },
      "scheduleDialog": {
        "title": "下書きブロードキャストの予約送信",
        "message": "Resend がこの下書きを配信する日時を選択してください。",
        "datetimeLabel": "配信日時",
        "confirmButton": "予約送信を確定"
      },
      "confirmDeleteBroadcast": {
        "title": "ブロードキャストを削除",
        "message": "ブロードキャスト「{name}」を削除してもよろしいですか？この操作は取り消せません。"
      },
      "segments": {
        "title": "Resend セグメント",
        "description": "Resend アカウントに保存されている配信先セグメントを管理します。",
        "createPlaceholder": "新しいセグメント名（例：アクティブ開発者）",
        "createButton": "セグメント作成",
        "emptyTitle": "セグメントがまだありません",
        "emptyDesc": "ここで作成するか、右側の顧客同期フォームから同時に作成できます。",
        "copyId": "ID をコピー",
        "copiedId": "コピー済み",
        "createdAt": "作成日",
        "delete": "セグメントを削除",
        "confirmDeleteTitle": "セグメントを削除",
        "confirmDeleteMessage": "Resend からセグメント「{name}」を削除しますか？連絡先自体は残りますが、このセグメントとの紐付けは解除されます。"
      },
      "sync": {
        "title": "Sub2API 顧客をセグメントへ同期",
        "description": "条件に一致する Sub2API のアクティブユーザーを抽出し、Resend セグメントへ同期します。",
        "targetSegmentLabel": "同期先セグメント",
        "modeExisting": "既存セグメント",
        "modeCreateNew": "新規セグメント作成",
        "newSegmentNamePlaceholder": "例：課金ユーザー",
        "audienceFilterLabel": "対象フィルター",
        "filters": {
          "all_active": "すべてのアクティブユーザー",
          "positive_balance": "課金 / 残高ありユーザー",
          "group": "特定グループのユーザー",
          "recent_active": "最近アクティブなユーザー"
        },
        "groupLabel": "対象グループ",
        "groupPlaceholder": "グループを選択",
        "daysLabel": "直近アクティブ日数",
        "daysUnit": "日",
        "limitLabel": "最大同期件数",
        "limitHint": "1 回の同期における安全上限（1〜5,000 件）。",
        "previewButton": "一致ユーザーをプレビュー",
        "previewing": "プレビュー中...",
        "syncButton": "Resend セグメントへ同期",
        "syncing": "同期中...",
        "unsubscribeNote": "Resend 側で既に配信停止（Unsubscribed）となっている連絡先は厳格に維持され、再購読されることはありません。",
        "previewMatchedCount": "{count} 件の一致ユーザーが見つかりました",
        "previewSampleLabel": "一致メールのサンプル：",
        "freeTierWarning": "Resend 無料枠（{limit} 件）を超えています",
        "resultTitle": "同期結果サマリー — {segment}",
        "metrics": {
          "totalMatched": "総一致数",
          "created": "新規作成",
          "linkedExisting": "既存紐付け",
          "preservedUnsubscribed": "配信停止を維持",
          "skippedInvalid": "無効をスキップ",
          "failed": "失敗"
        },
        "errorsTitle": "一部の同期エラー（機密情報マスク済み）：",
        "validationTarget": "既存のセグメントを選択するか、新しいセグメント名を入力してください。",
        "validationGroup": "グループフィルターを使用する場合はグループを選択してください。",
        "statusRunning": "バックグラウンド同期中",
        "statusCompleted": "完了",
        "statusFailed": "失敗",
        "statusCancelled": "キャンセル済み",
        "progressLabel": "{processed} / {total} 件処理済み",
        "cancelButton": "同期をキャンセル",
        "cancelling": "キャンセル中...",
        "backgroundHint": "同期はサーバーのバックグラウンドで非同期実行されます。ページを再読み込みまたは閉じても処理は継続されます。"
      },
      "directBatch": {
        "bannerTitle": "Resend連絡先枠を消費しない — Resend Batch API で直接送信",
        "bannerDesc": "条件に一致する Sub2API ユーザーへ100件ずつ直接送信し、Resend 送信枠のみを使用します（1,000連絡先制限を回避）。すべてのメールに署名付き RFC 8058 ワンクリック配信停止リンクとヘッダーが自動付与されます。",
        "audienceTitle": "1. 対象オーディエンス",
        "audienceDesc": "データベースからアクティブユーザーを直接抽出します。配信停止済みアドレスは自動的に除外されます。",
        "limitLabel": "送信上限",
        "limitHint": "1回の安全上限（1〜50,000件）。",
        "previewButton": "対象人数をプレビュー",
        "previewing": "集計中...",
        "previewSummary": "対象 {eligible} 件 · {batches} バッチ（1バッチ最大 {batchSize} 件）",
        "previewSkippedUnsub": "配信停止 {count} 件を除外",
        "previewSkippedInvalid": "無効メール {count} 件を除外",
        "composerTitle": "2. メール作成とバッチ送信",
        "composerDesc": "受信者名と配信停止リンクの差し込みに対応しています。テスト送信で確認後にバッチ送信を開始してください。",
        "launchButton": "バッチ直接送信を開始",
        "launching": "開始中...",
        "validationRequired": "件名と HTML 本文を入力してください。",
        "confirmTitle": "バッチ直接送信の確認",
        "confirmMessage": "バックグラウンドジョブを開始し、Resend Batch API で対象ユーザーへ直接配信します（連絡先枠は消費しません）。",
        "confirmAudienceLabel": "オーディエンス条件",
        "confirmEstimatedLabel": "予定送信数",
        "confirmSubjectLabel": "件名",
        "confirmButton": "確認して送信開始",
        "progressTitle": "バッチ送信の進捗",
        "progressBatches": "バッチ {completed} / {total}",
        "backgroundHint": "送信はサーバー側で非同期実行されます。ページを更新・離脱しても中断されません。",
        "cancelButton": "送信を中止",
        "cancelling": "中止中...",
        "metrics": {
          "totalMatched": "送信対象",
          "sent": "送信済み",
          "failed": "失敗",
          "skippedUnsubscribed": "配信停止スキップ",
          "skippedInvalid": "無効スキップ",
          "batches": "完了バッチ"
        },
        "historyTitle": "最近のバッチ送信履歴",
        "historyEmpty": "このサーバーセッションのバッチ送信履歴はまだありません。",
        "historyColumns": {
          "campaign": "キャンペーン / 件名",
          "audience": "対象",
          "progress": "配信進捗",
          "status": "ステータス",
          "startedAt": "開始日時"
        },
        "statusRunning": "バックグラウンド送信中",
        "statusCompleted": "完了",
        "statusFailed": "失敗",
        "statusCancelled": "中止済み",
        "errorsTitle": "バッチエラー（マスク済み）："
      },
      "toasts": {
        "loadFailed": "Resend ブロードキャスト API の呼び出しに失敗しました",
        "broadcastCreatedDraft": "ブロードキャストを下書きとして保存しました",
        "broadcastSent": "ブロードキャストを送信キューに登録しました",
        "broadcastScheduled": "ブロードキャストを予約しました",
        "broadcastDeleted": "ブロードキャストを削除しました",
        "testSent": "{email} へテストプレビューを送信しました（ID: {id}）",
        "segmentCreated": "セグメント「{name}」を作成しました",
        "segmentDeleted": "セグメントを削除しました",
        "syncCompleted": "顧客同期が完了しました（新規 {created}、既存紐付け {linked}）",
        "syncStarted": "バックグラウンド連絡先同期を開始しました（対象 {total} 件）",
        "syncCancelled": "連絡先同期をキャンセルしました",
        "directBatchStarted": "バッチ送信を開始しました（{total}件・{batches}バッチ）",
        "directBatchCompleted": "バッチ送信が完了しました（成功 {sent}・失敗 {failed}）",
        "directBatchCancelled": "バッチ送信を中止しました",
        "directBatchEmpty": "条件に一致する有効な受信者がいません"
      }
    }
  },
  "keys": {
    "title": "APIキー"
  },
  "planOps": {
    "tags": {
      "recommended": "おすすめ",
      "popular": "人気",
      "new": "新着"
    }
  },
  "availableChannels": {
    "pricing": {
      "videoPrice": "動画料金",
      "unitPerSecond": "/ 秒"
    }
  },
  "payment": {
    "methods": {
      "bepusdt_local": "USDT オンチェーン決済",
      "waffo": "Waffo Pancake"
    },
    "qr": {
      "cryptoTitle": "USDT / USDC 決済",
      "cryptoHint": "暗号資産ウォレットで読み取るか、下のボタンから決済ページを開いてください",
      "renderFailed": "QR コードの生成に失敗しました",
      "openHere": "決済ページを開く"
    },
    "errors": {
      "USDT_NETWORK_REQUIRED": "注文を作成する前に USDT ネットワークを選択してください",
      "USDT_UNAVAILABLE": "このネットワークの組み込み USDT 決済は現在利用できません"
    },
    "planCard": {
      "windowLimit": "バースト枠",
      "extraUsageSupported": "追加利用対応",
      "waffoAutoRenew": "Waffo 自動更新"
    },
    "admin": {
      "windowLimit": "バースト枠",
      "extraUsage": "追加利用",
      "extraUsageSupported": "対応",
      "extraUsageDisabled": "無効",
      "waffoProductId": "Waffo サブスク商品 ID（任意）",
      "waffoProductIdPlaceholder": "PRD_...（空欄の場合は都度決済）",
      "waffoProductIdHint": "設定すると、Waffo 決済時にこの Waffo Pancake 定期課金商品を使用して毎期自動で更新課金されます。"
    }
  },
  "subscriptionProgress": {
    "windowShort": "{hours}h"
  },
  "userSubscriptions": {
    "rollingWindow": "ローリング枠（{hours}時間）",
    "extraUsageTitle": "追加利用（従量課金オーバーフロー）",
    "extraUsageDesc": "サブスクリプションの上限に達した場合、HTTP 429 を返さずにプリペイド残高から自動的に従量課金して継続利用します。",
    "extraUsageOn": "有効",
    "extraUsageOff": "オフ",
    "extraUsageEnabled": "追加利用を有効にしました — 上限超過時は残高から課金されます",
    "extraUsageDisabled": "追加利用を無効にしました",
    "extraUsageUpdateFailed": "追加利用設定の更新に失敗しました",
    "autoRenewTitle": "自動更新",
    "autoRenewOn": "有効",
    "autoRenewOff": "オフ",
    "autoRenewWalletDesc": "有効期限前にウォレット残高を優先して自動更新します。残高不足の場合は登録済みカードへの自動請求を試みます。",
    "autoRenewWaffoActive": "Waffo 自動更新",
    "autoRenewWaffoPastDue": "支払い遅延",
    "autoRenewWaffoCanceling": "期間終了時に解約",
    "autoRenewWaffoDesc": "このサブスクリプションは Waffo により自動課金されます。支払い方法の変更や解約は Waffo ポータルで行えます。",
    "manageInWaffoPortal": "Waffo ポータルで管理",
    "autoRenewPlanLabel": "更新プラン",
    "autoRenewEnabled": "自動更新を有効にしました",
    "autoRenewDisabled": "自動更新を無効にしました",
    "autoRenewUpdateFailed": "自動更新設定の更新に失敗しました",
    "waffoPortalOpenFailed": "Waffo ポータルを開けませんでした",
    "autoRenewLastError": "前回の自動更新エラー：{error}"
  },
  "usdt": {
    "network": "ネットワーク",
    "scan": "ウォレットで QR コードを読み取るか、アドレスをコピーしてください",
    "copy": "アドレスをコピー",
    "status": {
      "disabled": "無効",
      "healthy": "正常",
      "error": "異常"
    },
    "admin": {
      "confirm": "{count} ブロックの承認が必要です",
      "block": "確認済みブロック",
      "saved": "USDT 設定を保存しました",
      "error": "USDT 設定の読み込みまたは保存に失敗しました"
    },
    "local": {
      "title": "組み込み BEpusdt 決済",
      "intro": "固定アドレスで残高チャージおよびサブスクリプションの USDT を受け取ります。外部レジ、署名用秘密鍵、シードフレーズは不要です。",
      "key": "ノード認証情報を暗号化するため、すべてのノードに同一かつ永続的な TOTP_ENCRYPTION_KEY を設定してください。",
      "watching": "{count} 件の注文を確認中",
      "enable": "新規注文を受け付ける",
      "contract": "トークンコントラクト",
      "solid": "確定済み（Solidified）ブロック内の成功送金のみを受け付けます",
      "receive": "専用受取アドレス",
      "keep": "暗号化エンドポイント保存済み。変更しない場合は空欄にしてください。",
      "tronKey": "任意。エンドポイント変更時は再入力が必要です。",
      "hint": "ネットワークごとに 1 つずつ保存してください。無効化しても処理中の注文は引き続き監視されます。アドレスは全確認完了後に変更できます。イベント照会に対応したメインネット API を指定してください。",
      "securityWarning": "ウォッチオンリーモード：公開受取アドレスのみを入力してください。秘密鍵・シードフレーズ・ニーモニックは絶対に貼り付けず、他の決済や自動スイープ用アドレスと兼用しないでください。",
      "approve": "メインネットの受取アドレスとノードの信頼性を確認し、このアドレスを他の決済や自動回収と兼用しないことに同意します。",
      "save": "ネットワーク設定を保存",
      "before": "1 USDT = $1。照合用に 0.01 USDT 未満の固有端数が加算されます（端数は残高に含まれません）。小数第 6 位まで送金できるウォレットをご利用ください。",
      "exact": "送金する正確な金額（照合用の端数を含む）",
      "copyAmount": "正確な金額をコピー",
      "instruction": "{network} 経由で USDT のみを送金してください。QR コードにはアドレスのみが含まれます。手数料を別途負担のうえ、上記金額を 1 回で正確に送金してください。分割送金や金額相違は自動反映できません。",
      "confirmed": "着金を確認しました。注文を処理中です。重複送金しないでください。",
      "review": "注文の反映に失敗しました。重複送金せず、注文番号とトランザクションハッシュを添えてサポートへご連絡ください。",
      "waiting": "オンチェーン着金を確認中です。送金後はキャンセルや再送金をしないでください。ページを閉じても確認は継続されます。",
      "expired": "今から送金しないでください。期限前にオンチェーン確定済みの送金は引き続き照合されます。「注文履歴」で結果をご確認ください。",
      "resume": "QR コードを表示",
      "unavailable": "この注文は終了しているか取得できません。送金前に「注文履歴」をご確認ください。",
      "errors": {
        "USDT_BAD_ADDRESS": "メインネットの受取アドレスとチェックサムを確認してください。",
        "USDT_PROBE_FAILED": "接続テストに失敗しました。メインネット設定、認証情報、イベント照会権限を確認してください。",
        "USDT_NODE_REQUIRED": "HTTPS エンドポイントと対応する API キーを入力してください。",
        "USDT_NODE_INVALID": "有効なメインネット HTTPS エンドポイントを入力してください。",
        "USDT_CONFIG_CHANGED": "設定が変更されました。更新してから再試行してください。",
        "USDT_IN_FLIGHT": "旧アドレスの注文確認がすべて完了するまでお待ちください。",
        "USDT_ADDRESS_CONFLICT": "直接入金ウォレットとは別の専用アドレスを指定してください。",
        "USDT_KEY_REQUIRED": "永続的な TOTP_ENCRYPTION_KEY を設定してください。",
        "USDT_NETWORK_REQUIRED": "注文を作成する前に USDT ネットワークを選択してください。",
        "USDT_UNAVAILABLE": "このネットワークの組み込み USDT 決済は現在利用できません。"
      }
    }
  },
  festival
}
