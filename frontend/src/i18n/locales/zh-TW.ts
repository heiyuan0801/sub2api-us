// Public-facing Traditional Chinese (Taiwan). Untranslated admin screens fall back to English.
import festival from './festival/zh-TW'

export default {
  "publicSite": {
    "nav": {
      "homeLabel": "{siteName} 首頁",
      "mainNavigation": "主導覽",
      "console": "控制台",
      "models": "模型廣場",
      "subscriptions": "訂閱方案",
      "quickStart": "快速開始",
      "helpCenter": "說明中心",
      "apiDocs": "API 文件",
      "enterConsole": "進入控制台",
      "login": "登入",
      "register": "註冊",
      "lightMode": "切換為淺色模式",
      "darkMode": "切換為深色模式",
      "openNavigation": "開啟導覽",
      "closeNavigation": "收起導覽",
      "switchLanguage": "切換語言：{language}"
    },
    "footer": {
      "subtitle": "連接多種 AI 模型，為開發者和團隊提供統一的 API 串接、金鑰管理與用量記錄。",
      "help": "說明",
      "platform": "平台",
      "agreements": "條款與政策",
      "contact": "聯絡我們",
      "usage": "用量查詢",
      "copyright": "© {year} {siteName}. 保留所有權利。",
      "notice": "請遵守當地法律及平台服務條款，負責任地使用 AI 服務。"
    },
    "auth": {
      "thirdPartyTitle": "使用第三方帳戶",
      "thirdPartyHint": "透過服務提供商安全授權",
      "welcomeDescription": "一個帳戶，連接你的 AI 工作空間。管理金鑰、查看用量，輕鬆串接多種模型。",
      "recoveryTitle": "重新連接你的帳戶",
      "recoveryDescription": "透過已綁定的電子郵件驗證身分，設定新密碼後即可重新登入。",
      "passwordTab": "帳號密碼",
      "passkeyTab": "通行金鑰",
      "loginMethod": "選擇登入方式",
      "passkeyDescription": "使用已綁定的通行金鑰，透過指紋、臉部辨識或裝置螢幕鎖定驗證登入。",
      "registrationClosed": "註冊已關閉",
      "securityHint": "請妥善保管你的帳戶和登入憑證",
      "loginEyebrow": "登入帳戶",
      "registerEyebrow": "註冊帳戶",
      "recoveryEyebrow": "重設密碼",
      "or": "或",
      "hidePassword": "隱藏密碼",
      "showPassword": "顯示密碼",
      "loginHeading": "登入您的帳戶",
      "loginSocialSubtitle": "選擇一個社交帳號，或者繼續使用電子郵件和密碼。",
      "loginEmailSubtitle": "使用您的電子郵件和密碼登入。",
      "loginSubmit": "登入",
      "registerHeading": "建立您的帳戶",
      "registerSocialSubtitle": "選擇一個社交帳號，或者透過電子郵件註冊。",
      "registerEmailSubtitle": "透過電子郵件建立您的帳戶。",
      "registerOAuthOnlySubtitle": "請使用已啟用的第三方登入方式註冊帳號。",
      "registerOAuthOnlyNotice": "目前已開啟僅允許第三方登入註冊，請點擊第三方帳號按鈕建立帳戶。",
      "registerOAuthOnlyNoProviders": "目前已開啟僅允許第三方登入註冊，但暫未啟用任何第三方登入方式，請聯絡管理員。",
      "registerSubmit": "建立帳戶",
      "forgotHeading": "找回密碼",
      "forgotSubtitle": "請使用已綁定的電子郵件進行密碼找回",
      "forgotSubmit": "傳送重設郵件"
    },
    "market": {
      "home": "首頁",
      "heading": "模型市場",
      "homeTitle": "海量模型，統一串接",
      "explore": "探索模型市場",
      "featured": "精選模型",
      "featuredDescription": "按群組對比模型與計費，找到適合業務的選擇。",
      "overview": "模型與廠商",
      "overviewDescription": "瀏覽本站已上架模型的廠商分布。",
      "availableModels": "可用模型",
      "providers": "模型廠商",
      "groups": "可用群組",
      "search": "搜尋模型名稱、廠商或群組",
      "type": "計費類型",
      "allTypes": "全部類型",
      "text": "Token",
      "images": "圖片",
      "video": "影片",
      "sort": "排序方式",
      "defaultSort": "群組倍率",
      "latest": "最新上架",
      "byName": "模型名稱",
      "byInputPrice": "輸入價格由低到高",
      "byOutputPrice": "輸出價格由低到高",
      "bySavings": "節省比例由高到低",
      "input": "標準輸入價",
      "output": "標準輸出價",
      "cache": "快取讀取價",
      "billing": "計費方式",
      "details": "查看詳情",
      "priceNote": "卡片展示所列群組的標準時段基礎價格。開啟詳情可查看其他符合條件的群組及完整計費規則。",
      "offerCount": "{count} 筆群組報價",
      "comparisonPriceNote": "表中為標準時段價格，選取模型可查看完整計費規則。",
      "unitPrice": "單價",
      "originalPrice": "原價",
      "discountedPrice": "優惠價",
      "appliedPrice": "實付價",
      "scrollPrices": "橫向滑動查看所有報價"
    },
    "modelDetail": {
      "provider": "廠商",
      "availableGroups": "可用群組",
      "apiDescription": "複製模型 ID 與 API 端點，串接你的用戶端。",
      "overviewTitle": "模型概覽",
      "overviewIntro": "選擇群組，查看對應價格與計費規則。",
      "pricingSummary": "基礎價格",
      "pricingSummaryHint": "展示目前群組標準時段的基礎價格，完整計費規則見下方。",
      "fullPricing": "完整計費規則",
      "pricingUnavailable": "暫無定價",
      "perMillionTokens": "/ 百萬 Token",
      "requestUnitPrice": "單次價格",
      "groupInformation": "群組說明",
      "overview": "概覽",
      "performance": "效能",
      "api": "API",
      "apiBase": "API 基礎網址",
      "modelId": "模型 ID",
      "dynamicBilling": "動態計費",
      "copy": "複製 {item}"
    },
    "modelPage": {
      "breadcrumbLabel": "麵包屑導覽",
      "breadcrumbPricing": "AI 模型定價",
      "heading": "{model} API 定價與閘道接入",
      "saveVsOfficial": "比官方省 {percent}%",
      "seoTitle": "{model} API 定價",
      "seoTitleWithSavings": "{model} API 定價 — 比官方省 {percent}%",
      "seoDescription": "透過統一 API 閘道串接 {model}（{provider}），享有透明的每百萬 Token 計費、即時延遲監控與快速金鑰管理。",
      "seoDescriptionWithPrice": "透過統一 API 閘道呼叫 {model}（{provider}），輸入低至 {input}/1M、輸出低至 {output}/1M Token，提供即時 TTFT/TPS 指標與零資料留存。",
      "seoDescriptionWithSavings": "呼叫 {model}（{provider}）比官方省 {percent}% — 輸入低至 {input}/1M、輸出低至 {output}/1M Token，統一閘道直連。",
      "subtitle": "比較 {model}（{provider}）官方價與優惠價、可用群組倍率、即時效能監控與即用型 API 串接設定。",
      "ctaPlayground": "在 Playground 試用",
      "ctaGetKey": "取得 API 金鑰",
      "ctaQuickstart": "快速上手指南",
      "pricingSectionTitle": "價格與群組報價",
      "offersTableTitle": "所有可用群組報價",
      "offersTableHint": "比較所有提供 {model} 的路由群組實際生效費率。",
      "performanceSectionTitle": "即時效能與可用率",
      "apiSectionTitle": "快速 API 設定",
      "apiSectionSubtitle": "直接將閘道基礎網址與模型 ID 填入 OpenAI SDK、Anthropic SDK、Claude Code、Codex CLI 或 Cursor。",
      "curlExampleLabel": "cURL 範例",
      "copyCurl": "複製 cURL",
      "relatedTitle": "相關 AI 模型",
      "relatedSubtitle": "比較 {siteName} 上其他模型的定價與即時效能。",
      "notFoundTitle": "找不到此模型",
      "notFoundDescription": "在公開模型目錄中找不到「{model}」，此模型可能已更名、下架或需要登入後檢視。",
      "backToCatalog": "瀏覽全部 AI 模型",
      "backToHome": "返回首頁",
      "loadErrorTitle": "無法載入模型定價",
      "loadErrorDescription": "目前無法連線至模型目錄，請稍後再試。",
      "pageLink": "定價詳情頁",
      "openDedicatedPage": "開啟 {model} 專屬定價頁面"
    },
    "performance": {
      "range": "時間範圍",
      "ranges": {
        "24h": "最近 24 小時",
        "7d": "最近 7 天",
        "30d": "最近 30 天"
      },
      "autoRefresh": "自動重新整理",
      "refresh": "立即重新整理",
      "updatedAt": "更新於 {time}",
      "allGroups": "全部群組",
      "group": "群組",
      "tps": "TPS",
      "tpsHint": "每秒輸出 Token 數",
      "averageLatency": "平均延遲",
      "latencyHint": "從發起請求到回應完成",
      "successRate": "成功率",
      "successRateHint": "按時間範圍和群組統計",
      "averageTtft": "平均首 Token 延遲",
      "groupTitle": "各群組效能",
      "groupDescription": "平均延遲、TTFT、TPS 和成功率",
      "latencyTitle": "延遲趨勢（{range}）",
      "latencyDescription": "平均首 Token 延遲",
      "availabilityTitle": "可用率（{range}）",
      "availabilityDescription": "成功率排除監控設定中的忽略項，統計包含目前尚未結束的時段。",
      "incidents": "{count} 個異常時段",
      "failures": "{count} 次請求失敗",
      "abnormal": "異常時段",
      "noData": "暫無資料",
      "loading": "正在載入效能資料…",
      "loadError": "效能資料載入失敗",
      "retry": "重試"
    },
    "models": {
      "filter": "篩選",
      "searchLabel": "搜尋模型",
      "searchPlaceholder": "搜尋模型...",
      "title": "模型廣場",
      "subtitle": "發現、比較並選擇適合您的 AI 模型",
      "priceDescription": "價格說明",
      "allProviders": "全部廠商",
      "modelCount": "{count} 個模型",
      "groupCount": "{count} 個群組",
      "exportCsv": "匯出 CSV",
      "exportCsvLabel": "匯出目前模型的 CSV",
      "rate": "倍率",
      "viewMode": "模型展示方式",
      "cardView": "卡片檢視",
      "tableView": "表格檢視",
      "clearFilters": "清除篩選",
      "copyName": "複製模型名稱",
      "copyNameLabel": "複製 {model} 的模型名稱",
      "priceDetails": "查看價格詳情",
      "priceDetailsLabel": "查看 {model} 的價格詳情",
      "mediaPriceLabel": "標準時段單價",
      "tokenPriceLabel": "標準時段每百萬 token 輸入、輸出單價",
      "tieredPricing": "階梯定價",
      "timePricing": "分時定價",
      "subscription": "訂閱",
      "exclusive": "專屬",
      "priceNote": "卡片展示標準時段基礎價格，點選模型可查看快取、階梯與分時定價詳情。",
      "filterModels": "篩選模型",
      "closeFilters": "關閉篩選",
      "provider": "廠商",
      "group": "群組",
      "allGroups": "全部群組",
      "baseContextPrice": "此群組使用基礎上下文單價。",
      "allRates": "全部倍率",
      "resetFilters": "重設篩選",
      "showModels": "查看 {count} 個模型",
      "modelDetails": "模型詳情",
      "closeDetails": "關閉模型詳情",
      "imageBilling": "按圖計費",
      "videoBilling": "影片計費",
      "requestBilling": "按次計費",
      "tokenBilling": "按量計費",
      "inputLabel": "輸入 ",
      "outputLabel": "輸出 ",
      "csv": {
        "provider": "廠商",
        "model": "模型",
        "group": "群組",
        "billingMode": "計費模式",
        "effectiveRate": "生效倍率",
        "inputPrice": "渠道輸入價 USD/token",
        "outputPrice": "渠道輸出價 USD/token",
        "cacheWritePrice": "渠道快取寫入價 USD/token",
        "cacheReadPrice": "渠道快取讀取價 USD/token",
        "requestPrice": "渠道單次價 USD",
        "pricing": "渠道完整定價 JSON",
        "longContextBasis": "長上下文計價基準",
        "timePricing": "分時定價 JSON",
        "peakPricing": "高峰定價 JSON",
        "officialPricing": "官方參考價 JSON"
      }
    },
    "subscriptionPlans": {
      "documentTitle": "訂閱定價",
      "eyebrow": "訂閱方案",
      "heading": "訂閱方案與包含模型",
      "subtitle": "選擇適合你的包月或滾動額度 AI API 訂閱方案，直覺檢視每個方案包含的模型清單與折後扣費單價。",
      "plansCountBadge": "{count} 個方案",
      "modelsCountBadge": "{count} 個模型",
      "browsePaygCta": "檢視按量模型廣場",
      "manageSubscriptionsCta": "我的訂閱",
      "getStartedCta": "免費註冊開始",
      "loadErrorTitle": "無法載入訂閱方案",
      "loadErrorDescription": "請檢查網路連線後重試。",
      "retry": "重試",
      "emptyTitle": "暫未上架訂閱方案",
      "emptyDescription": "訂閱方案正在設定中，你現在可以直接前往模型廣場檢視所有按量計費模型與即時折扣價。",
      "disabledTitle": "訂閱功能暫未開啟",
      "disabledDescription": "平台目前提供按量計費模式，儲值餘額即可即時呼叫所有公開模型。",
      "offBadge": "省 {percent}%",
      "approxCny": "約 ¥{amount}",
      "validityDay": "{count} 天",
      "validityDays": "{count} 天",
      "validityWeek": "週",
      "validityMonth": "月",
      "validityYear": "年",
      "quotaHeading": "額度與倍率",
      "rollingWindowLabel": "滾動週期額度",
      "rollingWindowValue": "{limit} / {hours}小時",
      "dailyLimitLabel": "每日額度",
      "weeklyLimitLabel": "每週額度",
      "monthlyLimitLabel": "每月額度",
      "unlimitedQuota": "不限額",
      "deductionRateLabel": "群組倍率",
      "peakRateBadge": "高峰 ×{rate} ({start}–{end})",
      "extraUsageBadge": "支援超額餘額兜底",
      "autoRenewBadge": "支援自動續訂",
      "multiModelBadge": "多模型聚合",
      "includedModelsHeading": "包含模型（{count}）",
      "viewModelPricing": "檢視模型扣費",
      "moreModels": "+{count} 個更多",
      "modelsByGroupFallback": "包含目前訂閱群組路由下的所有可用模型。",
      "subscribeNowCta": "立即訂閱",
      "signUpToSubscribeCta": "註冊並訂閱",
      "contactToSubscribeCta": "聯絡支援",
      "matrixHeading": "方案包含模型與訂閱扣費單價",
      "matrixSubtitle": "每次 API 呼叫會依下方生效單價從訂閱額度扣減，可與官方參考價直接比較節省比例。",
      "allPlansTab": "全部方案",
      "searchPlaceholder": "搜尋模型、廠商或方案...",
      "searchLabel": "搜尋方案包含的模型",
      "allProviders": "全部廠商",
      "clearFilters": "重設篩選",
      "colModel": "模型",
      "colProvider": "廠商",
      "colPlans": "所屬方案",
      "colSubscriptionRate": "訂閱扣費單價",
      "colOfficialPrice": "官方參考價",
      "colSavings": "對比官方節省",
      "inputShort": "輸入",
      "outputShort": "輸出",
      "cacheShort": "快取",
      "perMillionUnit": "/ 1M",
      "saveBadge": "省 {percent}%",
      "noMatchingModelsTitle": "沒有符合條件的模型",
      "noMatchingModelsDesc": "請嘗試清空搜尋關鍵字或切換其他方案與廠商。",
      "matrixFootNote": "訂閱額度以美元核算，實際扣費結合方案群組倍率與模型專屬定價計算；官方參考價僅供對比參考。"
    }
  },
  "publicHome": {
    "documentTitle": "首頁",
    "siteSubtitle": "AI API 閘道平台",
    "announcement": {
      "newModel": "新模型",
      "label": "查看新模型 {model}",
      "unifiedApi": "統一介面",
      "simplifyDevelopment": "讓 AI 應用開發更簡單"
    },
    "hero": {
      "title": "只需一個 API",
      "subtitle": "連通全球最熱門的模型",
      "description": "統一串接主流 AI 模型，簡化繁瑣的介面設定，讓你專注於應用開發與創意實現。"
    },
    "actions": {
      "dashboard": "進入控制台",
      "getStarted": "立即開始",
      "documentation": "說明文件"
    },
    "getStarted": {
      "title": "開始串接 {siteName}",
      "description": "建立 API 金鑰後，即可在你的應用程式中呼叫所選模型。"
    },
    "services": {
      "eyebrow": "為開發者而建置",
      "title": "完善的服務體系",
      "description": "從模型串接到用量管理，為你的每一次創作提供支援",
      "unifiedApi": {
        "title": "統一 API 串接",
        "description": "透過統一閘道連接不同模型服務，使用熟悉的 API 格式，減少重複串接工作。"
      },
      "modelSelection": {
        "title": "多模型靈活選擇",
        "description": "按任務需求選用帳戶可用模型，為對話、程式設計和創作找到合適的能力。"
      },
      "usage": {
        "title": "用量一目瞭然",
        "description": "在控制台查看呼叫記錄、Token 消耗與費用明細，掌握每一次使用。"
      },
      "costs": {
        "title": "費用清晰可控",
        "description": "根據模型價格與實際用量管理支出，結合帳戶額度安排應用呼叫。"
      },
      "keys": {
        "title": "專屬金鑰管理",
        "description": "獨立建立和管理 API Key，透過權限與額度設定，掌控應用存取。"
      },
      "multimodal": {
        "title": "拓展多模態應用",
        "description": "結合已開通的模型能力，將文字與影像等多模態體驗融入你的產品。"
      }
    },
    "quickstart": {
      "eyebrow": "快速上手",
      "title": "幾行程式碼，快速串接",
      "description": "保留熟悉的開發方式，三步將 AI 能力串接你的應用",
      "dashboard": {
        "title": "進入控制台",
        "description": "查看帳戶資訊，開始管理你的 AI 服務。"
      },
      "register": {
        "title": "建立你的帳戶",
        "description": "註冊並登入，在控制台管理你的模型與呼叫。"
      },
      "login": {
        "title": "登入你的帳戶",
        "description": "登入已有帳戶，在控制台管理你的模型與呼叫。"
      },
      "createKey": {
        "title": "建立 API Key",
        "description": "在金鑰管理中建立專屬金鑰，設定權限與額度。"
      },
      "connectApp": {
        "title": "串接你的應用",
        "description": "設定 API 端點與金鑰，選用帳戶可用的模型。"
      },
      "apiEndpoint": "API 端點",
      "copyEndpoint": "複製 API 端點"
    },
    "examples": {
      "protocolsLabel": "API 協議範例",
      "protocols": {
        "chat": "Chat",
        "responses": "Responses",
        "claude": "Claude",
        "gemini": "Gemini"
      },
      "request": "請求",
      "response": "回應",
      "copy": "複製",
      "copied": "已複製",
      "copyRequest": "複製請求範例",
      "requestCopied": "已複製請求範例",
      "requestLabel": "請求格式範例",
      "responseLabel": "回應格式範例",
      "example": "範例",
      "note": "僅作格式範例，請替換金鑰與可用模型 ID",
      "prompt": "你好！",
      "reply": "你好！有什麼可以幫助你的嗎？"
    },
    "applications": {
      "eyebrow": "場景豐富",
      "title": "一個平台，多種用途",
      "description": "從日常工作到產品創新，探索更多應用場景",
      "chat": {
        "title": "智慧對話",
        "description": "建置 AI 助手、客服與知識問答，讓交流更加自然。"
      },
      "coding": {
        "title": "軟體開發",
        "description": "輔助程式碼生成、理解與除錯，提高開發效率。"
      },
      "writing": {
        "title": "內容創作",
        "description": "從靈感到成稿，輔助寫作、翻譯與內容整理。"
      },
      "images": {
        "title": "影像創意",
        "description": "選用影像模型，把創意轉化為視覺化內容。"
      },
      "analysis": {
        "title": "資料分析",
        "description": "理解複雜資訊，輔助總結、提取與資料解讀。"
      }
    },
    "capabilities": {
      "label": "平台能力",
      "unifiedApi": {
        "title": "統一串接",
        "description": "相容主流 API 協議"
      },
      "models": {
        "title": "按需選擇",
        "description": "根據需求選擇可用模型"
      },
      "usage": {
        "title": "用量透明",
        "description": "呼叫與費用清晰可查"
      },
      "control": {
        "title": "自主掌控",
        "description": "集中管理金鑰與額度"
      }
    }
  },
  "modelPlaza": {
    "title": "模型廣場",
    "description": "按群組瀏覽可用模型與價格",
    "loading": "載入中...",
    "empty": "暫無可展示的群組",
    "loadFailed": "載入模型廣場失敗",
    "noSearchResult": "沒有符合條件的的模型",
    "anonymousHint": "目前僅顯示公開可見模型；登入後可能開放更多旗艦模型、專屬群組與個人費率。",
    "filters": {
      "platformLabel": "平台",
      "groupLabel": "群組",
      "allGroups": "全部群組",
      "rateLabel": "倍率",
      "allRates": "全部倍率",
      "modelLabel": "模型",
      "searchPlaceholder": "搜尋模型名稱",
      "all": "全部",
      "resetFilters": "重設篩選",
      "clearFilters": "清除篩選",
      "autoRelaxedHint": "已自動放寬衝突篩選項"
    },
    "badges": {
      "exclusive": "專屬群組",
      "subscription": "訂閱"
    },
    "detail": {
      "noModels": "該群組暫未設定模型",
      "noPricing": "未設定定價",
      "peakNote": "高峰時段 {window} 計費倍率 ×{multiplier}",
      "independentRateItemImage": "生圖 ×{multiplier}",
      "independentRateItemVideo": "影片 ×{multiplier}",
      "independentRateItemTool": "工具 ×{multiplier}",
      "independentRateNote": "獨立計費倍率：{items}（按固定倍率計費，不隨群組或個人倍率變動）",
      "longContextDisabledNote": "此群組未啟用長上下文級距計費，超過門檻的請求仍按基本級距計費，官方級距價格僅供參考"
    },
    "table": {
      "model": "模型",
      "input": "輸入",
      "output": "輸出",
      "cache": "快取",
      "cacheWrite": "寫入",
      "cacheRead": "讀取",
      "cacheWriteShort": "寫",
      "cacheReadShort": "讀",
      "tierHint": "依單次請求的總上下文（輸入 + 快取寫入 + 快取讀取）所屬級距，對整個請求計價",
      "tierHintMarginal": "僅超過門檻的部分按此級距計價，輸出不加價",
      "reasoningMultiplierBadge": "{effort} ×{multiplier}",
      "reasoningMultiplierHint": "最終轉發的思考等級為 {effort} 時，整次請求的計費與額度消耗乘以 {multiplier}；未設定的等級按 1 倍計費",
      "marginalBadge": "超出部分計價",
      "timePricingHint": "按 {timezone} 時間，該時段內發起的請求按 {rate}x 計費（折扣倍率 {base} × 時段倍率 {multiplier}）",
      "timePricingHintWeekdays": "按 {timezone} 時間，僅工作日（週一至週五）該時段內發起的請求按 {rate}x 計費（折扣倍率 {base} × 時段倍率 {multiplier}），週末全天按標準價",
      "timePricingHintPeak": "；該倍率未含高峰倍率，與高峰時段 {window} 重疊的部分實付再乘 ×{multiplier}",
      "timePricingRowHint": "按 {timezone} 時間，在該時段內發起的請求按本行價格計費",
      "timePricingRowHintWeekdays": "按 {timezone} 時間，僅工作日（週一至週五）在該時段內發起的請求按本行價格計費，週末全天按標準價",
      "timePricingRowHintPeak": "；本行價格未含高峰倍率，與高峰時段 {window} 重疊的部分實付再乘 ×{multiplier}",
      "timePricingPeak": "高峰",
      "timePricingWeekdays": "工作日",
      "timePricingRateHint": "生效倍率 {rate} × 時段倍率 {multiplier}",
      "paidPrice": "實付價格(折後)",
      "officialPrice": "官方價格",
      "rate": "折扣倍率",
      "unitPerMillion": "$ / 1M token",
      "unitPerMillionCny": "¥ / 1M token",
      "unitPerMillionNeutral": "/ 1M token",
      "perUnitRequest": "/ 次",
      "perUnitImage": "/ 張",
      "perUnitVideo": "/ 秒",
      "perUnitPage": "/ 頁",
      "perUnitMillionChars": "/ 百萬字元",
      "perUnitHour": "/ 小時",
      "perRequest": "按次計費",
      "perImage": "按圖片計費",
      "perVideo": "按秒計費",
      "perTool": "工具計費",
      "billingLabel": "帳單識別碼",
      "toolSearch": "網頁與圖片搜尋",
      "toolFetch": "網頁擷取",
      "toolOcr": "文件辨識 OCR",
      "toolTts": "語音合成 TTS",
      "toolAsr": "語音辨識 ASR",
      "customReference": "自訂價",
      "customReferenceHint": "本群組為此模型設定了自訂價格；參考價欄顯示您的自訂基準價，長上下文級距仍沿用官方預設。",
      "copyModelId": "複製模型 ID {model}"
    },
    "nav": {
      "login": "登入",
      "backToDashboard": "返回控制台"
    }
  },
  "pagination": { "previous": "上一頁", "next": "下一頁" },
  "common": {
    "loading": "載入中...",
    "submitting": "提交中...",
    "justNow": "剛剛",
    "peakRateTooltip": "高峰倍率：{window}",
    "peakRateImageNote": "；token 計費的圖片 token 同樣適用，圖片按次計費不受高峰影響",
    "save": "儲存",
    "saved": "儲存成功",
    "deleted": "刪除成功",
    "cancel": "取消",
    "delete": "刪除",
    "edit": "編輯",
    "create": "建立",
    "apply": "套用",
    "clear": "清除",
    "creating": "建立中...",
    "required": "必填",
    "sending": "傳送中...",
    "tryAgain": "請重試",
    "update": "更新",
    "confirm": "確認",
    "reset": "重設",
    "search": "搜尋",
    "filter": "篩選",
    "export": "匯出",
    "import": "匯入",
    "actions": "操作",
    "status": "狀態",
    "name": "名稱",
    "email": "電子郵件",
    "password": "密碼",
    "submit": "提交",
    "back": "返回",
    "next": "下一步",
    "yes": "是",
    "no": "否",
    "all": "全部",
    "none": "無",
    "selectAll": "全選",
    "noData": "暫無資料",
    "expand": "展開",
    "collapse": "收起",
    "success": "成功",
    "error": "錯誤",
    "critical": "嚴重",
    "warning": "警告",
    "info": "提示",
    "active": "啟用",
    "inactive": "停用",
    "more": "更多",
    "close": "關閉",
    "toggleMenu": "切換選單",
    "userMenu": "使用者選單",
    "pageNotFound": "頁面不存在",
    "enabled": "已啟用",
    "disabled": "已停用",
    "total": "總計",
    "balance": "餘額",
    "availableBalance": "可用餘額",
    "frozenBalance": "凍結金額",
    "totalBalance": "總餘額",
    "available": "可用",
    "copiedToClipboard": "已複製到剪貼簿",
    "copied": "已複製",
    "copyFailed": "複製失敗",
    "verifying": "驗證中...",
    "processing": "處理中...",
    "contactSupport": "聯絡客服",
    "add": "新增",
    "invalidEmail": "請輸入有效的電子郵件位址",
    "optional": "可選",
    "selectOption": "請選擇",
    "selectKeyboardHint": "↑↓ 選擇 · Enter 確認 · Esc 關閉",
    "sortAscending": "升序",
    "sortDescending": "降序",
    "todayUsed": "今日已用",
    "quickRecharge": {
      "heading": "快捷入口",
      "online": "線上儲值",
      "redeemCode": "兌換碼",
      "billing": "我的訂單",
    },
    "searchPlaceholder": "搜尋...",
    "noOptionsFound": "無符合條件的選項",
    "noGroupsAvailable": "無可用群組",
    "unknownError": "發生未知錯誤",
    "saving": "儲存中...",
    "selectedCount": "（已選 {count} 個）",
    "refresh": "重新整理",
    "autoRefresh": {
      "title": "自動重新整理",
      "enable": "啟用自動重新整理",
      "countdown": "{seconds} 秒後自動重新整理",
      "seconds": "{n} 秒"
    },
    "view": "查看",
    "settings": "設定",
    "chooseFile": "選擇檔案",
    "upload": "上傳",
    "remove": "移除",
    "noFileSelected": "未選擇檔案",
    "selectedFile": "已選：{name}",
    "fileReadFailed": "讀取檔案失敗",
    "selectImageFile": "請選擇圖片檔案",
    "fileTooLargeKb": "檔案過大（{size} KB），上限 {max} KB",
    "copy": "複製",
    "notAvailable": "不可用",
    "now": "現在",
    "today": "今天",
    "tomorrow": "明天",
    "unknown": "未知",
    "minutes": "分鐘",
    "time": {
      "never": "從未",
      "justNow": "剛剛",
      "minutesAgo": "{n}分鐘前",
      "hoursAgo": "{n}小時前",
      "daysAgo": "{n}天前",
      "countdown": {
        "daysHours": "{d} 天 {h} 小時",
        "hoursMinutes": "{h} 小時 {m} 分鐘",
        "minutes": "{m} 分鐘",
        "withSuffix": "{time} 後解除"
      }
    }
  },
  "docs": {
    "title": "文件中心",
    "adminTitle": "文件管理",
    "console": "控制台",
    "categories": "文件分類",
    "onThisPage": "本頁目錄",
    "search": "搜尋文件",
    "searchPlaceholder": "輸入關鍵詞搜尋全文",
    "searchHint": "搜尋標題、內文和程式碼範例。",
    "noResults": "未找到符合條件的的文件",
    "notFound": "文件不存在或目前不可見",
    "empty": "暫無可閱讀的文件",
    "unavailable": "目前站點模式限制文件存取",
    "loadFailed": "文件載入失敗",
    "retry": "重試",
    "back": "返回文件中心",
    "public": "公開",
    "authenticated": "登入可見",
    "previous": "上一篇",
    "next": "下一篇",
    "more": "繼續閱讀",
    "copy": "複製",
    "copied": "已複製",
    "copyFailed": "複製失敗",
    "note": "說明",
    "tip": "提示",
    "important": "重要",
    "warning": "警告",
    "caution": "注意",
    "articles": "文章",
    "categoryTranslateAll": "一鍵翻譯全部分類",
    "categoryI18nTitle": "分類多語言名稱",
    "categoryI18nHint": "留空時將預設顯示上方分類名稱。",
    "categoryAutoTranslate": "自動翻譯",
    "categoryTranslating": "翻譯中...",
    "categoryTranslateProgress": "正在翻譯分類 ({current}/{total})...",
    "categoryTranslateSuccess": "已回填分類多語言名稱，請儲存以套用。",
    "categoryTranslateFailed": "分類翻譯失敗，請檢查翻譯引擎設定後重試。",
    "categoryTranslateAllSuccess": "分類翻譯完成：已更新 {translated} 個，略過 {skipped} 個。",
    "categoryTranslateAllWithErrors": "分類翻譯完成（部分失敗）：已更新 {translated} 個，略過 {skipped} 個，失敗 {failed} 個。",
    "translation": {
      "title": "文件多語言翻譯",
      "hint": "使用已設定的翻譯引擎（B 站或 OpenAI 相容 API）於背景翻譯標題、摘要、SEO 資訊與 Markdown 內文。原文發佈後，對應譯文即可公開瀏覽。",
      "settings": "翻譯引擎設定",
      "source": "原文語言",
      "queue": "加入翻譯佇列",
      "queueing": "提交中...",
      "selectAll": "全選",
      "selectNone": "清除選擇",
      "missing": "待翻譯",
      "queued": "已排程",
      "running": "翻譯中",
      "ready": "待發佈",
      "live": "已發佈",
      "stale": "原文已更新",
      "failed": "翻譯失敗",
      "retrying": "等待重試",
      "open": "檢視譯文",
      "statusFailed": "無法載入翻譯狀態。",
      "queuedToast": "翻譯任務已加入佇列，將於背景自動執行。",
      "availableLanguages": "其他語言版本"
    }
  },
  "home": {
    "viewOnGithub": "在 GitHub 上查看",
    "viewDocs": "查看文件",
    "docs": "文件",
    "switchToLight": "切換到淺色模式",
    "switchToDark": "切換到深色模式",
    "dashboard": "控制台",
    "login": "登入",
    "getStarted": "立即開始",
    "goToDashboard": "進入控制台"
  },
  "operations": {
    "sourceQuestion": "你是透過哪個管道認識我們的？",
    "optional": "選填",
    "noSourceSelected": "暫不填寫",
    "sourceNote": "請填寫來源說明",
    "sourceLabels": {
      "google": "Google 搜尋",
      "bing": "Bing 搜尋",
      "friend": "朋友推薦",
      "blog_forum": "部落格／技術論壇",
      "other": "其他",
      "unknown": "未填寫"
    },
    "notifications": "通知中心",
    "notificationHistory": "查看全部通知",
    "notificationPreferences": "分組通知訂閱",
    "notificationPreferencesHint": "選擇要接收哪些標準餘額群組或訂閱群組的上架、下架與價格更新，仍可查看歷史通知。",
    "subscribed": "已訂閱",
    "unsubscribed": "已取消訂閱",
    "noAvailableGroups": "暫無可訂閱的群組。",
    "subscriptionGroup": "訂閱群組",
    "standardBalanceGroup": "標準餘額群組",
    "notificationGroup": "群組",
    "groupPreferencesPartial": "部分群組載入失敗。",
    "clearGroupFilter": "清除群組篩選",
    "kind": {
      "price_increase": "價格上調",
      "price_decrease": "價格下調",
      "new_plan": "新方案",
      "plan_unlisted": "方案下架",
      "new_group": "新群組",
      "group_unlisted": "群組下架",
      "system": "系統公告",
      "activity": "活動"
    },
    "unreadOnly": "僅顯示未讀",
    "audienceModes": { "all": "全體使用者", "groups": "指定群組", "users": "指定使用者" },
    "selectGroups": "選擇一個或多個群組",
    "invalidAudience": "請選擇群組或輸入有效的使用者 ID。",
    "linkedTarget": "關聯群組或方案",
    "linkedPlan": "訂閱方案",
    "noLinkedTarget": "不關聯群組或方案",
    "selectStandardGroup": "選擇標準餘額群組",
    "openPlan": "查看訂閱方案",
    "openGroup": "查看群組",
    "groupUnavailable": "此群組目前無法使用。",
    "standardRateMultiplier": "群組基礎費率倍率",
    "noNotifications": "沒有通知",
    "planUnavailable": "此訂閱方案目前無法使用。",
    "unreadCount": "未讀通知"
  },
  "channelStatus": {
    "websiteStatus": "網站狀態",
    "uptime": { "up": "正常", "down": "異常", "maintenance": "維護中", "unknown": "狀態未知" },
    "opensInNewTab": "（在新分頁開啟）"
  },
  "nav": {
    "dashboard": "儀表板",
    "emailBroadcasts": "郵件廣播",
    "apiKeys": "API 金鑰",
    "playground": "線上測試場",
    "playgroundDescription": "即時串流測試 AI 模型，檢視延遲、速度與省費估算",
    "teams": "團隊空間",
    "teamsDescription": "共享 USD 餘額池，為成員設定消費上限並追蹤用量與節省費用",
    "usage": "使用記錄",
    "profile": "個人資料",
    "modelPlaza": "模型廣場",
    "lightMode": "淺色模式",
    "language": "語言",
    "darkMode": "深色模式",
    "collapse": "收起",
    "expand": "展開",
    "logout": "登出",
    "docs": "文件",
    "channelStatus": "渠道狀態",
    "recharge": "儲值",
    "mySubscriptions": "我的訂閱",
    "sections": {
      "overview": "概覽與監控",
      "resources": "用戶與資源",
      "operations": "營運與財務",
      "system": "安全與系統",
      "workspace": "工作台",
      "services": "服務與渠道",
      "billing": "帳單與福利",
      "account": "帳號設定"
    }
  },
  "errors": {
    "pageNotFound": "頁面不存在",
    "pageNotFoundDescription": "您造訪的頁面不存在或已被移動。",
    "goBack": "返回上一頁",
    "goToDashboard": "前往控制台",
    "goToHome": "返回首頁",
    "needHelp": "需要協助？",
    "contactSupport": "聯絡支援"
  },
  "seo": {
    "home": {
      "title": "統一 AI API 閘道 — Claude、GPT、Gemini 介面",
      "description": "透過統一 OpenAI 與 Anthropic 相容 API 存取 Claude、GPT 與 Gemini 模型，支援 Claude Code、Cursor 與 Codex CLI，提供低於官方的優惠定價與零資料留存。"
    },
    "market": {
      "title": "AI 模型定價與 API 價格比較",
      "description": "對比公開 AI 模型的輸入、輸出與快取 Token 價格。登入後可查看帳戶所屬群組的可用模型與費率。"
    },
    "plans": {
      "title": "AI API 訂閱方案與包含模型定價",
      "description": "比較所有可購 AI API 訂閱方案、各方案包含的模型清單、滾動週期額度與折扣扣費單價，快速選擇最適合的方案。"
    },
    "docs": {
      "title": "API 文件",
      "description": "了解如何串接統一 AI API、設定 OpenAI、Anthropic 與 Gemini SDK、整合開發代理並管理 API 金鑰。"
    },
    "quickstart": {
      "title": "快速開始指南 — Claude Code、Cursor 與 Codex CLI",
      "description": "數分鐘內完成建立 API 金鑰到送出首個串流請求，提供 Claude Code、Cursor、Codex CLI 與各語言 SDK 範例。"
    },
    "status": {
      "title": "服務狀態",
      "description": "即時檢查 AI API 閘道可用性、入口就緒狀態與推論端點回應延遲。"
    },
    "support": {
      "title": "技術支援與說明中心",
      "description": "透過 Request ID 排查、文件資源與客服支援管道取得技術與帳務協助。"
    },
    "partners": {
      "title": "代理商與通路合作計畫 — 統一 AI API 閘道",
      "description": "加入 AI API 代理商與通路合作計畫：一套介面涵蓋主流前沿大模型，提供即時渠道狀態監控、零資料留存（ZDR）保障與 1 對 1 商務技術對接。"
    },
    "terms": {
      "title": "客戶條款與協議",
      "description": "檢閱適用於本 AI API 閘道的服務條款、使用規範與法律協議。"
    },
    "privacy": {
      "title": "隱私與零資料留存政策",
      "description": "了解我們如何透過嚴格的零資料留存（Zero Data Retention）保護 API 提示詞與回應隱私，並提供 GDPR 自助資料管理。"
    },
    "refundPolicy": {
      "title": "退款政策",
      "description": "透明說明未使用預付 API 額度的退款資格、自助退款步驟與款項處理時程。"
    },
    "tokushoho": {
      "title": "特定商業交易法相關標示",
      "description": "面向日本客戶的特定商業交易法法定揭露，包含營運商資訊、費用、付款方式、交付時程與退款說明。"
    }
  },
  "themeConfig": {
    "title": "外觀設定",
    "description": "自訂主題模式、配色方案、圓角、字體與側邊欄版面。",
    "openSettings": "主題設定",
    "theme": "主題",
    "appearance": "外觀模式",
    "modes": {
      "system": "跟隨系統",
      "light": "淺色",
      "dark": "深色"
    },
    "colorPreset": "配色方案",
    "presets": {
      "default": "預設藍",
      "anthropic": "Anthropic",
      "roseGarden": "玫瑰園",
      "lakeView": "湖畔青",
      "sunsetGlow": "晚霞橙",
      "forestWhisper": "林間綠",
      "oceanBreeze": "海風藍",
      "lavenderDream": "薰衣草",
      "neutral": "極簡黑白"
    },
    "radius": "圓角大小",
    "radiusOptions": {
      "none": "0",
      "sm": "小",
      "md": "中",
      "lg": "大"
    },
    "font": "字體",
    "fontOptions": {
      "system": "系統預設",
      "sans": "無襯線",
      "serif": "襯線"
    },
    "sidebarStyle": "側邊欄樣式",
    "sidebarVariants": {
      "inset": "內嵌式",
      "floating": "懸浮式",
      "sidebar": "經典式"
    },
    "reset": "恢復預設"
  },
  "auth": {
    "defaultSubtitle": "統一 AI API 閘道",
  },
  "commandPalette": {
    "placeholder": "搜尋頁面、功能或路徑…",
    "currentPage": "目前頁面",
    "groups": {
      "recent": "最近造訪",
      "navigation": "頁面導覽",
      "admin": "管理主控台",
      "quickActions": "快捷操作",
    },
    "actions": {
      "toggleTheme": "切換明暗主題",
      "toggleThemeDesc": "在淺色與深色外觀間快速切換",
      "focusSearch": "聚焦目前頁面搜尋框",
      "focusSearchDesc": "定位到目前頁面中的搜尋輸入框",
    },
    "emptyHint": "可輸入頁面名稱、路由路徑或關鍵詞（如 金鑰、帳單、主題）",
    "clearSearch": "清除搜尋",
    "shortcuts": {
      "palette": "命令面板",
      "theme": "切換主題",
      "pageSearch": "頁內搜尋",
      "navigate": "移動",
      "select": "確認",
      "close": "關閉",
    },
  },
  "commandMenu": {
    "title": "快捷命令",
    "placeholder": "搜尋頁面或快捷命令...",
    "empty": "找不到相符結果。",
    "groups": {
      "navigation": "頁面導覽",
      "theme": "外觀與主題"
    },
    "actions": {
      "switchToLight": "切換為淺色模式",
      "switchToDark": "切換為深色模式",
      "switchToSystem": "跟隨系統主題",
      "openThemeSettings": "開啟外觀設定"
    },
    "hints": {
      "navigate": "切換",
      "select": "確認",
      "close": "關閉"
    }
  },
  "publicPortal": {
    "nav": {
      "quickstart": "快速開始",
      "download": "下載",
      "serviceStatus": "服務狀態",
      "partners": "代理合作",
      "support": "技術支援",
      "terms": "客戶條款",
      "privacy": "隱私政策",
      "refundPolicy": "退款政策",
      "tokushoho": "特定商業交易法揭露（日本）"
    },
    "quickstart": {
      "documentTitle": "快速開始指南",
      "eyebrow": "串接指南",
      "title": "從模型定價到第一個串流請求",
      "subtitle": "依照以下六個步驟查看模型目錄與定價、註冊登入、儲值付款、建立 API 金鑰、送出第一個串流請求並核對用量與請求 ID。",
      "primaryCtaAuthenticated": "進入控制台",
      "primaryCtaRegister": "建立帳號",
      "primaryCtaLogin": "登入",
      "secondaryCtaModels": "瀏覽模型目錄",
      "secondaryCtaDocs": "閱讀文件",
      "copyBaseUrl": "複製 Base URL",
      "baseUrlCopied": "已複製 Base URL",
      "firstRequestTitle": "首個串流請求範例",
      "placeholdersHint": "預留位置說明：請將 YOUR_API_KEY 替換為控制台金鑰，將 MODEL_ID 替換為目錄中的可用模型 ID；本頁不虛構模型名稱或價格。",
      "stepsOutlineTitle": "接入步驟",
      "jumpToSnippet": "前往頂部請求範例",
      "endpointsSummary": "相容端點：{openai} · {anthropic}",
      "registrationDisabledBadge": "暫未開放自助註冊",
      "paymentDisabledBadge": "僅支援兌換碼",
      "stepShort": {
        "pricing": "模型與定價",
        "account": "帳號登入",
        "payment": "餘額與兌換",
        "apiKey": "建立金鑰",
        "stream": "串流首請求",
        "usage": "用量與請求 ID",
      },
      "stepLabel": "第 {step} 步",
      "steps": {
        "pricing": {
          "title": "1. 查看定價與模型目錄",
          "description": "在開始呼叫前，先查看可用群組、計費模式（Token、按次、圖片或影片）與價格。",
          "actionModels": "開啟模型目錄",
          "actionLoginModels": "登入後查看模型",
          "actionDocs": "開啟文件",
          "noteProtected": "此部署需要登入後才可存取模型目錄。"
        },
        "account": {
          "title": "2. 註冊或登入帳號",
          "description": "建立新帳號或登入現有帳號以管理金鑰、付款與用量紀錄。繼續前可先查閱站點設定的客戶協議。",
          "actionRegister": "建立帳號",
          "actionLogin": "登入",
          "actionConsole": "前往控制台",
          "actionTerms": "客戶條款",
          "registrationClosedNote": "目前未開放自助註冊，請使用既有帳號登入。"
        },
        "payment": {
          "title": "3. 儲值餘額或購買方案",
          "description": "使用本站設定的付款方式儲值餘額或購買適用方案。",
          "actionPayment": "前往付款",
          "actionRedeem": "兌換餘額碼",
          "actionOrders": "查看我的訂單",
          "noteRedeemOnly": "本站未啟用線上付款，請使用兌換碼或聯絡支援。"
        },
        "apiKey": {
          "title": "4. 建立 API 金鑰",
          "description": "在控制台產生 API 金鑰，並選擇包含目標模型的可用群組。",
          "actionKeys": "建立 API 金鑰",
          "tip": "請妥善保管金鑰，避免在前端程式碼公開。建議為不同應用建立獨立金鑰以便單獨限額與撤銷。"
        },
        "stream": {
          "title": "5. 送出第一個串流請求",
          "description": "將 OpenAI 或 Anthropic 相容用戶端指向本閘道 Base URL 並啟用 stream。在 curl 加上 -i 可檢視 X-Client-Request-ID 回應標頭。",
          "baseUrlLabel": "閘道 Base URL",
          "copySnippet": "複製範例",
          "copied": "已複製",
          "openaiTab": "OpenAI 對話（串流）",
          "anthropicTab": "Anthropic Messages（串流）",
          "curlNote": "請將 YOUR_API_KEY 替換為您的金鑰，將 MODEL_ID 替換為目錄中的可用模型 ID。"
        },
        "usage": {
          "title": "6. 核對用量並複製請求 ID",
          "description": "開啟控制台的「用量紀錄」確認 Token、延遲與費用；需要排障支援時可直接從記錄列複製持久化請求 ID。",
          "actionUsage": "開啟用量紀錄",
          "actionKeyUsage": "公開金鑰用量查詢",
          "actionSupport": "需要協助？聯絡支援",
          "requestIdNote": "標準 HTTP 請求會在回應標頭回傳 X-Client-Request-ID，並於用量紀錄持久化為 client:<X-Client-Request-ID>；WebSocket 或非同步任務可能記錄專屬請求 ID。"
        }
      },
      "resourcesTitle": "相關資源",
      "resourcesSubtitle": "查看即時服務就緒狀態、查閱營運商設定的條款，或攜帶請求 ID 聯絡支援。"
    },
    "status": {
      "documentTitle": "服務狀態",
      "eyebrow": "即時就緒探測",
      "title": "服務狀態",
      "subtitle": "優先透過 HA 邊緣就緒介面（/ingress-ready）檢測，單機或未設定邊緣時回退至 /api/v1/status，並區分探測範圍與未觀測項。",
      "refresh": "立即重新檢測",
      "openExternalMonitor": "開啟即時狀態監控頁",
      "checking": "檢測中...",
      "probeTarget": "檢測端點",
      "httpStatus": "HTTP 狀態碼",
      "latency": "探測延遲",
      "lastChecked": "最後檢測時間",
      "notAvailable": "無資料",
      "scopeBadges": {
        "haIngress": "HA 邊緣入口",
        "nodeStatus": "目前入口節點"
      },
      "states": {
        "checking": {
          "badge": "檢測中",
          "title": "正在檢測即時就緒狀態...",
          "description": "優先探測 /ingress-ready，未設定時回退至 /api/v1/status。"
        },
        "ready": {
          "badge": "就緒"
        },
        "readyIngress": {
          "title": "HA 邊緣入口已就緒",
          "description": "HA 邊緣從 /ingress-ready 回傳 HTTP 200（ready），涵蓋管理端、常規推理與 Responses 路由。"
        },
        "readyNode": {
          "title": "目前入口節點已就緒",
          "description": "回應節點從 /api/v1/status 回傳 HTTP 200（ready），僅代表目前入口節點本地依賴檢查通過。"
        },
        "notReady": {
          "badge": "不可用"
        },
        "notReadyIngress": {
          "title": "HA 邊緣回報不可用",
          "description": "HA 邊緣從 /ingress-ready 回傳 HTTP 503（unavailable），至少一類核心路由目前不可用。"
        },
        "notReadyNode": {
          "title": "目前入口節點未就緒",
          "description": "/api/v1/status 回傳 HTTP 503（not_ready），可能處於依賴異常、維護模式或排空狀態。"
        },
        "unobserved": {
          "badge": "未觀測",
          "title": "無法從公開網路觀測即時就緒狀態",
          "description": "/ingress-ready 與 /api/v1/status 皆未回傳約定的就緒格式（最近 HTTP {status}）。"
        },
        "timeout": {
          "badge": "偵測逾時",
          "title": "就緒檢查請求逾時",
          "description": "瀏覽器在限定時間內未收到 /ingress-ready 或 /api/v1/status 的回應，請檢查網路連線或稍後重試。",
        },
        "unreachable": {
          "badge": "無法連線",
          "title": "無法連線至就緒檢查端點",
          "description": "瀏覽器請求失敗或逾時，可能是網路中斷、代理阻擋或閘道異常。"
        }
      },
      "fallbackTrace": "已偵測 /ingress-ready（HTTP {ingressStatus}），自動回退至 /api/v1/status",
      "fallbackTraceError": "/ingress-ready 無法連線，已自動回退至 /api/v1/status",
      "probeBreakdownTitle": "即時偵測明細",
      "probeRows": {
        "haIngressName": "HA 邊緣入口就緒",
        "nodeStatusName": "目前入口節點狀態",
        "notConfiguredFallback": "未啟用（HTTP {status}），已回退節點檢測",
        "skippedCovered": "已由 HA 邊緣涵蓋",
        "timeout": "請求逾時",
        "failed": "連線失敗",
        "unexpected": "非預期回應（HTTP {status}）",
      },
      "notObservedTag": "未觀測",
      "monitorAuthNote": "檢視管道監控需先登入帳號",
      "nextStepsTitle": "相關入口",
      "scopeTitle": "已觀測與未觀測範圍",
      "observedTitle": "目前觀測內容",
      "observedItems": {
        "haIngress": "HA 邊緣就緒（/ingress-ready）：不走快取的即時檢測，涵蓋管理端、常規推理與 Responses 路由。",
        "nodeStatus": "入口節點狀態（/api/v1/status）：不走快取的即時檢測，僅探測目前回應節點的資料庫、Redis 與維護/排空狀態。"
      },
      "unobservedTitle": "本頁未觀測內容",
      "unobservedItems": {
        "history": "不記錄也不顯示歷史可用率百分比、SLA 指標或事件時間軸。",
        "upstreams": "不量測各別上游 AI 供應商或單一模型的健康狀態。",
        "regions": "不觀測跨區延遲或個別帳號限流配額。"
      },
      "channelMonitorCta": "開啟渠道監控",
      "modelPlazaCta": "查看模型定價",
      "liveChannelsTitle": "即時渠道與模型狀態",
      "liveChannelsSubtitle": "定時主動探活各公開分組與主力模型，即時展示可用率、回應延遲及近 60 次心跳紀錄；點擊任一行可查看多模型趨勢詳情。",
      "observedChannels": "上游渠道與模型探活：定時主動偵測各公開分組與主力模型的連通性、回應延遲及 7/15/30 天可用率。",
      "supportCta": "附上請求 ID 回報問題",
      "quickstartCta": "返回快速開始"
    },
    "support": {
      "documentTitle": "技術支援",
      "eyebrow": "客戶支援",
      "title": "取得協助與提供請求 ID",
      "subtitle": "請優先提供從「用量紀錄」頁複製的持久化請求 ID；若請求失敗未入庫，請同時提供 X-Request-ID 與 X-Client-Request-ID 回應標頭。",
      "contactTitle": "站點聯絡方式",
      "contactConfiguredHint": "來自本站點公開聯絡方式設定。",
      "contactEmptyTitle": "尚未設定公開聯絡方式",
      "contactEmptyDescription": "管理員尚未發布公開的 contact_info 聯絡資訊，請留意控制台公告或聯絡您的管理員。",
      "copyContact": "複製聯絡方式",
      "copied": "已複製",
      "requestIdTitle": "如何找到並複製請求 ID",
      "requestIdSteps": {
        "fromUsageTitle": "方式一：優先從用量紀錄頁複製（建議）",
        "fromUsageBody": "登入後開啟「用量紀錄」，找到對應呼叫並點擊「請求 ID」欄位的複製按鈕（標準 HTTP 呼叫通常為 client:<X-Client-Request-ID>）。",
        "fromHeaderTitle": "方式二：請求失敗時同時提供 X-Request-ID 與 X-Client-Request-ID",
        "fromHeaderBody": "若請求在寫入用量前失敗，請同時截取 HTTP 回應標頭中的 X-Request-ID 與 X-Client-Request-ID 以便快速關聯日誌。"
      },
      "openUsageCta": "開啟用量紀錄",
      "openKeyUsageCta": "公開金鑰用量查詢",
      "openStatusCta": "查看服務狀態",
      "helperTitle": "支援摘要整理工具",
      "helperDescription": "貼上用量請求 ID（或失敗請求的 X-Request-ID 與 X-Client-Request-ID）、模型與說明以複製摘要。",
      "requestIdInputLabel": "用量請求 ID（或 X-Client-Request-ID / X-Request-ID）",
      "requestIdInputPlaceholder": "例如：client:550e8400-e29b-41d4-a716-446655440000",
      "modelInputLabel": "模型（選填）",
      "modelInputPlaceholder": "例如：gpt-4o / claude-sonnet-4-5",
      "issueInputLabel": "問題說明（選填）",
      "issueInputPlaceholder": "HTTP 狀態碼、失敗時的 X-Request-ID、錯誤訊息或串流中斷情況",
      "copySummary": "複製支援摘要",
      "summaryCopied": "摘要已複製",
      "channelsLabel": "可用聯絡管道",
      "operatorNoteLabel": "營運方原備註",
      "openLink": "開啟連結",
      "sendEmail": "寄送郵件",
      "selfServiceTitle": "可用自助排查入口",
      "openDocsCta": "查閱使用文件",
      "openHelpCenterCta": "說明中心",
      "copyValue": "複製",
      "timeInputLabel": "發生時間（選填）",
      "timeInputPlaceholder": "例如：2026-12-01 14:30 UTC+8",
      "fillCurrentTime": "填入目前時間",
      "clearForm": "清空",
      "copyFailed": "複製失敗，請手動選取摘要文字複製",
      "copyOnlyNote": "本頁僅用於整理並複製排障摘要，不會自動建立工單或發送訊息；複製後請透過上方可用聯絡管道傳送。",
      "summaryPreviewLabel": "摘要預覽"
    },
    "terms": {
      "documentTitle": "客戶條款與協議",
      "eyebrow": "政策與協議",
      "title": "服務條款",
      "subtitle": "適用於您存取與使用 {siteName} 的正式法律條款，涵蓋產品使用規則、計費與退款、零資料留存、免責聲明及用戶違約責任。",
      "updatedAt": "最後更新：{date}",
      "openDocument": "閱讀全文",
      "availableDocumentsTitle": "完整協議文件",
      "summaryTitle": "註冊、登入或呼叫 API 即視為接受本條款約束",
      "summaryBody": "當您註冊帳戶、登入平台、購買預付額度或訂閱方案，或呼叫 {siteName} 提供的任何 API 介面時，即表示您已閱讀、理解並同意受本《服務條款》以及《隱私與零資料留存政策》《退款政策》的法律約束。",
      "sections": {
        "serviceAccount": {
          "title": "1. 服務範圍與帳戶安全",
          "body": "{siteName} 提供面向開發者與企業的統一 AI API 閘道服務，包含多協議相容接入、即時用量計量與工作空間權限管理：",
          "itemEligibility": "您須年滿 18 歲（或達所在法域法定成年年齡）並具備完全行為能力；如代表企業或機構使用，即保證已獲授權代表該主體接受本條款。",
          "itemSecurity": "您對登入憑證、雙因素驗證（TOTP/Passkey）及帳戶下簽發的所有 API 金鑰負完全保管責任，如發現外洩須立即撤銷並通知技術支援。"
        },
        "usageRules": {
          "title": "2. 產品使用規則與禁止行為",
          "body": "經由 {siteName} 發起的所有 API 請求皆須嚴格合法合規並遵守公平使用原則：",
          "itemLawful": "僅可將服務用於合法的商業、科研或軟體開發用途，嚴格遵守所有適用的當地與國際法規及出口管制要求。",
          "itemNoAbuse": "嚴禁生成、傳播或協助任何違法犯罪、兒童性剝削（CSAM）、極端暴力、恐怖主義、惡意軟體、網路釣魚、詐欺、侵犯隱私或侵犯智慧財產權的內容。",
          "itemNoBypass": "嚴禁繞過速率限制、並發控制、消費上限、配額規則或計費統計；嚴禁多帳號套取體驗額度、發起 DDoS 或未授權滲透測試、逆向閘道或濫用轉售憑證。",
          "itemUpstream": "所有請求亦須遵守對應上游 AI 模型服務商公布的可接受使用政策與安全規範。"
        },
        "billingRefunds": {
          "title": "3. 計費、預付額度與退款",
          "body": "{siteName} 為所有公開模型提供透明、即時的用量計量與清晰帳單結算：",
          "itemPricing": "按 Token（輸入/輸出/快取）及按次計費單價均公開展示，API 呼叫完成後依實際用量即時扣款。",
          "itemPayment": "線上支付由符合 PCI 安全標準的第三方支付機構或適用情況下的 Merchant of Record 安全處理，適用稅費於結帳時揭露，控制台支援隨時下載電子付款收據（Payment Receipt）。",
          "itemRefunds": "未使用預付餘額與重複扣款的退款資格與自助申請流程依《退款政策》辦理；已消耗額度、贈送額度及違規相關款項不予退款。",
          "refundPolicyCta": "閱讀完整《退款政策》"
        },
        "privacyZdr": {
          "title": "4. 資料隱私與零資料留存（ZDR）",
          "body": "{siteName} 採用隱私優先的透傳 API 閘道架構：",
          "itemZeroRetention": "API 提示詞（Prompts）、系統指令、工具呼叫酬載及模型輸出僅在記憶體中串流轉發，絕不持久化寫入日誌，也絕不用於任何 AI 模型訓練。",
          "itemMetadata": "僅記錄精準計費與風控所需的最小化非內容中繼資料（時間、模型 ID、Token 數量、USD 扣費、HTTP 狀態碼、請求 ID 與短期安全遙測），並於個人資料頁提供 GDPR 資料匯出與永久刪除自助功能。",
          "privacyPolicyCta": "閱讀完整《隱私與零資料留存政策》"
        },
        "disclaimers": {
          "title": "5. 服務可用性、免責聲明與責任限制",
          "body": "請詳閱適用於 {siteName} 的服務邊界、免責聲明與賠償上限條款：",
          "itemAsIs": "本平台及所有 API 服務均按「現狀（AS IS）」與「可用（AS AVAILABLE）」提供，不附帶任何明示、默示或法定擔保（包括適銷性、特定用途適用性、不侵權及持續無中斷運作擔保）。",
          "itemAiOutput": "AI 模型輸出具機率不確定性，可能存在偏差或錯誤。本平台不對 AI 生成內容的準確性、合法性或適用性作任何保證；在用於正式環境、醫療、法律或金融決策前，您須自行獨立查核。",
          "itemUpstreamOutage": "因上游模型商故障、限流、模型下線、排程維護、網路故障或不可抗力造成的服務延遲或中斷，本平台不承擔賠償責任。",
          "itemLiabilityCap": "在法律允許的最大範圍內，本平台不對間接、附帶、衍生損害或利潤損失承擔責任，累計賠償責任總額不超過爭議前 12 個月內您實際支付的服務費用（若未支付則為 100 美元）或法律允許的最低限度。"
        },
        "userBreach": {
          "title": "6. 用戶違約責任與違規處理",
          "body": "為保障平台穩定、支付合規與全體用戶權益，{siteName} 對違約與濫用行為執行嚴格處置：",
          "itemEnforcement": "如發現或合理懷疑您違反本條款、存在濫用、違法行為或支付詐欺，平台有權不經事前通知立即限流、撤銷 API 金鑰、凍結待核查餘額、暫停或永久終止帳戶，且違規相關費用不予退還。",
          "itemChargeback": "在消耗 API 額度後發起未經授權或惡意拒付（Chargeback）構成重大違約，平台有權立即停權、撤銷全部金鑰、追回爭議額度，並向支付機構及卡組織提交完整用量日誌與收據憑證。",
          "itemAccountability": "您對您帳戶及名下所有 API 金鑰發起的一切呼叫請求、內容傳輸、下游應用行為及產生費用承擔全部法律與財務責任。",
          "itemIndemnification": "因您的違約、違法使用或侵權行為致平台遭受任何第三方索賠、監管罰鍰、上游服務商追責或損失，您同意為平台提供抗辯並全額賠償相關損失與合理律師費。"
        },
        "ipChanges": {
          "title": "7. 智慧財產權、條款變更與爭議解決",
          "body": "關於 {siteName} 的權利歸屬、條款修訂與爭議解決機制如下：",
          "itemOwnership": "在適用法律及上游模型條款允許範圍內，您保留對輸入內容及生成輸出內容的權利；平台軟體、介面、商標與文件的智慧財產權歸本平台及其授權方獨占所有。",
          "itemModifications": "重大條款更新將透過網站公告、電子郵件或更新生效日期提前通知；您在生效後繼續存取或呼叫 API 即視為接受修訂條款。",
          "itemDisputes": "雙方如發生爭議應優先透過官方支援管道友好協商解決；協商不成者，依平台營運方所在司法管轄區適用法律處理。"
        }
      },
      "contactNoteTitle": "對條款或計費有疑問？",
      "contactNoteEmpty": "尚未設定公開聯絡方式。",
      "corePoliciesTitle": "隱私與退款政策",
      "privacyCardHint": "Prompt 與回應內容零資料留存說明",
      "refundCardHint": "未使用餘額退款資格與自助申請流程",
      "backToQuickstart": "快速開始指南",
      "goToSupport": "技術支援",
      "goToLogin": "登入"
    },
    "privacy": {
      "documentTitle": "隱私與零資料留存政策",
      "eyebrow": "隱私與資料處理",
      "title": "隱私與零資料留存政策",
      "subtitle": "說明 {siteName} 如何以嚴格的零資料留存（Zero Data Retention）原則處理 API 流量、計費中繼資料與帳戶資訊。",
      "zdrHighlightTitle": "API 提示詞與回應內容零資料留存",
      "zdrHighlightBody": "{siteName} 不會將您的 API 提示詞、系統指令或模型回覆持久化儲存於日誌中，也絕不會將客戶推論資料用於任何 AI 模型訓練。",
      "sections": {
        "noStorage": {
          "title": "1. 我們不儲存且不用於訓練的資料",
          "body": "{siteName} 作為注重開發者隱私的透傳 API 閘道運行：",
          "itemPrompts": "提示詞、對話訊息、工具呼叫與模型生成的回應僅在記憶體中串流轉發，交付後即刻丟棄。",
          "itemTraining": "客戶 API 請求與回應內容絕不留存用於模型訓練、微調或資料集建置。",
          "itemTransit": "您的應用、本閘道與上游模型服務商之間的所有通訊皆透過 TLS 加密傳輸。"
        },
        "metadataLogged": {
          "title": "2. 我們記錄的計費與維運中繼資料",
          "body": "為確保計費準確、限流防護與故障排查，我們僅記錄最小化的非內容類中繼資料：",
          "itemUsage": "請求時間、模型 ID、API 金鑰識別碼、輸入/輸出/快取 Token 數量及實際 USD 扣費金額。",
          "itemDiagnostics": "HTTP 狀態碼、回應延遲以及可追蹤的請求 ID（X-Client-Request-ID / X-Request-ID），用於支援排查。",
          "itemSecurity": "維護閘道可用性與執行存取控制清單（ACL）所需的短期 IP 與防濫用遙測資料。"
        },
        "accountBilling": {
          "title": "3. 帳戶、帳單與支付資訊",
          "body": "當您註冊帳戶或在 {siteName} 儲值時，我們僅保存維持服務運作所需的資訊：",
          "itemProfile": "帳戶電子郵件、登入綁定資訊、用於產生付款收據（Payment Receipt）的可選帳單資料（公司/個人名稱、地址、國家/地區、稅號）與訂單紀錄。",
          "itemProcessors": "信用卡號等敏感支付憑證由符合 PCI 標準的第三方支付機構（如 Stripe、Airwallex）直接處理，本平台伺服器絕不儲存卡號資訊。"
        },
        "upstreamSecurity": {
          "title": "4. 上游模型商與安全控制",
          "body": "經由 {siteName} 路由的請求會轉發至上游商業 AI API 端點。您可透過專案隔離的 API 金鑰、消費上限、雙重驗證（TOTP）與通行金鑰進一步保護工作區。"
        },
        "cookies": {
          "title": "5. 僅使用必要 Cookie",
          "body": "{siteName} 僅使用維持登入工作階段、安全權杖、佈景主題與語言偏好的必要 Cookie 與本地儲存，不使用任何第三方廣告追蹤器。"
        },
        "dataRights": {
          "title": "6. 您的資料控制權與 GDPR 自助服務",
          "body": "您可隨時於個人資料頁修改或清除帳單資訊、立即撤銷 API 金鑰，或聯絡 {siteName} 支援團隊諮詢隱私問題。",
          "gdprSelfService": "依據 GDPR 與適用隱私法規，您可直接於個人資料頁匯出 JSON 格式的帳戶資料，或永久刪除帳戶。",
          "managePrivacyCta": "前往個人資料管理隱私與資料"
        }
      },
      "contactTitle": "隱私與資料保護諮詢",
      "discordSupport": "Discord 支援社群"
    },
    "refundPolicy": {
      "documentTitle": "退款政策",
      "eyebrow": "計費與退款",
      "title": "退款政策",
      "subtitle": "清晰透明地說明 {siteName} 未使用餘額的退款資格、自助申請流程與入帳時效。",
      "summaryTitle": "未使用預付餘額支援透明退款",
      "summaryBody": "在 {siteName} 支援退款的支付管道上，未使用的預付 API 餘額可按原支付路徑申請退款，並可於「我的訂單」頁面即時查看可退報價。",
      "sections": {
        "eligibility": {
          "title": "1. 支援退款的情境",
          "body": "以下情況支援申請退款：",
          "itemUnused": "透過支援退款的支付方式（如 Stripe）完成的儲值訂單中尚未使用的預付餘額。",
          "itemDuplicate": "誤操作導致的重複扣款，或經核實的平台計費異常。",
          "itemPartial": "支援部分退款：若訂單餘額已消耗一部分，系統將自動依剩餘未使用的可用餘額計算退款報價。"
        },
        "exclusions": {
          "title": "2. 不支援退款的項目",
          "itemConsumed": "已用於模型 API 呼叫並完成計費扣除的 Token / 請求消耗額度。",
          "itemBonus": "儲值贈送額度、活動贈金、推薦回饋及兌換碼核銷額度。",
          "itemAbuse": "因詐欺、惡意拒付或違反客戶條款而被停權的帳戶餘額。"
        },
        "selfService": {
          "title": "3. 自助退款流程",
          "body": "符合條件的餘額儲值訂單可直接於控制台自助申請退款：",
          "step1": "登入帳號並進入控制台中的「我的訂單」頁面。",
          "step2": "在符合條件的已完成餘額訂單上點擊「申請退款」，檢視即時計算的可退額度與原路退款金額。",
          "step3": "填寫簡短原因並提交確認，系統將扣除對應未使用餘額並按原支付方式發起退款。"
        },
        "processing": {
          "title": "4. 退款時效與支付方式說明",
          "body": "核准的信用卡/Stripe 退款會立即發起，實際入帳時間取決於發卡銀行，通常需 5–10 個工作天。加密貨幣（USDT）或其他人工支付方式可能需要聯絡技術支援核驗處理。"
        },
        "disputes": {
          "title": "5. 帳單疑問與爭議處理",
          "body": "若您對 {siteName} 的任何扣款有疑問，請在向發卡銀行提出拒付（Chargeback）前優先聯絡支援團隊或提交站內工單，我們將儘速協助處理。"
        }
      },
      "openOrdersCta": "前往我的訂單",
      "contactTitle": "帳單與退款支援"
    },
    "tokushoho": {
      "documentTitle": "特定商業交易法揭露",
      "eyebrow": "法定揭露（日本）",
      "title": "特定商取引法に基づく表記",
      "subtitle": "提供予日本地區使用 {siteName} 服務之客戶的法定商業揭露資訊。",
      "fields": {
        "seller": "經營者",
        "serviceName": "服務名稱",
        "address": "營業地址",
        "contact": "聯絡方式",
        "price": "服務價格",
        "priceValue": "於模型廣場與儲值頁面以 USD 標示各模型與方案價格",
        "additionalFees": "商品價格以外的必要費用",
        "additionalFeesValue": "網路連線與通訊費用由客戶負擔；如有金流手續費將於結帳前明示。",
        "paymentMethods": "付款方式",
        "paymentMethodsValue": "信用卡/簽帳金融卡（Stripe，含已啟用之 Apple Pay / Google Pay / JCB）及結帳頁提供之其他方式。",
        "paymentTiming": "付款時間",
        "paymentTimingValue": "餘額儲值或訂閱購買時即時預付；啟用自動儲值時於餘額低於門檻自動扣款。",
        "deliveryTiming": "服務提供時間",
        "deliveryTimingValue": "付款確認後立即發放 API 額度與訂閱權限。",
        "returns": "退換與取消政策",
        "returnsValue": "未使用之預付餘額可依本站退款政策申請退款。",
        "disclosedUponRequest": "若經由客服信箱提出請求，我們將即時揭露。",
        "contactViaSupport": "請透過技術支援頁面與我們聯繫。"
      }
    },
    "partners": {
      "documentTitle": "代理商與通路合作計畫",
      "eyebrow": "合作夥伴與代理招募",
      "title": "攜手 {siteName}，共建穩定高效的 AI API 通路生態",
      "subtitle": "面向 API 分銷與中轉通路、開發者社群與技術創作者、AI 應用／SaaS 工作室及企業系統整合商開放代理合作。一套相容介面涵蓋主流前沿大模型，搭配即時渠道狀態監控、零資料留存（ZDR）與 1 對 1 商務技術支援。",
      "applyTicketCta": "提交代理商合作工單",
      "applyEmailCta": "寄送商務信件 {email}",
      "ticketSubject": "代理商合作申請",
      "quickOverviewTitle": "合作核心亮點",
      "highlights": {
        "protocols": "原生相容 OpenAI、Anthropic 與 Gemini 主流協議",
        "stability": "公開即時渠道狀態監控與多上游高可用容災路由",
        "privacy": "嚴格零資料留存（ZDR），不留存、不訓練客戶提示詞與輸出",
        "support": "1 對 1 商務方案對接與工程師級工單快速回應"
      },
      "tracksTitle": "招募合作類型",
      "tracksSubtitle": "無論您經營下游 API 分發通路、深耕開發者社群，或為企業客戶提供 AI 整合方案，我們皆可為您匹配合適的合作模式。",
      "tracks": {
        "resellers": {
          "title": "API 分銷與中轉通路",
          "description": "為中轉平台、聚合分發網站與通路代理提供穩定的多模型上游供給，支援透明計量與平滑接入。"
        },
        "creators": {
          "title": "開發者社群與技術創作者",
          "description": "面向程式開發社群、技術部落格、教學作者與培訓機構，以高留存的產品體驗建立長期推廣合作。"
        },
        "studios": {
          "title": "AI 應用與 SaaS 工作室",
          "description": "為開發團隊、獨立工作室與多租戶 SaaS 產品提供統一閘道與獨立金鑰隔離，大幅降低多供應商維護成本。"
        },
        "integrators": {
          "title": "企業整合與產業方案商",
          "description": "將對話、程式開發、繪圖與工具類大模型能力整合至企業系統與工作流，享有專屬對接支援。"
        }
      },
      "advantagesTitle": "為何選擇與 {siteName} 合作",
      "advantagesSubtitle": "從協議保真、渠道透明度到隱私合規與維運支援，為合作夥伴打造可長期交付的底層能力。",
      "advantages": {
        "unifiedApi": {
          "title": "統一多模型協議，開箱即用",
          "description": "一站涵蓋 Claude、GPT、DeepSeek、Gemini、GLM、Kimi、MiniMax 等主流模型，原生支援 Claude Code、Cursor、Cline、OpenCode 與 Codex CLI。"
        },
        "pricing": {
          "title": "透明且具競爭力的通路定價",
          "description": "公開模型廣場費率與即時按次／按 Token 計費，無隱藏平台手續費，協助合作夥伴維持下游價格優勢。"
        },
        "monitoring": {
          "title": "即時渠道健康監控與容災切換",
          "description": "公開狀態頁持續監測可用性與回應延遲，上游異常自動切換調度，降低售後排查負擔。"
        },
        "privacy": {
          "title": "預設零資料留存（ZDR）保障",
          "description": "純透傳閘道架構，不儲存亦不用於訓練任何提示詞與回應內容，滿足重視隱私的開發者與企業需求。"
        },
        "management": {
          "title": "獨立金鑰管理與清晰帳單流水",
          "description": "可依專案或客戶發放獨立 API Key，即時查看 Token 用量、費用明細與餘額變動，對帳更省心。"
        },
        "engineeringSupport": {
          "title": "工單直連技術支援與 Request ID 排障",
          "description": "站內工單結合 Request ID 精準定位鏈路異常，大幅縮短接入聯調與線上排障時間。"
        }
      },
      "benefitsTitle": "合作夥伴專屬權益",
      "benefitsSubtitle": "依據您的合作型態與業務節奏進行 1 對 1 方案匹配。",
      "benefits": {
        "tailoredPlan": {
          "title": "彈性客製合作方案",
          "description": "依據通路分銷、上游供貨或社群推廣等不同定位，溝通匹配專屬合作機制，並隨規模持續升級。"
        },
        "priorityRouting": {
          "title": "專屬接入指導與渠道規劃",
          "description": "提供模型群組選型、協議適配、快取命中優化與併發規劃建議，協助快速上線。"
        },
        "transparentBilling": {
          "title": "全鏈路數據透明可核對",
          "description": "控制台即時提供用量統計、呼叫紀錄與收支流水，每筆消耗皆清晰可查。"
        },
        "enablement": {
          "title": "完善雙語文件與接入素材",
          "description": "可直接複用快速開始指南、模型廣場、SDK 範例與狀態頁，降低下游客戶上手門檻。"
        }
      },
      "processTitle": "合作對接流程",
      "processSubtitle": "四步驟快速啟動，從提交意向到正式上線順暢銜接。",
      "process": {
        "step1": {
          "title": "提交合作意向",
          "description": "點擊下方按鈕開啟預填主題的站內工單，或寄信至商務信箱簡述您的合作類型與業務場景。"
        },
        "step2": {
          "title": "1 對 1 方案溝通",
          "description": "商務團隊與您確認所需模型範圍、介面協議需求及具體合作方式。"
        },
        "step3": {
          "title": "測試聯調與權限設定",
          "description": "協助設定測試金鑰與群組權限，驗證串流輸出、提示詞快取與工具呼叫穩定性。"
        },
        "step4": {
          "title": "正式上線與長期護航",
          "description": "接入生產流量後持續提供渠道監控、技術工單支援與隨流量成長的升級空間。"
        }
      },
      "contactTitle": "立即申請成為合作夥伴",
      "contactSubtitle": "推薦透過站內工單提交申請（自動帶入「代理商合作申請」主題），或直接寄信聯繫 {siteName} 商務團隊。",
      "ticketCardTitle": "站內工單直達（推薦）",
      "ticketCardDescription": "自動預填「代理商合作申請」工單主題，登入後即可提交並在控制台追蹤回覆進度。",
      "emailCardTitle": "商務合作信箱",
      "emailCardDescription": "習慣以電子郵件溝通的夥伴，可直接寄送合作說明至官方商務信箱。",
      "checklistTitle": "申請建議附帶資訊",
      "checklistHint": "附帶以下 4 項資訊有助於我們在首次回覆即提供對應方案：",
      "copyTemplateCta": "複製申請範本",
      "checklist": {
        "role": "合作類型（API 中轉／分銷通路、社群／創作者推廣、AI 應用工作室或企業整合商）",
        "models": "主要關注的模型與協議（如 Claude、GPT、DeepSeek、Gemini，OpenAI / Anthropic 原生介面）",
        "scenario": "業務場景與目標客群（開發工具、API 分發、自有產品後端、社群推薦等）",
        "contact": "常用聯絡方式與方便溝通時段（信箱、站內帳號或其他偏好管道）"
      },
      "faqTitle": "常見問題",
      "faq": {
        "who": {
          "question": "哪些團隊或個人適合申請代理合作？",
          "answer": "具備合法商業或開發者應用場景的 API 分銷與中轉平台、開發者社群、技術創作者、AI SaaS 工作室及企業系統整合商皆歡迎申請。"
        },
        "protocols": {
          "question": "支援哪些介面協議與開發工具？",
          "answer": "全面相容標準 OpenAI 協議、原生 Anthropic Messages 介面與 Gemini 協議，順暢支援 Claude Code、Cursor、Cline、Roo Code、OpenCode 與 Codex CLI。"
        },
        "terms": {
          "question": "合作政策與結算方式如何確認？",
          "answer": "因各類合作夥伴的營運模式不同，我們會在收到申請後與您 1 對 1 溝通，依實際業務需求確認合作細節與結算方式。"
        },
        "privacy": {
          "question": "如何保障下游客戶的資料隱私與穩定性？",
          "answer": "平台堅持零資料留存（ZDR）原則，不保存亦不訓練任何提示詞與模型輸出，並提供即時渠道狀態監控與 Request ID 排障支援。"
        }
      }
    }
  },
  "blog": {
    "title": "部落格",
    "description": "瀏覽產品更新、AI 工程實踐、效能評測與開發者串接指南。",
    "readMore": "閱讀全文",
    "publishedAt": "發布於 {date}",
    "backToList": "返回部落格列表",
    "onThisPage": "本頁目錄",
    "emptyTitle": "尚無已發布的文章",
    "emptyDescription": "文章發布後將顯示在此處，敬請期待。",
    "emptyPageTitle": "目前頁面尚無文章",
    "backToFirstPage": "返回第一頁",
    "notFoundTitle": "找不到文章",
    "notFoundDescription": "此文章可能已撤回、移動或刪除。",
    "unavailableTitle": "無法存取部落格",
    "unavailableDescription": "目前站點模式限制公開存取部落格文章。",
    "loadFailedTitle": "無法載入部落格",
    "loadFailedDescription": "請檢查網路連線後再試。",
    "retry": "重試",
    "prevPage": "上一頁",
    "nextPage": "下一頁",
    "pageOf": "第 {page} / {total} 頁",
    "totalPosts": "共 {count} 篇文章",
    "translation": {
      "title": "文章翻譯",
      "hint": "使用 Bilibili Index-Translate 在背景翻譯標題、摘要和 Markdown 文字，並產生各語言的文章連結。原文發布後，對應譯文即可公開。",
      "source": "原文語言",
      "queue": "翻譯所選語言",
      "selectAll": "全選",
      "selectNone": "清除選取",
      "missing": "待翻譯",
      "queued": "已排程",
      "running": "翻譯中",
      "ready": "待發布",
      "live": "已發布",
      "stale": "原文已更新",
      "failed": "翻譯失敗",
      "retrying": "等待重試",
      "open": "開啟譯文",
      "statusFailed": "無法載入翻譯進度。",
      "queuedToast": "翻譯要求已送出，可以關閉編輯器。",
    },
    "editorial": {
      "mastheadLabel": "官方部落格",
      "mastheadHeadline": "工程日誌與發布",
      "latestLabel": "最新",
      "subscribeRss": "透過 RSS 訂閱",
      "rssFeed": "RSS 訂閱源",
      "coverStory": "封面文章",
      "readStory": "閱讀全文",
      "moreStories": "更多文章",
      "publishedLabel": "發布時間",
      "readingLabel": "閱讀時長",
      "readingMinutes": "約 {minutes} 分鐘",
      "copyLink": "複製連結",
      "copiedLink": "已複製",
      "allPosts": "全部文章",
      "keepReading": "繼續閱讀",
      "backPagesDocsLabel": "開發文件",
      "backPagesDocsTitle": "使用 {siteName} 的串接指南、API 參考與最佳實踐。",
      "backPagesDocsAction": "瀏覽文件",
      "backPagesSupportLabel": "技術支援",
      "backPagesSupportTitle": "取得使用協助、檢視服務狀態或與 {siteName} 團隊聯繫。",
      "backPagesSupportAction": "前往支援中心",
      "backPagesSubscribeLabel": "訂閱更新",
      "backPagesSubscribeBody": "新文章發布後直接推送到你的 RSS 閱讀器，無需帳號或電子報訂閱。",
      "backPagesQuickstartPrompt": "初次使用 {siteName}？",
      "backPagesQuickstartAction": "查看快速開始"
    }
  },
  "profile": {
    "balanceNotify": {
      "webhookUrl": "Webhook 告警網址（Discord / Slack / 自訂 JSON）",
      "webhookUrlHint": "可選填公開 HTTPS Webhook 網址，餘額低於閾值時將自動傳送相容 Discord/Slack 的 JSON 告警通知；留空即停用。",
      "webhookUrlPlaceholder": "https://discord.com/api/webhooks/... 或 https://hooks.slack.com/services/...",
      "webhookUrlInvalid": "請輸入有效的 http:// 或 https:// Webhook 網址。",
      "webhookUrlTooLong": "Webhook 網址長度不可超過 500 個字元。",
      "webhookSaved": "已儲存 Webhook 告警網址",
      "webhookCleared": "已清除 Webhook 告警網址",
      "webhookTestButton": "傳送測試告警",
      "webhookTesting": "傳送中...",
      "webhookTestSuccess": "測試 Webhook 告警傳送成功",
      "webhookTestFailed": "測試 Webhook 告警傳送失敗"
    },
    "gdpr": {
      "title": "隱私與資料控制（GDPR）",
      "description": "下載可攜式 JSON 帳戶資料副本，或申請永久刪除您的帳戶。",
      "exportTitle": "匯出我的帳戶資料",
      "exportDescription": "下載包含個人資料、帳單資訊、已綁定身分、遮罩 API 金鑰中繼資料、訂單與團隊成員身分的 JSON 檔案（不含密碼或密鑰）。",
      "exportButton": "匯出我的資料（JSON）",
      "exporting": "匯出中...",
      "exportSuccess": "已下載帳戶資料匯出檔案",
      "deleteTitle": "刪除帳戶",
      "deleteDescription": "永久停用帳戶、撤銷所有 API 金鑰並解除已儲存之付款方式。此操作無法復原。",
      "deleteButton": "刪除帳戶",
      "deleteModalTitle": "永久刪除您的帳戶",
      "deleteWarning": "此操作將立即撤銷您所有的 API 金鑰、解除自動儲值卡片，並永久停用帳戶。",
      "confirmEmailLabel": "請輸入您的帳戶電子郵件以確認",
      "confirmEmailPlaceholder": "輸入完整的帳戶電子郵件",
      "passwordLabel": "目前密碼（純 OAuth 帳戶可留空）",
      "passwordPlaceholder": "輸入目前密碼",
      "confirmDeleteButton": "確認刪除帳戶",
      "deleting": "刪除中...",
      "deleteSuccess": "您的帳戶已刪除",
      "adminForbidden": "管理員帳戶無法自助刪除。",
      "teamOwnershipActive": "請先解散或移除您擁有的多人活躍團隊後再刪除帳戶。",
      "emailMismatch": "輸入的電子郵件與您的帳戶電子郵件不符。"
    },
    "trialCredit": {
      "claimableTitle": "可領取免費試用額度",
      "claimableDescription": "在下方綁定 {providers} 即可自動領取最高 ${amount} USD 免費試用額度。",
      "claimedBadge": "已領取試用額度",
      "claimedDescription": "本帳戶已累計領取 ${amount} USD 試用額度。",
      "allowedGroupsHint": "體驗金僅限以下分組使用：{groups}。"
    }
  },
  "teams": {
    "title": "團隊空間",
    "subtitle": "全團隊共享同一個 USD 餘額池，支援依成員設定消費上限與獨立用量歸因統計。",
    "createTeam": "建立團隊",
    "createModalTitle": "建立團隊空間",
    "createSuccess": "團隊空間已建立",
    "teamName": "團隊名稱",
    "teamNamePlaceholder": "例如：Acme AI 研發組",
    "monthlyBudget": "團隊月度預算（USD）",
    "monthlyBudgetHint": "可選的團隊月度預算目標（0 表示不限）。",
    "unlimited": "不限額",
    "sharedBalance": "共享餘額池",
    "membersCount": "{count} 名成員",
    "empty": {
      "title": "透過共享 USD 餘額池高效協作",
      "description": "建立輕量級團隊空間，成員可直接使用統一餘額池簽發帶額度上限的 API 金鑰，並即時檢視各成員用量與節省費用。",
      "featurePool": "統一 USD 餘額池，直接從團隊擁有者帳戶扣款",
      "featureCaps": "依成員設定 USD 消費上限，團隊金鑰自動執行限額保護",
      "featureUsage": "依成員統計請求數、Token 消耗、實付費用與相對官方節省金額",
      "cta": "建立第一個團隊"
    },
    "roles": {
      "owner": "擁有者",
      "admin": "管理員",
      "member": "成員"
    },
    "tabs": {
      "members": "成員與邀請",
      "keys": "團隊 API 金鑰",
      "usage": "用量與省費"
    },
    "settings": {
      "button": "團隊設定",
      "title": "團隊設定",
      "saveSuccess": "團隊設定已更新",
      "dangerTitle": "危險操作區",
      "dangerDesc": "刪除團隊將立即撤銷該團隊下所有 API 金鑰與待處理邀請，歷史用量紀錄將保留。",
      "deleteButton": "刪除團隊",
      "deleteConfirm": "確定要刪除團隊「{name}」嗎？所有團隊 API 金鑰將立即失效。",
      "deleteSuccess": "團隊已刪除"
    },
    "members": {
      "title": "團隊成員",
      "member": "成員",
      "role": "角色",
      "budgetLimit": "消費上限（USD）",
      "joinedAt": "加入時間",
      "actions": "操作",
      "editBudget": "編輯成員",
      "updateSuccess": "成員設定已更新",
      "remove": "移除",
      "removeConfirm": "確定將 {name} 移出團隊？其所屬團隊 API 金鑰將被立即撤銷。",
      "removeSuccess": "成員已移出團隊",
      "leave": "退出團隊",
      "leaveConfirm": "確定退出團隊「{name}」？您在此團隊建立的 API 金鑰將立即失效。",
      "leaveSuccess": "您已退出該團隊",
      "you": "我"
    },
    "invites": {
      "title": "邀請成員",
      "email": "成員電子郵件",
      "emailPlaceholder": "teammate{'@'}company.com",
      "role": "角色",
      "budgetLimit": "成員消費上限（USD）",
      "budgetLimitHint": "0 表示不限額（受團隊共享餘額約束）",
      "send": "產生邀請連結",
      "createdSuccess": "邀請已建立，請複製連結分享給成員",
      "pendingTitle": "待接受邀請",
      "empty": "尚無待處理的邀請。",
      "expiresAt": "過期時間：{date}",
      "copyLink": "複製邀請連結",
      "linkCopied": "已複製邀請連結",
      "revoke": "撤銷",
      "revokedSuccess": "邀請已撤銷"
    },
    "keys": {
      "title": "團隊 API 金鑰",
      "description": "團隊 API 金鑰直接消耗團隊共享餘額，並嚴格遵守對應成員的 USD 消費上限。",
      "create": "建立團隊金鑰",
      "createModalTitle": "建立團隊 API 金鑰",
      "name": "金鑰名稱",
      "namePlaceholder": "例如：Claude Code - 前端開發",
      "group": "模型群組",
      "groupPlaceholder": "選擇模型群組（可選）",
      "member": "歸屬成員",
      "quota": "金鑰消費上限（USD）",
      "quotaHint": "0 表示不限額（不得超過歸屬成員的消費上限）。",
      "quotaExceedsMemberCap": "金鑰上限不可超過該成員的預算上限（${limit}）。",
      "keyColumn": "API 金鑰",
      "ownerColumn": "歸屬成員",
      "spendColumn": "已用 / 上限",
      "statusColumn": "狀態",
      "empty": "尚未建立任何團隊 API 金鑰。",
      "copyKey": "複製金鑰",
      "copied": "已複製",
      "revoke": "撤銷",
      "revokeConfirm": "確定撤銷團隊金鑰「{name}」？使用該金鑰的請求將立即失敗。",
      "createdSuccess": "團隊 API 金鑰已建立",
      "revokedSuccess": "團隊 API 金鑰已撤銷"
    },
    "usage": {
      "title": "成員用量與省費明細",
      "description": "依成員檢視本團隊的 API 消耗、Token 用量以及相對官方定價節省的費用。",
      "member": "成員",
      "requests": "請求數",
      "tokens": "Token 數",
      "billedCost": "實付費用",
      "savedCost": "相對官方節省",
      "budgetUsage": "預算使用率",
      "empty": "尚無團隊 API 呼叫紀錄。",
      "totalBilled": "團隊總消費",
      "totalSaved": "團隊總節省",
      "totalRequests": "總請求數"
    },
    "invitePage": {
      "title": "團隊邀請",
      "subtitle": "確認以下團隊空間資訊，點擊接受即可加入團隊。",
      "invitedTo": "受邀加入團隊",
      "roleLabel": "指派角色",
      "budgetLabel": "您的消費上限",
      "inviterLabel": "邀請人",
      "invitedEmailLabel": "受邀電子郵件",
      "expiresLabel": "有效期限",
      "acceptButton": "接受並加入團隊",
      "accepting": "加入中...",
      "acceptSuccess": "歡迎加入 {name}！",
      "goToTeams": "前往團隊空間",
      "invalidTitle": "邀請不可用",
      "wrongEmailHint": "請確認目前登入帳號的電子郵件與受邀信箱完全一致。",
      "statusExpired": "此邀請連結已過期。",
      "statusRevoked": "此邀請連結已被撤銷。",
      "statusAccepted": "此邀請已被接受。"
    }
  },
  "admin": {
    "accounts": {
      "deepSeekTemperatureCompat": "DeepSeek 溫度相容（百煉代理）",
      "deepSeekTemperatureCompatHint": "僅當此代理轉接百煉時開啟。DeepSeek 請求的 temperature 小於 0 時改為 0，達到或超過 2 時改為 1.99。關閉時原樣轉發。"
    },
    "groups": {
      "translationSettings": {
        "title": "翻譯引擎設定",
        "description": "設定由群組、部落格與文件中心共同使用的翻譯引擎（B 站 Index-Translate 或 OpenAI 相容 API）。"
      },
      "batchTranslate": {
        "button": "批次翻譯",
        "title": "批次自動翻譯群組",
        "description": "使用已設定的翻譯引擎，一鍵為所有群組補齊缺少的多語言名稱與說明。",
        "targetLocales": "目標語言",
        "selectAll": "全選",
        "clearSelection": "清除",
        "overwriteLabel": "覆寫現有譯文",
        "overwriteHint": "預設關閉，僅補齊缺漏語言以保留既有譯文；開啟後會重新翻譯並覆寫所選語言。",
        "start": "開始批次翻譯",
        "running": "批次翻譯中...",
        "progressCurrent": "正在翻譯「{name}」({current}/{total})...",
        "summaryTitle": "批次翻譯結果",
        "summaryTotal": "共處理 {total} 個群組",
        "statTranslated": "已翻譯",
        "statSkipped": "已略過",
        "statFailed": "失敗",
        "errorsTitle": "失敗明細",
        "completedSuccess": "批次翻譯完成：成功 {translated} 個，略過 {skipped} 個。",
        "completedWithErrors": "批次翻譯完成（部分失敗）：成功 {translated} 個，略過 {skipped} 個，失敗 {failed} 個。",
        "failed": "批次翻譯失敗，請檢查翻譯引擎設定後重試。"
      },
      "limitHours": "{hours}小時",
      "subscription": {
        "windowHours": "滾動突發視窗（小時）",
        "windowHoursHint": "設為 0 表示關閉。例如設為 5 小時可限制每 5 小時滾動突發用量（範圍 0–168 小時）。",
        "windowOff": "關閉",
        "windowHoursOption": "{hours} 小時",
        "windowHoursInvalid": "滾動視窗小時數必須為 0 到 168 之間的整數",
        "windowLimit": "滾動視窗限額（USD）",
        "windowLimitHint": "每個 {hours} 小時滾動視窗內允許消耗的最高額度，留空表示無限制。",
        "allowBalanceOverflow": "允許超額用量（錢包餘額溢出）",
        "allowBalanceOverflowHint": "當訂閱配額（滾動視窗/日/週/月限額）達到上限時，開啟「超額用量」的使用者將自動從預付錢包餘額扣費繼續請求，而不會收到 429 限流錯誤。",
        "extraUsageBadge": "支援超額用量"
      },
      "explicitPricing": {
        "deepseekToolsTitle": "DeepSeek 工具定價",
        "deepseekToolsHint": "涵蓋 Search、Fetch、OCR、TTS、ASR 五個工具端點。留空使用官方基準價，填 0 表示免費；Fetch 留空時預設繼承 Search 基準價。預設套用群組／使用者生效倍率（不含高峰倍率），也可開啟工具獨立倍率；通路或群組逐模型按次價卡可進一步覆蓋。",
        "deepseekToolsEnableHint": "選擇目前群組啟用哪些 DeepSeek 獨立工具端點。未勾選的工具不會在模型廣場顯示，且該群組的 /v1/tools/* 呼叫會直接拒絕。",
        "deepseekToolsSelectAll": "全選",
        "deepseekToolsDisableAll": "全部關閉",
        "deepseekToolsAllDisabledNotice": "目前群組已關閉全部 DeepSeek 獨立工具：模型廣場不再顯示工具項目，/v1/tools/* 請求將回傳 403。",
        "deepseekToolPreviewDisabled": "已關閉",
        "toolRateIndependent": "使用工具獨立倍率",
        "toolRateMultiplier": "工具獨立倍率",
        "deepseekSearchPricePer1k": "搜尋 Search 每千次基準價",
        "deepseekSearchPricePlaceholder": "預設 5",
        "deepseekFetchPricePer1k": "擷取 Fetch 每千次基準價",
        "deepseekFetchPricePlaceholder": "預設跟隨搜尋（未配則 5）",
        "ocrPricePer1kPages": "OCR 每千頁基準價",
        "ocrPricePlaceholder": "預設 1.5",
        "deepseekTtsPerMillionChars": "語音合成 TTS 每百萬字元基準價",
        "deepseekTtsPlaceholder": "預設 300（即每萬字元 3）",
        "deepseekAsrPerHour": "語音辨識 ASR 每小時基準價",
        "deepseekAsrPlaceholder": "預設 0.78",
        "deepseekToolPreviewTitle": "目前倍率實付單價預覽（{multiplier}x）",
        "deepseekToolPreviewFree": "免費",
        "deepseekToolPreviewInherited": "跟隨搜尋",
        "deepseekToolPreviewDefault": "預設",
        "invalidDeepseekToolPrice": "DeepSeek 工具價格與工具獨立倍率必須為非負數；留空使用基準預設價。",
        "searchProviderBaseUrl": "搜尋／擷取專用服務位址",
        "searchProviderBaseUrlPlaceholder": "留空則使用模型帳號的 base_url",
        "searchProviderApiKey": "搜尋／擷取專用 API Key",
        "searchProviderApiKeyPlaceholder": "留空則不修改；已設定時不會回顯",
        "searchProviderApiKeyConfigured": "已設定金鑰；留空表示保持不變",
        "searchProviderApiKeyClear": "清除已儲存的搜尋 Key"
      }
    },
    "subscriptions": {
      "window": "滾動視窗",
      "windowHoursLabel": "{hours}時",
      "resetQuotaSelectWindows": "請選擇要為 '{user}' 重置的配額視窗：",
      "resetRollingWindow": "重置滾動視窗",
      "resetRollingWindowHours": "重置滾動視窗（{hours} 小時）",
      "resetQuotaSelectAtLeastOne": "請至少選擇一個要重置的配額視窗",
      "resetQuotaHint": "所選視窗的已用額度將歸零並重新開始計時。",
      "extraUsageOn": "超額用量：已開啟",
      "extraUsageOff": "超額用量：未開啟",
      "autoRenewWaffo": "自動續費：Waffo",
      "autoRenewWaffoPastDue": "Waffo：扣款逾期",
      "autoRenewWaffoCanceling": "Waffo：到期取消",
      "autoRenewWaffoCanceled": "Waffo：已取消",
      "autoRenewWallet": "自動續費：錢包/綁卡",
      "autoRenewFailed": "續費失敗（{count}次）"
    },
    "channels": {
      "form": {
        "defaultPrices": "預設價格（未命中區間時使用）"
      }
    },
    "settings": {
      "emailProvider": {
        "label": "郵件服務商",
        "smtp": "SMTP",
        "resend": "Resend (HTTP API)",
        "smtpHint": "透過標準 SMTP 伺服器發送郵件。",
        "resendHint": "透過 Resend HTTP API 發送郵件，無需開放 SMTP 連接埠。"
      },
      "resend": {
        "title": "Resend 設定",
        "description": "設定 Resend HTTP API 以穩定發送交易型電子郵件",
        "apiKey": "Resend API Key",
        "apiKeyPlaceholder": "re_xxxxxxxxx",
        "apiKeyConfiguredPlaceholder": "已設定（留空以保留）",
        "apiKeyHint": "請在 Resend 主控台建立 API Key：",
        "apiKeyConfiguredHint": "API Key 已設定。留空以保留目前值，或前往管理：",
        "apiKeysLink": "Resend API Keys",
        "fromEmail": "寄件人電子郵件",
        "fromEmailPlaceholder": "noreply{'@'}mail.yourdomain.com",
        "fromEmailHint": "請使用已驗證網域的信箱（例如 noreply{'@'}mail.yourdomain.com），或使用 onboarding{'@'}resend.dev 進行沙盒測試。",
        "fromName": "寄件人名稱",
        "fromNamePlaceholder": "Sub2API",
        "fromNameHint": "可選，收件人看到的寄件人顯示名稱。",
        "replyTo": "回覆信箱（Reply-To）",
        "replyToPlaceholder": "support{'@'}yourdomain.com",
        "replyToHint": "可選，用於接收使用者回覆系統郵件的信箱地址。",
        "connectionSuccess": "Resend API 連線驗證成功",
        "failedToTest": "Resend API 連線驗證失敗",
        "broadcastSectionTitle": "群發廣播與子網域隔離（選填）",
        "broadcastSectionDescription": "建議為客戶廣播設定獨立子網域信箱（例如 news{'@'}news.yourdomain.com），避免行銷退訂或退信影響驗證碼與重設密碼等交易型郵件送達率；留空則沿用上方寄件人信箱。",
        "openBroadcastsLink": "前往客戶郵件廣播",
        "broadcastFromEmail": "廣播寄件人信箱",
        "broadcastFromEmailPlaceholder": "news{'@'}news.yourdomain.com",
        "broadcastFromEmailHint": "可選獨立子網域地址（例如 news{'@'}news.yourdomain.com），留空時自動回退至上方寄件人信箱。",
        "broadcastFromName": "廣播寄件人名稱",
        "broadcastFromNamePlaceholder": "Sub2API 產品動態",
        "broadcastFromNameHint": "可選廣播顯示名稱，留空時回退至上方寄件人名稱或網站名稱。",
        "broadcastReplyTo": "廣播回覆信箱（Reply-To）",
        "broadcastReplyToPlaceholder": "hello{'@'}yourdomain.com",
        "broadcastReplyToHint": "可選接收廣播回覆的信箱地址，留空時回退至上方回覆信箱。"
      },
      "testEmail": {
        "descriptionResend": "透過 Resend 發送測試郵件以驗證 API Key 與寄件人設定"
      },
      "payment": {
        "providerWaffo": "Waffo Pancake（MoR）",
        "field_taxCategory": "稅務類別",
        "field_environment": "執行環境",
        "field_allowPromotionCodes": "允許優惠碼",
        "field_webhookPublicKey": "Webhook 公鑰",
        "field_waffoMerchantIdHint": "在 Waffo 控制台取得的 Merchant ID（例如 MER_xxx）。",
        "field_waffoStoreIdHint": "在 Waffo 控制台取得的 Store ID（例如 STO_xxx）。",
        "field_waffoPrivateKeyHint": "用於簽署 Waffo API 請求的商戶 RSA 私鑰（支援 PEM 或 Base64 格式的 PKCS#8 / PKCS#1）。編輯時留空則保留已儲存的私鑰。",
        "field_waffoProductIdHint": "選填的 Waffo 商品 ID（例如 PROD_xxx）。留空時系統將按需自動建立或複用預設動態價格商品。",
        "field_waffoTaxCategoryHint": "Waffo MoR 全球稅務代算所使用的商品稅務類別（預設 saas）。",
        "field_waffoEnvironmentHint": "選擇 auto 自動匹配環境，或手動指定 prod（正式）/ test（測試）環境。",
        "field_waffoAllowPromotionCodesHint": "是否允許使用者在 Waffo 託管結帳頁輸入優惠碼（預設 false）。",
        "field_waffoWebhookPublicKeyHint": "選填的 Waffo 平台 RSA 公鑰（PEM 或 Base64），用於驗證 Webhook 簽章。留空時使用對應環境的內建平台公鑰。",
        "field_waffoApiBaseHint": "Waffo Pancake API 基礎網址，預設為 https://api.waffo.ai。",
        "waffoWebhookHint": "請在 Waffo 控制台將以下網址設定為 Webhook 端點，以便託管結帳完成後自動入帳：",
        "waffoGuideSummary": "透過 Waffo Pancake 託管結帳頁接收全球付款，並由 Waffo 作為 MoR 代理處理全球稅務。",
        "waffoGuideStep1": "在 Waffo 控制台取得並填寫 Merchant ID、Store ID 與商戶 RSA 私鑰。",
        "waffoGuideStep2": "將下方 Webhook 網址設定至 Waffo 控制台（如有自訂平台公鑰，可於上方填寫 Webhook 公鑰）。",
        "waffoGuideStep3": "選擇託管結帳頁的彈窗或跳轉模式；訂單以驗證通過的 Webhook 通知為準自動入帳。",
        "waffoGuideNote": "Waffo Pancake 採用 MoR（代理收款及稅務）模式，此渠道不支援自動 API 退款，請直接於 Waffo 控制台辦理退款。",
        "waffoRefundDisabledNote": "Waffo Pancake（MoR）退款需於 Waffo 控制台處理，自動退款開關已停用。"
      }
    },
    "emailBroadcasts": {
      "title": "郵件群發廣播",
      "description": "同步 Sub2API 客戶分群，並透過 Resend Broadcasts 發送新模型上線、產品更新與優惠活動通知。",
      "actions": {
        "emailSettings": "郵件設定",
        "openResendDashboard": "開啟 Resend 主控台",
        "refresh": "重新整理",
        "newBroadcast": "建立廣播"
      },
      "status": {
        "fromLabel": "廣播寄件人",
        "replyToLabel": "回覆信箱",
        "notConfigured": "未設定",
        "dedicatedDomainBadge": "已啟用獨立廣播寄件網域",
        "subdomainTipBadge": "建議子網域隔離",
        "subdomainTipHint": "目前與交易型郵件共用寄件地址。建議於郵件設定中指定獨立子網域（例如 news{'@'}news.yourdomain.com）以保護驗證碼郵件送達率。",
        "unsubscribedBadge": "已退訂 {count} 人"
      },
      "alerts": {
        "notConfiguredTitle": "尚未設定 Resend API Key",
        "notConfiguredDesc": "請先於郵件設定中填寫 Resend API Key 與已驗證的寄件人網域，再進行聯絡人同步或發送廣播。",
        "goToSettings": "前往郵件設定",
        "fullAccessTitle": "需要 Resend Full Access API Key",
        "fullAccessDesc": "Resend 廣播、分群與聯絡人介面需要 Full Access 權限的 API Key（僅傳送權限的金鑰無法存取）。請於 Resend 建立 Full Access 金鑰並在郵件設定中更新。",
        "openResendApiKeys": "開啟 Resend API Keys"
      },
      "tabs": {
        "broadcasts": "群發廣播",
        "directBatch": "Batch 直發（不佔通訊錄）",
        "segmentsSync": "客戶分群與同步"
      },
      "table": {
        "name": "廣播名稱",
        "subject": "郵件主旨",
        "segment": "目標分群",
        "status": "狀態",
        "time": "排程 / 發送時間",
        "actions": "操作",
        "untitled": "未命名廣播",
        "sentAt": "已發送",
        "scheduledAt": "已排程",
        "createdAt": "建立於",
        "emptyTitle": "尚無郵件廣播",
        "emptyDesc": "先同步客戶分群，即可建立並發送你的第一封廣播郵件。",
        "viewDetail": "檢視詳情",
        "sendNow": "立即發送",
        "schedule": "排程發送",
        "delete": "刪除"
      },
      "broadcastStatuses": {
        "draft": "草稿",
        "queued": "排隊中",
        "sending": "發送中",
        "sent": "已發送",
        "scheduled": "已排程",
        "cancelled": "已取消"
      },
      "composer": {
        "title": "建立郵件廣播",
        "starterTemplates": "快速起始範本",
        "templates": {
          "model_launch": "新模型上線通知",
          "product_update": "產品功能更新",
          "promo_offer": "限時儲值優惠活動"
        },
        "nameLabel": "廣播名稱",
        "namePlaceholder": "例如：Q2 新模型上線通知",
        "segmentLabel": "目標分群",
        "segmentPlaceholder": "選擇 Resend 客戶分群",
        "noSegmentsHint": "目前尚無可用分群。",
        "manageSegmentsLink": "前往建立或同步分群",
        "subjectLabel": "郵件主旨",
        "subjectPlaceholder": "輸入收件匣顯示的郵件主旨",
        "previewTextLabel": "摘要預覽文字",
        "previewTextPlaceholder": "收件匣列表顯示的簡短摘要（選填）",
        "senderOverridesToggle": "自訂寄件人覆寫（選填）",
        "fromEmailLabel": "寄件人信箱覆寫",
        "fromNameLabel": "寄件人名稱覆寫",
        "replyToLabel": "回覆信箱覆寫",
        "htmlContentLabel": "HTML 郵件內容",
        "htmlPlaceholder": "貼上或撰寫響應式 HTML 郵件內容...",
        "viewSplit": "分割檢視",
        "viewHtml": "HTML 原始碼",
        "viewPreview": "即時預覽",
        "mergeTagsLabel": "插入變數",
        "mergeTagFirstNameTitle": "插入收件人名字及預設回退文字",
        "mergeTagUnsubscribeTitle": "插入 Resend 一鍵退訂連結變數",
        "previewHeading": "沙盒即時預覽",
        "complianceNote": "系統會在每封廣播自動確保包含 List-Unsubscribe 標頭與合規的一鍵退訂頁尾連結。",
        "testPreviewLabel": "發送測試預覽郵件",
        "testPreviewPlaceholder": "admin{'@'}yourdomain.com",
        "sendTestPreview": "發送測試預覽",
        "sendingTest": "測試發送中...",
        "scheduleAtLabel": "排程發送時間",
        "saveDraft": "存為草稿",
        "scheduleSend": "排程發送",
        "sendNow": "立即發送",
        "saving": "儲存中...",
        "sending": "發送中...",
        "validationRequired": "請選擇目標分群，並填寫郵件主旨與 HTML 內容。",
        "validationTestEmail": "請輸入有效的測試預覽收件人信箱。",
        "validationScheduleTime": "請選擇有效的排程日期與時間。"
      },
      "detail": {
        "title": "廣播詳情",
        "from": "寄件人",
        "replyTo": "回覆信箱",
        "segment": "目標分群",
        "status": "狀態",
        "subject": "主旨",
        "previewText": "摘要預覽",
        "createdAt": "建立時間",
        "scheduledAt": "排程時間",
        "sentAt": "實際發送時間",
        "htmlPreview": "沙盒 HTML 預覽"
      },
      "confirmSend": {
        "title": "確認立即發送廣播",
        "message": "確認後將立即向目標分群內所有未退訂聯絡人排程投遞此廣播。",
        "segmentLabel": "目標分群",
        "subjectLabel": "郵件主旨",
        "confirmButton": "確認並立即發送"
      },
      "scheduleDialog": {
        "title": "排程發送草稿廣播",
        "message": "請選擇 Resend 預定發送此草稿廣播的日期與時間。",
        "datetimeLabel": "發送時間",
        "confirmButton": "確認排程發送"
      },
      "confirmDeleteBroadcast": {
        "title": "刪除廣播",
        "message": "確定要刪除廣播「{name}」嗎？此操作無法復原。"
      },
      "segments": {
        "title": "Resend 客戶分群",
        "description": "管理儲存於 Resend 帳戶中的受眾分群。",
        "createPlaceholder": "新分群名稱（例如：活躍開發者）",
        "createButton": "建立分群",
        "emptyTitle": "尚無分群",
        "emptyDesc": "在此建立分群，或於右側同步客戶時直接新建。",
        "copyId": "複製 ID",
        "copiedId": "已複製",
        "createdAt": "建立於",
        "delete": "刪除分群",
        "confirmDeleteTitle": "刪除分群",
        "confirmDeleteMessage": "確定要從 Resend 刪除分群「{name}」嗎？聯絡人仍會保留在 Resend，但會解除與此分群的關聯。"
      },
      "sync": {
        "title": "同步 Sub2API 客戶至分群",
        "description": "依條件篩選 Sub2API 活躍使用者，一鍵同步至 Resend 分群用於廣播。",
        "targetSegmentLabel": "目標分群",
        "modeExisting": "選擇現有分群",
        "modeCreateNew": "直接新建分群",
        "newSegmentNamePlaceholder": "例如：付費餘額客戶",
        "audienceFilterLabel": "受眾篩選條件",
        "filters": {
          "all_active": "全部活躍使用者",
          "positive_balance": "付費 / 正餘額使用者",
          "group": "指定群組使用者",
          "recent_active": "近期活躍使用者"
        },
        "groupLabel": "目標群組",
        "groupPlaceholder": "請選擇使用者群組",
        "daysLabel": "近幾天內活躍",
        "daysUnit": "天",
        "limitLabel": "單次同步上限",
        "limitHint": "每次同步的安全上限（1 至 5,000 位聯絡人）。",
        "previewButton": "預覽符合條件的使用者",
        "previewing": "預覽中...",
        "syncButton": "同步至 Resend 分群",
        "syncing": "同步中...",
        "unsubscribeNote": "已在 Resend 退訂的聯絡人狀態會嚴格保留，同步流程絕不會將其重新訂閱。",
        "previewMatchedCount": "共符合 {count} 位使用者",
        "previewSampleLabel": "符合範例信箱：",
        "freeTierWarning": "超過 Resend 免費方案上限（{limit} 位聯絡人）",
        "resultTitle": "同步結果摘要 — {segment}",
        "metrics": {
          "totalMatched": "總符合人數",
          "created": "新建聯絡人",
          "linkedExisting": "關聯既有",
          "preservedUnsubscribed": "保留退訂狀態",
          "skippedInvalid": "略過無效信箱",
          "failed": "失敗"
        },
        "errorsTitle": "部分同步錯誤（已去識別化）：",
        "validationTarget": "請選擇現有分群或輸入新分群名稱。",
        "validationGroup": "請為「指定群組使用者」篩選條件選擇一個群組。",
        "statusRunning": "背景同步中",
        "statusCompleted": "已完成",
        "statusFailed": "同步失敗",
        "statusCancelled": "已取消",
        "progressLabel": "已處理 {processed} / {total}",
        "cancelButton": "取消同步",
        "cancelling": "取消中...",
        "backgroundHint": "同步工作正在伺服器背景非同步執行，重新整理或離開頁面不會中斷，稍後返回即可查看進度。"
      },
      "directBatch": {
        "bannerTitle": "不佔 Resend 通訊錄額度 — 使用 Batch API 直發",
        "bannerDesc": "直接向篩選後的 Sub2API 使用者按每批 100 封分批直發，僅消耗 Resend 寄信額度（如 50,000 封/月），完全繞過 1,000 聯絡人上限。每封郵件自動附帶簽章的一鍵退訂連結與 RFC 8058 退訂標頭。",
        "audienceTitle": "1. 選擇目標受眾",
        "audienceDesc": "直接從資料庫篩選活躍使用者，已在站內退訂的信箱會自動略過。",
        "limitLabel": "本次發送上限",
        "limitHint": "單次任務安全上限（1 至 50,000 位收件人）。",
        "previewButton": "預覽收件人數",
        "previewing": "統計中...",
        "previewSummary": "預計發送 {eligible} 位使用者 · 分 {batches} 批提交（每批最多 {batchSize} 封）",
        "previewSkippedUnsub": "自動略過已退訂 {count} 人",
        "previewSkippedInvalid": "略過無效信箱 {count} 個",
        "composerTitle": "2. 編寫郵件並開始直發",
        "composerDesc": "支援收件人稱呼與一鍵退訂變數。建議先寄一封測試郵件給自己預覽，再啟動背景分批直發。",
        "launchButton": "啟動 Batch 分批直發",
        "launching": "啟動中...",
        "validationRequired": "請先填寫郵件主旨與 HTML 正文。",
        "confirmTitle": "確認啟動 Batch 分批直發",
        "confirmMessage": "確認後將啟動背景任務，透過 Resend Batch API 直接向符合條件的 Sub2API 使用者分批投遞（不佔用通訊錄聯絡人）。",
        "confirmAudienceLabel": "受眾篩選",
        "confirmEstimatedLabel": "預計發送人數",
        "confirmSubjectLabel": "郵件主旨",
        "confirmButton": "確認並開始發送",
        "progressTitle": "目前直發任務進度",
        "progressBatches": "批次 {completed} / {total}",
        "backgroundHint": "分批直發正在伺服器背景非同步執行，重新整理或離開此頁面都不會中斷發送。",
        "cancelButton": "停止發送",
        "cancelling": "正在停止...",
        "metrics": {
          "totalMatched": "目標發送數",
          "sent": "已發送",
          "failed": "失敗",
          "skippedUnsubscribed": "略過退訂",
          "skippedInvalid": "略過無效",
          "batches": "已完成批次"
        },
        "historyTitle": "最近 Batch 直發記錄",
        "historyEmpty": "目前伺服器工作階段尚無 Batch 直發記錄。",
        "historyColumns": {
          "campaign": "任務 / 主旨",
          "audience": "受眾",
          "progress": "發送進度",
          "status": "狀態",
          "startedAt": "開始時間"
        },
        "statusRunning": "背景發送中",
        "statusCompleted": "發送完成",
        "statusFailed": "發送失敗",
        "statusCancelled": "已取消",
        "errorsTitle": "部分批次錯誤（已脫敏）："
      },
      "toasts": {
        "loadFailed": "呼叫 Resend 廣播 API 失敗",
        "broadcastCreatedDraft": "廣播已存為草稿",
        "broadcastSent": "廣播已送出至傳送佇列",
        "broadcastScheduled": "廣播已成功排程",
        "broadcastDeleted": "廣播已刪除",
        "testSent": "測試預覽已寄送至 {email}（ID: {id}）",
        "segmentCreated": "已建立分群「{name}」",
        "segmentDeleted": "分群已刪除",
        "syncCompleted": "客戶同步完成（新建 {created}，關聯 {linked}）",
        "syncStarted": "背景聯絡人同步已啟動（共符合 {total} 位）",
        "syncCancelled": "聯絡人同步已取消",
        "directBatchStarted": "Batch 直發任務已啟動（共 {total} 人，分 {batches} 批）",
        "directBatchCompleted": "Batch 直發已完成（成功 {sent} 封，失敗 {failed} 封）",
        "directBatchCancelled": "Batch 直發任務已取消",
        "directBatchEmpty": "沒有符合該條件的有效收件人"
      }
    }
  },
  "keys": {
    "title": "API 金鑰"
  },
  "planOps": {
    "tags": {
      "recommended": "推薦",
      "popular": "熱門",
      "new": "新品"
    }
  },
  "availableChannels": {
    "pricing": {
      "videoPrice": "影片單價",
      "unitPerSecond": "/ 秒"
    }
  },
  "payment": {
    "methods": {
      "bepusdt_local": "USDT 鏈上支付",
      "waffo": "Waffo Pancake"
    },
    "qr": {
      "cryptoTitle": "USDT / USDC 支付",
      "cryptoHint": "請使用加密錢包掃碼，或點擊下方開啟收銀台完成支付",
      "renderFailed": "二維碼產生失敗",
      "openHere": "開啟支付頁面"
    },
    "errors": {
      "USDT_NETWORK_REQUIRED": "請先選擇 USDT 轉帳網路",
      "USDT_UNAVAILABLE": "目前網路的內建 USDT 收款暫不可用，請稍後再試"
    },
    "planCard": {
      "windowLimit": "突發視窗",
      "extraUsageSupported": "支援超額用量",
      "waffoAutoRenew": "Waffo 自動續費"
    },
    "admin": {
      "windowLimit": "突發視窗",
      "extraUsage": "超額用量",
      "extraUsageSupported": "支援",
      "extraUsageDisabled": "關閉",
      "waffoProductId": "Waffo 訂閱商品 ID（可選）",
      "waffoProductIdPlaceholder": "PRD_...（留空則走一次性付款）",
      "waffoProductIdHint": "填寫後，使用者透過 Waffo 結帳將直接關聯此 Waffo Pancake 週期訂閱商品並按週期自動扣款續費。"
    }
  },
  "subscriptionProgress": {
    "windowShort": "{hours}時"
  },
  "userSubscriptions": {
    "rollingWindow": "滾動突發視窗（{hours} 小時）",
    "extraUsageTitle": "超額用量（餘額溢出按量計費）",
    "extraUsageDesc": "當訂閱配額達到上限時，自動使用預付錢包餘額按量繼續計費，而不會觸發 429 限流中斷。",
    "extraUsageOn": "已開啟",
    "extraUsageOff": "已關閉",
    "extraUsageEnabled": "已開啟超額用量，超出訂閱限額後將自動使用錢包餘額繼續計費",
    "extraUsageDisabled": "已關閉超額用量",
    "extraUsageUpdateFailed": "更新超額用量設定失敗",
    "autoRenewTitle": "自動續費",
    "autoRenewOn": "已開啟",
    "autoRenewOff": "已關閉",
    "autoRenewWalletDesc": "到期前自動優先使用錢包餘額續費；若餘額不足且已綁定支付卡，將自動嘗試從綁卡扣款續費。",
    "autoRenewWaffoActive": "Waffo 自動續費",
    "autoRenewWaffoPastDue": "扣款逾期",
    "autoRenewWaffoCanceling": "週期結束後取消",
    "autoRenewWaffoDesc": "此訂閱由 Waffo 原生自動續費扣款，您可前往 Waffo 帳單入口管理支付方式或取消續費。",
    "manageInWaffoPortal": "前往 Waffo 入口管理",
    "autoRenewPlanLabel": "續費方案",
    "autoRenewEnabled": "已開啟自動續費",
    "autoRenewDisabled": "已關閉自動續費",
    "autoRenewUpdateFailed": "更新自動續費設定失敗",
    "waffoPortalOpenFailed": "開啟 Waffo 帳單入口失敗",
    "autoRenewLastError": "最近一次自動續費失敗：{error}"
  },
  "usdt": {
    "network": "轉帳網路",
    "scan": "用錢包掃描二維碼，或複製收款地址",
    "copy": "複製收款地址",
    "status": {
      "disabled": "未啟用",
      "healthy": "正常",
      "error": "異常"
    },
    "admin": {
      "confirm": "需要 {count} 個區塊確認",
      "block": "已核對區塊",
      "saved": "USDT 設定已儲存",
      "error": "載入或儲存 USDT 設定失敗"
    },
    "local": {
      "title": "BEpusdt 內建收款",
      "intro": "用固定地址接收 USDT，可用於餘額儲值與購買訂閱方案。系統直接讀取鏈上交易，無需獨立收銀台、錢包私鑰或助記詞。",
      "key": "請先在所有節點設定相同且固定的 TOTP_ENCRYPTION_KEY，用於加密節點憑證。",
      "watching": "仍在核對 {count} 筆訂單",
      "enable": "允許新訂單",
      "contract": "代幣合約",
      "solid": "僅接受已固化區塊中的成功轉帳",
      "receive": "專用收款地址",
      "keep": "節點已加密儲存，留空沿用",
      "tronKey": "可選，更新節點時需重新填寫",
      "hint": "一次儲存一個網路。關閉後仍會核對在途訂單，核對結束後可更換地址。節點必須支援主網事件查詢，請勿填寫區塊瀏覽器或收銀台網址。",
      "securityWarning": "純唯讀監聽模式：僅填寫公開收款地址。切勿貼上私鑰、助記詞或種子短語，也不要在其他收款或自動歸集系統中重複使用該地址。",
      "approve": "我已核對收款地址與主網，信任此節點，且該地址未用於其他收款系統或自動歸集。",
      "save": "儲存網路設定",
      "before": "1 USDT 抵 1 美元。下單後會加上不足 0.01 USDT 的識別尾數，尾數不計入餘額。請確保錢包支援按六位小數轉帳。",
      "exact": "錢包實際到帳金額（含識別尾數）",
      "copyAmount": "複製精確金額",
      "instruction": "僅從 {network} 轉入 USDT。二維碼僅包含地址。請一次轉入上方完整金額，手續費另付。少付、多付或拆分轉帳均無法自動入帳。",
      "confirmed": "已確認收款，正在處理訂單。請勿重複轉帳。",
      "review": "訂單處理失敗，請憑訂單編號與交易雜湊聯繫客服，切勿重複轉帳。",
      "waiting": "正在監聽鏈上到帳。已轉帳請勿重複付款或取消，關閉頁面後仍會繼續核對。",
      "expired": "請勿繼續轉帳。截止前已上鏈的付款仍會自動核對，請在「我的訂單」查看結果。",
      "resume": "查看收款碼",
      "unavailable": "這筆訂單已結束或暫時無法讀取，請在「我的訂單」核對後再付款。",
      "errors": {
        "USDT_BAD_ADDRESS": "請檢查主網收款地址及大小寫校驗。",
        "USDT_PROBE_FAILED": "驗證失敗。請檢查主網、節點憑證及事件查詢權限。",
        "USDT_NODE_REQUIRED": "請同時填寫 HTTPS 節點網址與對應的節點金鑰。",
        "USDT_NODE_INVALID": "節點格式無效，請使用主網 HTTPS 網址。",
        "USDT_CONFIG_CHANGED": "設定已變更，請重新整理後重試。",
        "USDT_IN_FLIGHT": "舊地址仍有待核對訂單，請稍後再更換。",
        "USDT_ADDRESS_CONFLICT": "該地址已用於直充，請改用獨立收款地址。",
        "USDT_KEY_REQUIRED": "請先設定固定的 TOTP_ENCRYPTION_KEY。",
        "USDT_NETWORK_REQUIRED": "請先選擇 USDT 轉帳網路。",
        "USDT_UNAVAILABLE": "目前網路的內建 USDT 收款暫不可用，請稍後再試。"
      }
    }
  },
  festival
}
