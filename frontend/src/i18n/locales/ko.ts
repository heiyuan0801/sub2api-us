// Public-facing Korean. Untranslated admin screens fall back to English.
import festival from './festival/ko'

export default {
  "publicSite": {
    "nav": {
      "homeLabel": "{siteName} 홈",
      "mainNavigation": "주 메뉴",
      "console": "콘솔",
      "models": "모델",
      "subscriptions": "구독 요금제",
      "quickStart": "빠른 시작",
      "helpCenter": "도움말 센터",
      "apiDocs": "API 문서",
      "enterConsole": "콘솔 열기",
      "login": "로그인",
      "register": "회원가입",
      "lightMode": "라이트 모드로 전환",
      "darkMode": "다크 모드로 전환",
      "openNavigation": "메뉴 열기",
      "closeNavigation": "메뉴 닫기",
      "switchLanguage": "언어 변경: {language}"
    },
    "footer": {
      "subtitle": "개발자와 팀을 위한 통합 API로 AI 모델에 연결하고, API 키와 사용량을 관리하세요.",
      "help": "도움말",
      "platform": "플랫폼",
      "agreements": "약관 및 정책",
      "contact": "문의하기",
      "usage": "사용량 조회",
      "copyright": "© {year} {siteName}. All rights reserved.",
      "notice": "AI 서비스를 책임 있게 이용하고 현지 법률과 플랫폼 이용약관을 준수하세요."
    },
    "auth": {
      "thirdPartyTitle": "다른 계정으로 계속하기",
      "thirdPartyHint": "인증 제공업체를 통한 안전한 인증",
      "welcomeDescription": "하나의 계정으로 AI 작업 공간을 관리하세요. API 키와 사용량을 확인하고 다양한 모델에 연결할 수 있습니다.",
      "recoveryTitle": "계정 접근 복구",
      "recoveryDescription": "등록된 이메일로 본인 인증을 한 뒤 새 비밀번호를 설정하여 다시 로그인하세요.",
      "passwordTab": "비밀번호",
      "passkeyTab": "패스키",
      "loginMethod": "로그인 방법 선택",
      "passkeyDescription": "등록된 패스키로 지문, 얼굴 인식 또는 기기 화면 잠금을 사용해 로그인하세요.",
      "registrationClosed": "회원가입이 중단되었습니다",
      "securityHint": "계정과 로그인 정보를 안전하게 관리하세요",
      "loginEyebrow": "로그인",
      "registerEyebrow": "회원가입",
      "recoveryEyebrow": "비밀번호 재설정",
      "or": "또는",
      "hidePassword": "비밀번호 숨기기",
      "showPassword": "비밀번호 표시",
      "loginHeading": "계정에 로그인",
      "loginSocialSubtitle": "외부 계정을 선택하거나 이메일과 비밀번호로 로그인하세요.",
      "loginEmailSubtitle": "이메일과 비밀번호로 로그인하세요.",
      "loginSubmit": "로그인",
      "registerHeading": "계정 만들기",
      "registerSocialSubtitle": "외부 계정을 선택하거나 이메일로 가입하세요.",
      "registerEmailSubtitle": "이메일로 계정을 만드세요.",
      "registerOAuthOnlySubtitle": "활성화된 외부 로그인 제공자로 가입하세요.",
      "registerOAuthOnlyNotice": "이메일 및 비밀번호 직접 가입이 비활성화되어 있습니다. 외부 계정을 선택하여 가입해 주세요.",
      "registerOAuthOnlyNoProviders": "외부 계정 전용 가입이 활성화되어 있지만 현재 사용 가능한 외부 로그인 제공자가 없습니다. 관리자에게 문의해 주세요.",
      "registerSubmit": "계정 만들기",
      "forgotHeading": "비밀번호 재설정",
      "forgotSubtitle": "계정에 등록된 이메일로 비밀번호를 재설정하세요.",
      "forgotSubmit": "재설정 이메일 보내기"
    },
    "market": {
      "home": "홈",
      "heading": "모델 마켓",
      "homeTitle": "하나의 API로 다양한 AI 모델 연결",
      "explore": "모델 살펴보기",
      "featured": "주요 모델",
      "featuredDescription": "사용 가능한 그룹의 모델과 요금을 비교하세요.",
      "overview": "제공업체별 모델",
      "overviewDescription": "모델 카탈로그에 등록된 제공업체를 확인하세요.",
      "availableModels": "사용 가능한 모델",
      "providers": "제공업체",
      "groups": "사용 가능한 그룹",
      "search": "모델, 제공업체 또는 그룹 검색",
      "type": "과금 방식",
      "allTypes": "모든 방식",
      "text": "토큰",
      "images": "이미지",
      "video": "동영상",
      "sort": "정렬 기준",
      "defaultSort": "그룹 요금 배율",
      "latest": "최신 등록순",
      "byName": "모델 이름",
      "byInputPrice": "입력 단가 낮은 순",
      "byOutputPrice": "출력 단가 낮은 순",
      "bySavings": "절감률 높은 순",
      "input": "입력 요금",
      "output": "출력 요금",
      "cache": "캐시 읽기 요금",
      "billing": "과금 방식",
      "details": "상세 보기",
      "priceNote": "카드에는 해당 그룹의 기본 요금이 표시됩니다. 다른 지원 그룹과 전체 과금 규칙은 상세 화면에서 확인하세요.",
      "offerCount": "그룹 요금 {count}개",
      "comparisonPriceNote": "표에는 일반 시간대의 요금이 표시됩니다. 전체 과금 규칙을 확인하려면 모델을 선택하세요.",
      "unitPrice": "단가",
      "originalPrice": "기본 요금",
      "discountedPrice": "할인 요금",
      "appliedPrice": "적용 요금",
      "scrollPrices": "가로로 밀어 모든 요금 보기"
    },
    "modelDetail": {
      "provider": "제공업체",
      "availableGroups": "사용 가능한 그룹",
      "apiDescription": "모델 ID와 엔드포인트를 복사해 클라이언트에 설정하세요.",
      "overviewTitle": "모델 개요",
      "overviewIntro": "그룹을 선택하여 요금과 과금 규칙을 확인하세요.",
      "pricingSummary": "기본 요금",
      "pricingSummaryHint": "선택한 그룹의 일반 시간대 기본 요금입니다. 전체 과금 규칙은 아래에서 확인하세요.",
      "fullPricing": "전체 과금 규칙",
      "pricingUnavailable": "요금 정보 없음",
      "perMillionTokens": "/ 100만 토큰",
      "requestUnitPrice": "요청당 단가",
      "groupInformation": "그룹 정보",
      "overview": "개요",
      "performance": "성능",
      "api": "API",
      "apiBase": "API 기본 URL",
      "modelId": "모델 ID",
      "dynamicBilling": "변동 요금",
      "copy": "{item} 복사"
    },
    "modelPage": {
      "breadcrumbLabel": "이동 경로",
      "breadcrumbPricing": "AI 모델 요금제",
      "heading": "{model} API 요금 및 게이트웨이",
      "saveVsOfficial": "공식 대비 {percent}% 절약",
      "seoTitle": "{model} API 요금",
      "seoTitleWithSavings": "{model} API 요금 — 공식 대비 {percent}% 절약",
      "seoDescription": "통합 API 게이트웨이로 {model}({provider})에 연결하세요. 투명한 토큰당 요금, 실시간 지연 시간 지표, 즉시 API 키 발급을 지원합니다.",
      "seoDescriptionWithPrice": "통합 API 게이트웨이에서 {model}({provider})을 입력 {input}/1M, 출력 {output}/1M 토큰부터 이용하세요. 실시간 TTFT/TPS 모니터링 및 제로 데이터 보존을 제공합니다.",
      "seoDescriptionWithSavings": "{model}({provider})을 공식 요금 대비 {percent}% 절약 — 통합 API 게이트웨이에서 입력 {input}/1M, 출력 {output}/1M 토큰부터 시작하세요.",
      "subtitle": "{model}({provider})의 공식 요금과 할인 요금, 라우팅 그룹별 단가, 실시간 지연 지표 및 즉시 사용 가능한 API 설정을 비교하세요.",
      "ctaPlayground": "Playground에서 테스트",
      "ctaGetKey": "API 키 발급",
      "ctaQuickstart": "빠른 시작 가이드",
      "pricingSectionTitle": "요금 및 그룹별 오퍼",
      "offersTableTitle": "사용 가능한 전체 그룹 요금",
      "offersTableHint": "{model}을(를) 지원하는 모든 라우팅 그룹의 실효 요율을 비교하세요.",
      "performanceSectionTitle": "실시간 성능 및 가용성",
      "apiSectionTitle": "빠른 API 설정",
      "apiSectionSubtitle": "게이트웨이 기본 URL과 모델 ID를 OpenAI SDK, Anthropic SDK, Claude Code, Codex CLI 또는 Cursor에 바로 적용하세요.",
      "curlExampleLabel": "cURL 예제",
      "copyCurl": "cURL 복사",
      "relatedTitle": "관련 AI 모델",
      "relatedSubtitle": "{siteName}의 다른 모델 요금과 실시간 성능을 비교해 보세요.",
      "notFoundTitle": "모델을 찾을 수 없습니다",
      "notFoundDescription": "공개 모델 카탈로그에서 \"{model}\"을(를) 찾을 수 없습니다. 이름이 변경되었거나 종료되었거나 로그인이 필요할 수 있습니다.",
      "backToCatalog": "모든 AI 모델 보기",
      "backToHome": "홈으로 돌아가기",
      "loadErrorTitle": "모델 요금을 불러올 수 없습니다",
      "loadErrorDescription": "현재 모델 카탈로그에 연결할 수 없습니다. 잠시 후 다시 시도해 주세요.",
      "pageLink": "요금 페이지",
      "openDedicatedPage": "{model} 전용 요금 페이지 열기"
    },
    "performance": {
      "range": "기간",
      "ranges": {
        "24h": "최근 24시간",
        "7d": "최근 7일",
        "30d": "최근 30일"
      },
      "autoRefresh": "자동 새로고침",
      "refresh": "지금 새로고침",
      "updatedAt": "{time}에 갱신됨",
      "allGroups": "모든 그룹",
      "group": "그룹",
      "tps": "TPS",
      "tpsHint": "초당 출력 토큰 수",
      "averageLatency": "평균 응답 시간",
      "latencyHint": "요청 시작부터 응답 완료까지",
      "successRate": "성공률",
      "successRateHint": "선택한 기간 및 그룹 기준",
      "averageTtft": "평균 첫 토큰 응답 시간",
      "groupTitle": "그룹별 성능",
      "groupDescription": "평균 응답 시간, TTFT, TPS 및 성공률",
      "latencyTitle": "지연 시간 추이 ({range})",
      "latencyDescription": "평균 첫 토큰 응답 시간",
      "availabilityTitle": "가용률 ({range})",
      "availabilityDescription": "성공률은 모니터링 설정에서 제외한 오류를 포함하지 않으며, 집계에는 현재 시간 구간도 포함됩니다.",
      "incidents": "이상이 발생한 시간 구간 {count}개",
      "failures": "실패한 요청 {count}건",
      "abnormal": "이상이 발생한 시간 구간",
      "noData": "데이터 없음",
      "loading": "성능 데이터를 불러오는 중…",
      "loadError": "성능 데이터를 불러오지 못했습니다",
      "retry": "다시 시도"
    },
    "models": {
      "filter": "필터",
      "searchLabel": "모델 검색",
      "searchPlaceholder": "모델 검색…",
      "title": "모델",
      "subtitle": "AI 모델을 탐색하고 비교하여 적합한 모델을 선택하세요",
      "priceDescription": "요금 안내",
      "allProviders": "모든 제공업체",
      "modelCount": "모델 {count}개",
      "groupCount": "그룹 {count}개",
      "exportCsv": "CSV 내보내기",
      "exportCsvLabel": "현재 표시된 모델을 CSV로 내보내기",
      "rate": "요금 배율",
      "viewMode": "모델 보기 방식",
      "cardView": "카드 보기",
      "tableView": "표 보기",
      "clearFilters": "필터 해제",
      "copyName": "모델 이름 복사",
      "copyNameLabel": "{model} 모델 이름 복사",
      "priceDetails": "요금 상세 보기",
      "priceDetailsLabel": "{model} 요금 상세 보기",
      "mediaPriceLabel": "일반 시간대 단가",
      "tokenPriceLabel": "일반 시간대 100만 토큰당 입력 및 출력 요금",
      "tieredPricing": "컨텍스트 길이별 요금",
      "timePricing": "시간대별 요금",
      "subscription": "구독",
      "exclusive": "전용",
      "priceNote": "카드에는 일반 시간대의 기본 요금이 표시됩니다. 모델을 선택하면 캐시, 컨텍스트 길이별, 시간대별 요금을 확인할 수 있습니다.",
      "filterModels": "모델 필터링",
      "closeFilters": "필터 닫기",
      "provider": "제공업체",
      "group": "그룹",
      "allGroups": "모든 그룹",
      "baseContextPrice": "이 그룹에는 기본 컨텍스트 요금이 적용됩니다.",
      "allRates": "모든 요금 배율",
      "resetFilters": "필터 초기화",
      "showModels": "모델 {count}개 보기",
      "modelDetails": "모델 상세 정보",
      "closeDetails": "모델 상세 닫기",
      "imageBilling": "이미지당 과금",
      "videoBilling": "동영상 과금",
      "requestBilling": "요청당 과금",
      "tokenBilling": "사용량 기반 과금",
      "inputLabel": "입력",
      "outputLabel": "출력",
      "csv": {
        "provider": "제공업체",
        "model": "모델",
        "group": "그룹",
        "billingMode": "과금 방식",
        "effectiveRate": "적용 요금 배율",
        "inputPrice": "채널 입력 요금 USD/토큰",
        "outputPrice": "채널 출력 요금 USD/토큰",
        "cacheWritePrice": "채널 캐시 쓰기 요금 USD/토큰",
        "cacheReadPrice": "채널 캐시 읽기 요금 USD/토큰",
        "requestPrice": "채널 요청당 요금 USD",
        "pricing": "전체 채널 요금 JSON",
        "longContextBasis": "긴 컨텍스트 과금 기준",
        "timePricing": "시간대별 요금 JSON",
        "peakPricing": "피크 시간대 요금 JSON",
        "officialPricing": "공식 참고 요금 JSON"
      }
    },
    "subscriptionPlans": {
      "documentTitle": "구독 요금제",
      "eyebrow": "구독 플랜",
      "heading": "구독 요금제 및 포함 모델",
      "subtitle": "월간 또는 롤링 한도 AI API 구독 플랜을 선택하고, 포함된 모든 모델과 실제 차감 단가를 한눈에 확인하세요.",
      "plansCountBadge": "{count}개 플랜",
      "modelsCountBadge": "{count}개 모델",
      "browsePaygCta": "종량제 모델 보기",
      "manageSubscriptionsCta": "내 구독 관리",
      "getStartedCta": "무료로 시작하기",
      "loadErrorTitle": "구독 요금제를 불러올 수 없습니다",
      "loadErrorDescription": "네트워크 연결을 확인한 뒤 다시 시도해 주세요.",
      "retry": "다시 시도",
      "emptyTitle": "등록된 구독 요금제가 아직 없습니다",
      "emptyDescription": "구독 요금제를 준비 중입니다. 지금 바로 모델 마켓에서 종량제 모델과 실시간 할인 단가를 확인하실 수 있습니다.",
      "disabledTitle": "구독 기능이 현재 비활성화되어 있습니다",
      "disabledDescription": "잔액 충전 방식의 종량제 API를 즉시 이용하실 수 있습니다.",
      "offBadge": "{percent}% 할인",
      "approxCny": "약 ¥{amount}",
      "validityDay": "{count}일",
      "validityDays": "{count}일",
      "validityWeek": "주",
      "validityMonth": "월",
      "validityYear": "년",
      "quotaHeading": "한도 및 배율",
      "rollingWindowLabel": "롤링 한도",
      "rollingWindowValue": "{limit} / {hours}시간",
      "dailyLimitLabel": "일일 한도",
      "weeklyLimitLabel": "주간 한도",
      "monthlyLimitLabel": "월간 한도",
      "unlimitedQuota": "무제한",
      "deductionRateLabel": "그룹 배율",
      "peakRateBadge": "피크 ×{rate} ({start}–{end})",
      "extraUsageBadge": "초과 시 잔액 자동 전환",
      "autoRenewBadge": "자동 갱신 지원",
      "multiModelBadge": "멀티 모델 풀",
      "includedModelsHeading": "포함 모델 ({count})",
      "viewModelPricing": "단가 보기",
      "moreModels": "+{count}개 더보기",
      "modelsByGroupFallback": "이 구독 그룹에 라우팅된 모든 활성 모델이 포함됩니다.",
      "subscribeNowCta": "지금 구독하기",
      "signUpToSubscribeCta": "가입 후 구독하기",
      "contactToSubscribeCta": "지원팀 문의",
      "matrixHeading": "포함 모델 및 구독 차감 단가",
      "matrixSubtitle": "모든 API 호출은 아래 적용 단가로 구독 한도에서 차감됩니다. 공식 가격과 직접 비교해 보세요.",
      "allPlansTab": "전체 플랜",
      "searchPlaceholder": "모델, 제공자 또는 플랜 검색...",
      "searchLabel": "포함 모델 검색",
      "allProviders": "전체 제공자",
      "clearFilters": "필터 초기화",
      "colModel": "모델",
      "colProvider": "제공자",
      "colPlans": "포함 플랜",
      "colSubscriptionRate": "구독 차감 단가",
      "colOfficialPrice": "공식 참고가",
      "colSavings": "절감률",
      "inputShort": "입력",
      "outputShort": "출력",
      "cacheShort": "캐시",
      "perMillionUnit": "/ 1M",
      "saveBadge": "-{percent}%",
      "noMatchingModelsTitle": "조건에 맞는 모델이 없습니다",
      "noMatchingModelsDesc": "검색어를 지우거나 다른 플랜 또는 제공자를 선택해 보세요.",
      "matrixFootNote": "구독 한도는 USD 기준으로 계산되며 플랜별 그룹 배율 및 모델별 개별 단가가 적용됩니다. 공식 참고가는 비교용입니다."
    }
  },
  "publicHome": {
    "documentTitle": "홈",
    "siteSubtitle": "AI API 게이트웨이 플랫폼",
    "announcement": {
      "newModel": "새 모델",
      "label": "새 모델 {model} 살펴보기",
      "unifiedApi": "하나의 API",
      "simplifyDevelopment": "AI 애플리케이션 개발을 더 간편하게"
    },
    "hero": {
      "title": "단 하나의 API로",
      "subtitle": "세계의 주요 모델과 연결하세요",
      "description": "통합 API로 주요 AI 모델을 사용하세요. 연동 설정에 드는 시간을 줄이고 아이디어를 구현하는 데 집중할 수 있습니다."
    },
    "actions": {
      "dashboard": "콘솔 열기",
      "getStarted": "시작하기",
      "documentation": "문서"
    },
    "getStarted": {
      "title": "{siteName} 시작하기",
      "description": "API 키를 만들고 애플리케이션에서 원하는 모델을 호출하세요."
    },
    "services": {
      "eyebrow": "개발자를 위한 설계",
      "title": "개발에 필요한 모든 기능",
      "description": "모델 연결부터 사용량 관리까지, 아이디어를 구현하는 데 필요한 기능을 제공합니다",
      "unifiedApi": {
        "title": "통합 API 연결",
        "description": "익숙한 API 형식으로 하나의 게이트웨이를 통해 여러 모델 제공업체에 연결하여 연동 작업을 줄이세요."
      },
      "modelSelection": {
        "title": "유연한 모델 선택",
        "description": "대화, 코딩, 창작 등 계정에서 사용할 수 있는 모델 중 목적에 맞게 선택하세요."
      },
      "usage": {
        "title": "사용량 한눈에 보기",
        "description": "콘솔에서 요청 수, 토큰 사용량, 상세 비용을 확인하세요."
      },
      "costs": {
        "title": "명확한 비용 관리",
        "description": "모델 요금, 실제 사용량, 계정 한도를 바탕으로 애플리케이션 요청을 계획하세요."
      },
      "keys": {
        "title": "용도별 API 키",
        "description": "권한과 한도를 설정한 API 키를 생성하고 관리하여 애플리케이션 접근을 제어하세요."
      },
      "multimodal": {
        "title": "멀티모달 경험 구현",
        "description": "텍스트, 이미지 등 지원 모델의 다양한 기능을 제품에 활용하세요."
      }
    },
    "quickstart": {
      "eyebrow": "빠른 시작",
      "title": "몇 줄의 코드로 연결",
      "description": "익숙한 작업 방식을 유지하면서 세 단계로 애플리케이션에 AI를 추가하세요",
      "dashboard": {
        "title": "콘솔 열기",
        "description": "계정을 확인하고 AI 서비스 관리를 시작하세요."
      },
      "register": {
        "title": "계정 만들기",
        "description": "가입한 뒤 콘솔에서 모델과 요청을 관리하세요."
      },
      "login": {
        "title": "계정에 로그인",
        "description": "로그인하여 콘솔에서 모델과 요청을 관리하세요."
      },
      "createKey": {
        "title": "API 키 만들기",
        "description": "전용 키를 만들고 권한과 사용 한도를 설정하세요."
      },
      "connectApp": {
        "title": "애플리케이션 연결",
        "description": "엔드포인트와 키를 설정한 뒤 계정에서 사용할 수 있는 모델을 선택하세요."
      },
      "apiEndpoint": "API 엔드포인트",
      "copyEndpoint": "API 엔드포인트 복사"
    },
    "examples": {
      "protocolsLabel": "API 프로토콜 예제",
      "protocols": {
        "chat": "Chat",
        "responses": "Responses",
        "claude": "Claude",
        "gemini": "Gemini"
      },
      "request": "요청",
      "response": "응답",
      "copy": "복사",
      "copied": "복사됨",
      "copyRequest": "요청 예제 복사",
      "requestCopied": "요청 예제를 복사했습니다",
      "requestLabel": "요청 형식 예제",
      "responseLabel": "응답 형식 예제",
      "example": "예제",
      "note": "형식을 보여 주는 예제입니다. 키와 모델 ID를 본인의 값으로 바꾸세요.",
      "prompt": "안녕하세요!",
      "reply": "안녕하세요! 무엇을 도와드릴까요?"
    },
    "applications": {
      "eyebrow": "아이디어를 현실로",
      "title": "하나의 플랫폼, 다양한 가능성",
      "description": "일상 업무부터 새로운 제품까지 다양한 활용 방법을 살펴보세요",
      "chat": {
        "title": "AI 대화",
        "description": "자연스러운 대화를 위한 어시스턴트, 고객 지원, 지식 도구를 구축하세요."
      },
      "coding": {
        "title": "소프트웨어 개발",
        "description": "코드 생성, 이해, 디버깅을 지원받아 개발 속도를 높이세요."
      },
      "writing": {
        "title": "콘텐츠 제작",
        "description": "글쓰기, 번역, 내용 정리의 도움을 받아 아이디어를 초안으로 완성하세요."
      },
      "images": {
        "title": "이미지 제작",
        "description": "사용 가능한 이미지 모델로 아이디어를 시각 콘텐츠로 표현하세요."
      },
      "analysis": {
        "title": "데이터 분석",
        "description": "복잡한 정보를 요약하고 세부 내용을 추출하며 데이터를 해석하세요."
      }
    },
    "capabilities": {
      "label": "플랫폼 기능",
      "unifiedApi": {
        "title": "한 번의 연결",
        "description": "주요 API 프로토콜 지원"
      },
      "models": {
        "title": "모델 선택",
        "description": "목적에 맞는 사용 가능 모델 선택"
      },
      "usage": {
        "title": "명확한 사용량",
        "description": "요청과 비용 확인"
      },
      "control": {
        "title": "통합 관리",
        "description": "키와 한도를 한곳에서 관리"
      }
    }
  },
  "modelPlaza": {
    "title": "모델 광장",
    "description": "그룹별로 사용 가능한 모델과 요금을 확인하세요",
    "loading": "불러오는 중…",
    "empty": "표시할 그룹이 없습니다",
    "loadFailed": "모델 광장을 불러오지 못했습니다",
    "noSearchResult": "일치하는 모델이 없습니다",
    "anonymousHint": "공개 모델만 표시 중입니다. 로그인하면 추가 플래그십 모델, 전용 그룹 및 개인별 요금을 이용할 수 있습니다.",
    "filters": {
      "platformLabel": "플랫폼",
      "groupLabel": "그룹",
      "allGroups": "전체 그룹",
      "rateLabel": "요금 배율",
      "allRates": "전체 배율",
      "modelLabel": "모델",
      "searchPlaceholder": "모델 검색",
      "all": "전체",
      "resetFilters": "필터 초기화",
      "clearFilters": "필터 지우기",
      "autoRelaxedHint": "충돌하는 필터가 자동으로 전체로 초기화되었습니다"
    },
    "badges": {
      "exclusive": "전용",
      "subscription": "구독"
    },
    "detail": {
      "noModels": "이 그룹에 설정된 모델이 없습니다",
      "noPricing": "요금이 설정되지 않았습니다",
      "peakNote": "피크 시간대 {window}: 요금 배율 ×{multiplier}",
      "independentRateItemImage": "이미지 ×{multiplier}",
      "independentRateItemVideo": "동영상 ×{multiplier}",
      "independentRateItemTool": "도구 ×{multiplier}",
      "independentRateNote": "독립 과금 배율: {items} (고정 배율로 그룹 또는 개인 배율을 따르지 않습니다)",
      "longContextDisabledNote": "이 그룹은 긴 컨텍스트의 구간별 과금이 비활성화되어 있습니다. 임계값을 넘는 요청도 기본 구간 요금으로 과금되며, 공식 구간별 요금은 참고용입니다"
    },
    "table": {
      "model": "모델",
      "input": "입력",
      "output": "출력",
      "cache": "캐시",
      "cacheWrite": "쓰기",
      "cacheRead": "읽기",
      "cacheWriteShort": "쓰기",
      "cacheReadShort": "읽기",
      "tierHint": "전체 컨텍스트(입력 + 캐시 쓰기 + 캐시 읽기)에 해당하는 구간의 단가로 요청 전체가 과금됩니다",
      "tierHintMarginal": "임계값을 넘는 부분에만 이 구간의 단가가 적용됩니다. 출력 요금은 변하지 않습니다",
      "reasoningMultiplierBadge": "{effort} ×{multiplier}",
      "reasoningMultiplierHint": "전달된 추론 강도가 {effort}인 경우 요청 요금과 사용 한도 차감량에 {multiplier}배가 적용됩니다. 설정하지 않은 강도는 1배입니다",
      "marginalBadge": "초과분만 구간별 과금",
      "timePricingHint": "이 시간대({timezone} 기준)의 요청은 {rate}x로 과금됩니다(기본 배율 {base} × 시간대 배율 {multiplier})",
      "timePricingHintWeekdays": "평일(월~금)에만 이 시간대({timezone} 기준)의 요청은 {rate}x로 과금됩니다(기본 배율 {base} × 시간대 배율 {multiplier}). 주말에는 일반 요금이 적용됩니다",
      "timePricingHintPeak": ". 이 배율에는 피크 배율이 포함되지 않으며, 피크 시간대 {window}와 겹치는 시간에는 ×{multiplier}가 추가로 적용됩니다",
      "timePricingRowHint": "이 시간대({timezone} 기준)의 요청에는 이 행의 요금이 적용됩니다",
      "timePricingRowHintWeekdays": "평일(월~금)에만 이 시간대({timezone} 기준)의 요청에 이 행의 요금이 적용됩니다. 주말에는 일반 요금이 적용됩니다",
      "timePricingRowHintPeak": ". 이 행의 요금에는 피크 배율이 포함되지 않습니다. 피크 시간대 {window}와 겹치는 시간에는 ×{multiplier}가 추가로 적용됩니다",
      "timePricingPeak": "피크",
      "timePricingWeekdays": "평일",
      "timePricingRateHint": "적용 요금 배율 {rate} × 시간대 배율 {multiplier}",
      "paidPrice": "적용 요금(할인 후)",
      "officialPrice": "공식 요금",
      "rate": "요금 배율",
      "unitPerMillion": "$ / 100만 토큰",
      "unitPerMillionCny": "¥ / 100만 토큰",
      "unitPerMillionNeutral": "/ 100만 토큰",
      "perUnitRequest": "/ 요청",
      "perUnitImage": "/ 장",
      "perUnitVideo": "/ 초",
      "perUnitPage": "/ 페이지",
      "perUnitMillionChars": "/ 100만 자",
      "perUnitHour": "/ 시간",
      "perRequest": "요청당",
      "perImage": "이미지당",
      "perVideo": "초당 과금",
      "perTool": "도구 과금",
      "billingLabel": "청구 ID",
      "toolSearch": "웹 및 이미지 검색",
      "toolFetch": "웹 페이지 가져오기",
      "toolOcr": "문서 OCR",
      "toolTts": "음성 합성 TTS",
      "toolAsr": "음성 인식 ASR",
      "customReference": "사용자 지정가",
      "customReferenceHint": "이 그룹은 해당 모델에 사용자 지정 가격을 설정했습니다. 참고 열에 사용자 지정 기본 가격이 표시되며 긴 컨텍스트 구간은 공식 설정을 따릅니다.",
      "copyModelId": "모델 ID {model} 복사"
    },
    "nav": {
      "login": "로그인",
      "backToDashboard": "콘솔로 돌아가기"
    }
  },
  "pagination": { "previous": "이전 페이지", "next": "다음 페이지" },
  "common": {
    "loading": "불러오는 중…",
    "submitting": "제출 중…",
    "justNow": "방금",
    "peakRateTooltip": "피크 시간대: {window}",
    "peakRateImageNote": ". 토큰 단위로 과금되는 이미지 토큰에도 적용되며, 이미지 단위 과금에는 적용되지 않습니다",
    "save": "저장",
    "saved": "저장했습니다",
    "deleted": "삭제했습니다",
    "cancel": "취소",
    "delete": "삭제",
    "edit": "수정",
    "create": "만들기",
    "apply": "적용",
    "clear": "지우기",
    "creating": "만드는 중…",
    "required": "필수",
    "sending": "보내는 중…",
    "tryAgain": "다시 시도해 주세요",
    "update": "업데이트",
    "confirm": "확인",
    "reset": "초기화",
    "search": "검색",
    "filter": "필터",
    "export": "내보내기",
    "import": "가져오기",
    "actions": "작업",
    "status": "상태",
    "name": "이름",
    "email": "이메일",
    "password": "비밀번호",
    "submit": "제출",
    "back": "뒤로",
    "next": "다음",
    "yes": "예",
    "no": "아니요",
    "all": "전체",
    "none": "없음",
    "selectAll": "전체 선택",
    "noData": "데이터 없음",
    "expand": "펼치기",
    "collapse": "접기",
    "success": "성공",
    "error": "오류",
    "critical": "심각",
    "warning": "경고",
    "info": "정보",
    "active": "활성",
    "inactive": "비활성",
    "more": "더 보기",
    "close": "닫기",
    "toggleMenu": "메뉴 전환",
    "userMenu": "사용자 메뉴",
    "pageNotFound": "페이지를 찾을 수 없습니다",
    "enabled": "활성화됨",
    "disabled": "비활성화됨",
    "total": "합계",
    "balance": "잔액",
    "availableBalance": "사용 가능 잔액",
    "frozenBalance": "동결 잔액",
    "totalBalance": "총잔액",
    "available": "사용 가능",
    "copiedToClipboard": "클립보드에 복사했습니다",
    "copied": "복사됨",
    "copyFailed": "복사하지 못했습니다",
    "verifying": "확인 중…",
    "processing": "처리 중…",
    "contactSupport": "고객 지원 문의",
    "add": "추가",
    "invalidEmail": "올바른 이메일 주소를 입력하세요",
    "optional": "선택 사항",
    "selectOption": "옵션 선택",
    "selectKeyboardHint": "↑↓ 선택 · Enter 확인 · Esc 닫기",
    "sortAscending": "오름차순",
    "sortDescending": "내림차순",
    "todayUsed": "오늘 사용량",
    "quickRecharge": {
      "heading": "빠른 실행",
      "online": "충전",
      "redeemCode": "코드 교환",
      "billing": "주문 내역",
    },
    "searchPlaceholder": "검색…",
    "noOptionsFound": "일치하는 옵션이 없습니다",
    "noGroupsAvailable": "사용 가능한 그룹이 없습니다",
    "unknownError": "알 수 없는 오류가 발생했습니다",
    "saving": "저장 중…",
    "selectedCount": "({count}개 선택됨)",
    "refresh": "새로고침",
    "autoRefresh": {
      "title": "자동 새로고침",
      "enable": "자동 새로고침 사용",
      "countdown": "{seconds}초 후 자동 새로고침",
      "seconds": "{n}초"
    },
    "view": "보기",
    "settings": "설정",
    "chooseFile": "파일 선택",
    "upload": "업로드",
    "remove": "삭제",
    "noFileSelected": "선택한 파일 없음",
    "selectedFile": "선택됨: {name}",
    "fileReadFailed": "파일을 읽지 못했습니다",
    "selectImageFile": "이미지 파일을 선택하세요",
    "fileTooLargeKb": "파일이 너무 큽니다({size} KB). 최대 크기는 {max} KB입니다",
    "copy": "복사",
    "notAvailable": "해당 없음",
    "now": "지금",
    "today": "오늘",
    "tomorrow": "내일",
    "unknown": "알 수 없음",
    "minutes": "분",
    "time": {
      "never": "없음",
      "justNow": "방금",
      "minutesAgo": "{n}분 전",
      "hoursAgo": "{n}시간 전",
      "daysAgo": "{n}일 전",
      "countdown": {
        "daysHours": "{d}일 {h}시간",
        "hoursMinutes": "{h}시간 {m}분",
        "minutes": "{m}분",
        "withSuffix": "해제까지 {time}"
      }
    }
  },
  "docs": {
    "title": "문서",
    "adminTitle": "문서 관리",
    "console": "콘솔",
    "categories": "카테고리",
    "onThisPage": "이 페이지의 내용",
    "search": "문서 검색",
    "searchPlaceholder": "전체 문서 검색",
    "searchHint": "제목, 본문, 코드 예제를 검색할 수 있습니다.",
    "noResults": "일치하는 문서가 없습니다",
    "notFound": "이 문서를 사용할 수 없습니다",
    "empty": "아직 공개된 문서가 없습니다",
    "unavailable": "현재 사이트 모드에서는 문서 접근이 제한됩니다",
    "loadFailed": "문서를 불러오지 못했습니다",
    "retry": "다시 시도",
    "back": "문서로 돌아가기",
    "public": "공개",
    "authenticated": "로그인 사용자",
    "previous": "이전",
    "next": "다음",
    "more": "계속 읽기",
    "copy": "복사",
    "copied": "복사됨",
    "copyFailed": "복사 실패",
    "note": "참고",
    "tip": "팁",
    "important": "중요",
    "warning": "경고",
    "caution": "주의",
    "articles": "문서 목록",
    "categoryTranslateAll": "모든 카테고리 자동 번역",
    "categoryI18nTitle": "다국어 카테고리 이름",
    "categoryI18nHint": "비워 두면 기본 카테고리 이름이 표시됩니다.",
    "categoryAutoTranslate": "자동 번역",
    "categoryTranslating": "번역 중...",
    "categoryTranslateProgress": "카테고리 번역 중 ({current}/{total})...",
    "categoryTranslateSuccess": "카테고리 번역이 채워졌습니다. 저장하여 적용하세요.",
    "categoryTranslateFailed": "카테고리 번역에 실패했습니다. 번역 설정을 확인하고 다시 시도하세요.",
    "categoryTranslateAllSuccess": "카테고리 번역 완료: {translated}개 업데이트, {skipped}개 건너뜀.",
    "categoryTranslateAllWithErrors": "카테고리 번역 완료(오류 포함): {translated}개 업데이트, {skipped}개 건너뜀, {failed}개 실패.",
    "translation": {
      "title": "문서 다국어 번역",
      "hint": "설정된 번역 엔진(Bilibili 또는 OpenAI 호환 API)을 사용하여 제목, 요약, SEO 항목 및 Markdown 본문을 백그라운드에서 번역합니다. 원본이 게시되면 번역본도 함께 공개됩니다.",
      "settings": "번역 엔진 설정",
      "source": "원본 언어",
      "queue": "번역 대기열에 추가",
      "queueing": "요청 중...",
      "selectAll": "전체 선택",
      "selectNone": "선택 해제",
      "missing": "미번역",
      "queued": "대기 중",
      "running": "번역 중",
      "ready": "준비됨",
      "live": "게시됨",
      "stale": "원본 변경됨",
      "failed": "실패",
      "retrying": "재시도 대기",
      "open": "번역 보기",
      "statusFailed": "번역 상태를 불러오지 못했습니다.",
      "queuedToast": "번역 작업이 대기열에 추가되었습니다. 백그라운드에서 실행됩니다.",
      "availableLanguages": "다른 언어로 읽기"
    }
  },
  "home": {
    "viewOnGithub": "GitHub에서 보기",
    "viewDocs": "문서 보기",
    "docs": "문서",
    "switchToLight": "라이트 모드로 전환",
    "switchToDark": "다크 모드로 전환",
    "dashboard": "대시보드",
    "login": "로그인",
    "getStarted": "시작하기",
    "goToDashboard": "대시보드로 이동"
  },
  "operations": {
    "sourceQuestion": "어떤 경로로 저희를 알게 되셨나요?",
    "optional": "선택",
    "noSourceSelected": "응답하지 않음",
    "sourceNote": "알게 된 경로를 입력하세요",
    "sourceLabels": {
      "google": "Google 검색",
      "bing": "Bing 검색",
      "friend": "친구 추천",
      "blog_forum": "블로그 / 기술 포럼",
      "other": "기타",
      "unknown": "미응답"
    },
    "notifications": "알림 센터",
    "notificationHistory": "모든 알림 보기",
    "notificationPreferences": "그룹 알림 구독",
    "notificationPreferencesHint": "출시, 판매 종료 및 가격 변경 알림을 받을 잔액 결제 또는 구독 그룹을 선택하세요. 받은 알림은 계속 확인할 수 있습니다.",
    "subscribed": "구독 중",
    "unsubscribed": "구독 해제",
    "noAvailableGroups": "구독할 수 있는 그룹이 없습니다.",
    "subscriptionGroup": "구독 그룹",
    "standardBalanceGroup": "표준 잔액 결제 그룹",
    "notificationGroup": "그룹",
    "groupPreferencesPartial": "일부 그룹을 불러오지 못했습니다.",
    "clearGroupFilter": "그룹 필터 지우기",
    "kind": {
      "price_increase": "가격 인상",
      "price_decrease": "가격 인하",
      "new_plan": "새 요금제",
      "plan_unlisted": "요금제 판매 종료",
      "new_group": "새 그룹",
      "group_unlisted": "그룹 판매 종료",
      "system": "시스템 공지",
      "activity": "이벤트"
    },
    "unreadOnly": "읽지 않은 알림만",
    "audienceModes": { "all": "모든 사용자", "groups": "지정한 그룹", "users": "지정한 사용자" },
    "selectGroups": "그룹을 하나 이상 선택",
    "invalidAudience": "그룹을 선택하거나 유효한 사용자 ID를 입력하세요.",
    "linkedTarget": "연결된 그룹 또는 요금제",
    "linkedPlan": "구독 요금제",
    "noLinkedTarget": "그룹이나 요금제를 연결하지 않음",
    "selectStandardGroup": "표준 잔액 결제 그룹 선택",
    "openPlan": "구독 요금제 보기",
    "openGroup": "그룹 보기",
    "groupUnavailable": "현재 이용할 수 없는 그룹입니다.",
    "standardRateMultiplier": "그룹 기본 요율 배수",
    "noNotifications": "알림이 없습니다",
    "planUnavailable": "현재 이용할 수 없는 요금제입니다.",
    "unreadCount": "읽지 않은 알림"
  },
  "channelStatus": {
    "websiteStatus": "사이트 상태",
    "uptime": { "up": "정상", "down": "장애", "maintenance": "점검 중", "unknown": "상태 알 수 없음" },
    "opensInNewTab": "(새 탭에서 열기)"
  },
  "nav": {
    "dashboard": "대시보드",
    "emailBroadcasts": "이메일 브로드캐스트",
    "apiKeys": "API 키",
    "playground": "플레이그라운드",
    "playgroundDescription": "실시간 스트리밍 텔레메트리와 비용 절감 효과를 바로 테스트하세요",
    "teams": "팀 워크스페이스",
    "teamsDescription": "공유 USD 잔액 풀과 멤버별 지출 한도 및 사용량 추적",
    "usage": "사용 기록",
    "profile": "프로필",
    "modelPlaza": "모델 광장",
    "lightMode": "라이트 모드",
    "language": "언어",
    "darkMode": "다크 모드",
    "collapse": "접기",
    "expand": "펼치기",
    "logout": "로그아웃",
    "docs": "문서",
    "channelStatus": "채널 상태",
    "recharge": "충전",
    "mySubscriptions": "내 구독",
    "sections": {
      "overview": "개요 및 모니터링",
      "resources": "사용자 및 리소스",
      "operations": "운영 및 재무",
      "system": "보안 및 시스템",
      "workspace": "워크스페이스",
      "services": "서비스 및 채널",
      "billing": "결제 및 혜택",
      "account": "계정 설정"
    }
  },
  "errors": {
    "pageNotFound": "페이지를 찾을 수 없습니다",
    "pageNotFoundDescription": "찾으시는 페이지가 존재하지 않거나 이동되었습니다.",
    "goBack": "뒤로 가기",
    "goToDashboard": "대시보드로 이동",
    "goToHome": "홈으로 이동",
    "needHelp": "도움이 필요하신가요?",
    "contactSupport": "지원팀에 문의"
  },
  "seo": {
    "home": {
      "title": "Claude·GPT·Gemini 통합 AI API 게이트웨이",
      "description": "하나의 OpenAI 및 Anthropic 호환 API로 Claude, GPT, Gemini 모델을 이용하세요. Claude Code, Cursor, Codex CLI 지원, 공식 대비 할인 요금과 제로 데이터 보존을 제공합니다."
    },
    "market": {
      "title": "AI 모델 요금 비교 및 API 가격",
      "description": "공개 AI 모델의 입력·출력·캐시 토큰 요금을 비교하세요. 로그인하면 계정에 배정된 그룹의 사용 가능한 모델과 요율을 확인할 수 있습니다."
    },
    "plans": {
      "title": "AI API 구독 요금제 및 포함 모델 안내",
      "description": "구매 가능한 AI API 구독 요금제, 포함된 모델 목록, 롤링 한도 및 모델별 할인 차감 단가를 한눈에 비교해 보세요."
    },
    "docs": {
      "title": "API 문서",
      "description": "통합 AI API 연동 방법, OpenAI·Anthropic·Gemini SDK 설정, 코딩 에이전트 구성 및 API 키 관리 가이드를 확인하세요."
    },
    "quickstart": {
      "title": "빠른 시작 가이드 — Claude Code·Cursor·Codex CLI",
      "description": "API 키 생성부터 첫 스트리밍 요청까지 몇 분 만에 시작하세요. Claude Code, Cursor, Codex CLI 및 주요 SDK 설정 예제를 제공합니다."
    },
    "status": {
      "title": "서비스 상태",
      "description": "AI API 게이트웨이의 실시간 가용성, 인그레스 준비 상태 및 추론 엔드포인트 응답 지연을 확인하세요."
    },
    "support": {
      "title": "지원 및 도움말 센터",
      "description": "Request ID 기반 문제 해결, 문서 안내 및 기술·결제 문의 지원 채널을 확인하세요."
    },
    "partners": {
      "title": "파트너 및 리셀러 프로그램 — 통합 AI API 게이트웨이",
      "description": "통합 멀티모델 AI API 게이트웨이 파트너·리셀러·커뮤니티 제휴 프로그램. 실시간 채널 모니터링, 제로 데이터 보존(ZDR), 1:1 온보딩 지원을 제공합니다."
    },
    "terms": {
      "title": "고객 이용약관 및 동의서",
      "description": "AI API 게이트웨이 이용에 적용되는 서비스 약관, 허용 사용 정책 및 법적 동의 문서를 확인하세요."
    },
    "privacy": {
      "title": "개인정보 처리방침 및 제로 데이터 보존 정책",
      "description": "API 프롬프트와 응답을 저장하거나 학습에 사용하지 않는 엄격한 제로 데이터 보존(ZDR) 원칙과 최소 과금 로그, GDPR 권리를 안내합니다."
    },
    "refundPolicy": {
      "title": "환불 정책",
      "description": "미사용 선불 API 크레딧 환불 기준, 셀프 서비스 환불 절차 및 결제 수단별 처리 기간을 투명하게 안내합니다."
    },
    "tokushoho": {
      "title": "특정상거래법에 따른 표기 (일본)",
      "description": "일본 고객을 위한 특정상거래법 법정 고지사항으로 사업자 정보, 요금, 결제 수단, 제공 시점 및 환불 정책을 안내합니다."
    }
  },
  "themeConfig": {
    "title": "외관 설정",
    "description": "테마 모드, 색상 프리셋, 모서리 둥글기, 글꼴 및 레이아웃을 사용자 지정합니다.",
    "openSettings": "테마 설정",
    "theme": "테마",
    "appearance": "외관",
    "modes": {
      "system": "시스템",
      "light": "라이트",
      "dark": "다크"
    },
    "colorPreset": "색상 프리셋",
    "presets": {
      "default": "기본",
      "anthropic": "Anthropic",
      "roseGarden": "로즈 가든",
      "lakeView": "레이크 뷰",
      "sunsetGlow": "선셋 글로우",
      "forestWhisper": "포레스트",
      "oceanBreeze": "오션 브리즈",
      "lavenderDream": "라벤더",
      "neutral": "모노크롬"
    },
    "radius": "모서리 둥글기",
    "radiusOptions": {
      "none": "0",
      "sm": "SM",
      "md": "MD",
      "lg": "LG"
    },
    "font": "글꼴",
    "fontOptions": {
      "system": "시스템",
      "sans": "산세리프",
      "serif": "세리프"
    },
    "sidebarStyle": "사이드바 스타일",
    "sidebarVariants": {
      "inset": "인셋",
      "floating": "플로팅",
      "sidebar": "클래식"
    },
    "reset": "기본값으로 복원"
  },
  "auth": {
    "defaultSubtitle": "통합 AI API 게이트웨이",
  },
  "commandPalette": {
    "placeholder": "페이지, 작업 또는 경로 검색…",
    "currentPage": "현재 페이지",
    "groups": {
      "recent": "최근 방문",
      "navigation": "탐색",
      "admin": "관리 콘솔",
      "quickActions": "빠른 작업",
    },
    "actions": {
      "toggleTheme": "라이트 / 다크 모드 전환",
      "toggleThemeDesc": "라이트 및 다크 테마 간 빠르게 전환합니다",
      "focusSearch": "페이지 검색 포커스",
      "focusSearchDesc": "현재 페이지의 검색 입력창으로 이동합니다",
    },
    "emptyHint": "페이지 이름, 경로 또는 키워드(예: 키, 결제, 테마)를 입력해 보세요",
    "clearSearch": "검색 지우기",
    "shortcuts": {
      "palette": "팔레트",
      "theme": "테마",
      "pageSearch": "페이지 검색",
      "navigate": "이동",
      "select": "선택",
      "close": "닫기",
    },
  },
  "commandMenu": {
    "title": "명령 메뉴",
    "placeholder": "페이지 또는 명령 검색...",
    "empty": "일치하는 결과가 없습니다.",
    "groups": {
      "navigation": "탐색",
      "theme": "테마"
    },
    "actions": {
      "switchToLight": "라이트 모드로 전환",
      "switchToDark": "다크 모드로 전환",
      "switchToSystem": "시스템 테마 따르기",
      "openThemeSettings": "외관 설정 열기"
    },
    "hints": {
      "navigate": "이동",
      "select": "선택",
      "close": "닫기"
    }
  },
  "publicPortal": {
    "nav": {
      "quickstart": "빠른 시작",
      "download": "다운로드",
      "serviceStatus": "서비스 상태",
      "partners": "파트너 제휴",
      "support": "지원",
      "terms": "고객 약관",
      "privacy": "개인정보 처리방침",
      "refundPolicy": "환불 정책",
      "tokushoho": "특정상거래법 표기 (일본)"
    },
    "quickstart": {
      "documentTitle": "빠른 시작 가이드",
      "eyebrow": "온보딩 가이드",
      "title": "모델 요금 확인부터 첫 스트리밍 요청까지",
      "subtitle": "아래 6단계를 따라 모델과 요금을 확인하고, 계정 가입 및 결제 후 API 키를 생성해 스트리밍 요청을 보내고 Request ID로 사용량을 확인하세요.",
      "primaryCtaAuthenticated": "콘솔 열기",
      "primaryCtaRegister": "계정 만들기",
      "primaryCtaLogin": "로그인",
      "secondaryCtaModels": "모델 디렉터리 보기",
      "secondaryCtaDocs": "문서 읽기",
      "copyBaseUrl": "Base URL 복사",
      "baseUrlCopied": "Base URL 복사됨",
      "firstRequestTitle": "첫 스트리밍 요청 예시",
      "placeholdersHint": "자리 표시자 안내: YOUR_API_KEY는 콘솔 키로, MODEL_ID는 디렉터리의 사용 가능한 모델 ID로 바꾸세요. 가짜 모델명이나 요금은 표시하지 않습니다.",
      "stepsOutlineTitle": "연동 단계",
      "jumpToSnippet": "상단 요청 예시로 이동",
      "endpointsSummary": "호환 엔드포인트: {openai} · {anthropic}",
      "registrationDisabledBadge": "자체 가입 비활성화",
      "paymentDisabledBadge": "리딤 코드 전용",
      "stepShort": {
        "pricing": "모델 및 요금",
        "account": "계정 로그인",
        "payment": "잔액 및 리딤",
        "apiKey": "API 키 생성",
        "stream": "첫 스트리밍",
        "usage": "사용량 및 요청 ID",
      },
      "stepLabel": "{step}단계",
      "steps": {
        "pricing": {
          "title": "1. 요금 및 모델 디렉터리 확인",
          "description": "트래픽을 보내기 전에 사용 가능한 그룹, 과금 방식(토큰, 요청, 이미지, 동영상) 및 단가를 확인합니다.",
          "actionModels": "모델 디렉터리 열기",
          "actionLoginModels": "로그인하여 모델 보기",
          "actionDocs": "문서 열기",
          "noteProtected": "이 배포 환경에서는 모델 디렉터리를 보려면 로그인이 필요합니다."
        },
        "account": {
          "title": "2. 가입 또는 로그인",
          "description": "계정을 만들거나 로그인하여 키, 결제, 사용 내역에 접근하세요. 진행 전 설정된 고객 약관을 확인할 수 있습니다.",
          "actionRegister": "계정 만들기",
          "actionLogin": "로그인",
          "actionConsole": "대시보드로 이동",
          "actionTerms": "고객 약관",
          "registrationClosedNote": "현재 자체 회원가입이 닫혀 있습니다. 기존 계정으로 로그인하세요."
        },
        "payment": {
          "title": "3. 잔액 충전 또는 요금제 활성화",
          "description": "이 사이트에 설정된 결제 수단으로 잔액을 충전하거나 적합한 요금제를 구매합니다.",
          "actionPayment": "결제 페이지로 이동",
          "actionRedeem": "리딤 코드 사용",
          "actionOrders": "내 주문 보기",
          "noteRedeemOnly": "이 배포에서는 온라인 결제가 비활성화되어 있습니다. 리딤 코드를 사용하거나 지원팀에 문의하세요."
        },
        "apiKey": {
          "title": "4. API 키 생성",
          "description": "콘솔에서 API 키를 발급하고 호출할 모델이 포함된 그룹을 선택하세요.",
          "actionKeys": "API 키 생성",
          "tip": "API 키는 서버나 로컬 환경에 안전하게 보관하고, 앱마다 별도 키를 만들어 한도와 폐기를 독립적으로 관리하세요."
        },
        "stream": {
          "title": "5. 첫 스트리밍 요청 보내기",
          "description": "OpenAI 또는 Anthropic 호환 클라이언트의 기본 URL을 게이트웨이로 설정하고 stream을 활성화하세요. curl -i를 사용하면 X-Client-Request-ID 응답 헤더를 확인할 수 있습니다.",
          "baseUrlLabel": "게이트웨이 기본 URL",
          "copySnippet": "코드 복사",
          "copied": "복사됨",
          "openaiTab": "OpenAI Chat (스트리밍)",
          "anthropicTab": "Anthropic Messages (스트리밍)",
          "curlNote": "YOUR_API_KEY를 발급한 키로, MODEL_ID를 사용 가능한 모델 ID로 바꾸세요."
        },
        "usage": {
          "title": "6. 사용량 확인 및 Request ID 복사",
          "description": "콘솔의 사용 내역에서 토큰, 지연 시간, 청구 금액을 확인하세요. 문제 해결이 필요하면 각 행의 저장된 Request ID를 복사할 수 있습니다.",
          "actionUsage": "사용 내역 열기",
          "actionKeyUsage": "공개 키 사용량 조회",
          "actionSupport": "도움이 필요하신가요? 지원 문의",
          "requestIdNote": "일반 HTTP 게이트웨이 요청은 응답 헤더에 X-Client-Request-ID를 반환하며 사용 내역에 client:<X-Client-Request-ID> 형식으로 저장됩니다. WebSocket 턴이나 비동기 작업은 별도 ID를 기록할 수 있습니다."
        }
      },
      "resourcesTitle": "관련 리소스",
      "resourcesSubtitle": "실시간 서비스 상태를 확인하거나 설정된 약관을 보고, Request ID와 함께 지원팀에 문의하세요."
    },
    "status": {
      "documentTitle": "서비스 상태",
      "eyebrow": "실시간 준비 상태 확인",
      "title": "서비스 상태",
      "subtitle": "HA 환경에서는 /ingress-ready를 우선 확인하고, 단독 배포에서는 /api/v1/status로 폴백하며 관측 범위를 명확히 구분합니다.",
      "refresh": "다시 확인",
      "openExternalMonitor": "실시간 상태 모니터 열기",
      "checking": "확인 중...",
      "probeTarget": "확인 엔드포인트",
      "httpStatus": "HTTP 상태",
      "latency": "응답 지연",
      "lastChecked": "마지막 확인",
      "notAvailable": "없음",
      "scopeBadges": {
        "haIngress": "HA 엣지 인그레스",
        "nodeStatus": "현재 진입 노드만"
      },
      "states": {
        "checking": {
          "badge": "확인 중",
          "title": "실시간 준비 상태를 확인하는 중...",
          "description": "/ingress-ready를 우선 확인하고 미구성 시 /api/v1/status로 폴백합니다."
        },
        "ready": {
          "badge": "정상"
        },
        "readyIngress": {
          "title": "HA 인그레스가 정상입니다",
          "description": "HA 엣지의 /ingress-ready가 HTTP 200(\"ready\")을 반환했습니다(관리·일반 추론·Responses 경로 포함)."
        },
        "readyNode": {
          "title": "진입 게이트웨이 노드가 정상입니다",
          "description": "응답 노드가 /api/v1/status에서 HTTP 200(\"ready\")을 반환했습니다(현재 노드 의존성만 점검)."
        },
        "notReady": {
          "badge": "이용 불가"
        },
        "notReadyIngress": {
          "title": "HA 인그레스가 이용 불가를 반환했습니다",
          "description": "HA 엣지의 /ingress-ready가 HTTP 503(\"unavailable\")을 반환했습니다."
        },
        "notReadyNode": {
          "title": "진입 노드가 준비되지 않았습니다",
          "description": "/api/v1/status가 HTTP 503(\"not_ready\")을 반환했습니다. 의존성 오류, 유지보수 또는 드레인 중일 수 있습니다."
        },
        "unobserved": {
          "badge": "미관측",
          "title": "준비 상태 신호를 공개적으로 관측할 수 없습니다",
          "description": "/ingress-ready와 /api/v1/status 모두 약정된 응답 형식을 반환하지 않았습니다(최근 HTTP {status})."
        },
        "timeout": {
          "badge": "시간 초과",
          "title": "준비 상태 확인 시간이 초과되었습니다",
          "description": "/ingress-ready 또는 /api/v1/status에서 제한 시간 내 응답을 받지 못했습니다. 네트워크를 확인하거나 다시 시도하세요.",
        },
        "unreachable": {
          "badge": "연결 불가",
          "title": "상태 엔드포인트에 연결할 수 없습니다",
          "description": "브라우저 요청이 실패했거나 시간 초과되었습니다."
        }
      },
      "fallbackTrace": "/ingress-ready(HTTP {ingressStatus}) 확인 후 /api/v1/status로 자동 폴백됨",
      "fallbackTraceError": "/ingress-ready 연결 불가, /api/v1/status로 자동 폴백됨",
      "probeBreakdownTitle": "실시간 프로브 내역",
      "probeRows": {
        "haIngressName": "HA 엣지 인그레스 준비 상태",
        "nodeStatusName": "현재 진입 노드 상태",
        "notConfiguredFallback": "미구성(HTTP {status}), 노드 확인으로 폴백",
        "skippedCovered": "HA 엣지에서 확인됨",
        "timeout": "요청 시간 초과",
        "failed": "연결 실패",
        "unexpected": "예상치 못한 응답(HTTP {status})",
      },
      "notObservedTag": "미관측",
      "monitorAuthNote": "채널 모니터를 보려면 로그인이 필요합니다",
      "nextStepsTitle": "관련 바로가기",
      "scopeTitle": "관측 항목 및 미관측 항목",
      "observedTitle": "현재 관측 중인 항목",
      "observedItems": {
        "haIngress": "HA 인그레스(/ingress-ready): 관리·일반 추론·Responses 경로를 포괄하는 실시간 무캐시 점검.",
        "nodeStatus": "진입 노드 상태(/api/v1/status): 응답 노드 단체의 DB·Redis·유지보수/드레인 상태 점검."
      },
      "unobservedTitle": "이 페이지에서 관측하지 않는 항목",
      "unobservedItems": {
        "history": "과거 가동률(SLA 백분율)이나 장애 이력 타임라인은 기록·표시하지 않습니다.",
        "upstreams": "개별 외부 AI 모델이나 업스트림 공급자 상태는 여기서 측정하지 않습니다.",
        "regions": "다중 리전 지연 시간 및 계정별 속도 제한 여유량은 여기서 관측되지 않습니다."
      },
      "channelMonitorCta": "채널 모니터 열기",
      "modelPlazaCta": "모델 요금 보기",
      "liveChannelsTitle": "실시간 채널 및 모델 상태",
      "liveChannelsSubtitle": "공개 그룹과 주요 모델을 주기적으로 능동 점검하여 가용률, 응답 지연 및 최근 60회 점검 기록을 표시합니다. 행을 클릭하면 모델별 상세 추이를 확인할 수 있습니다.",
      "observedChannels": "업스트림 채널·모델 프로브: 공개 그룹과 주요 모델의 연결성, 응답 지연 및 7/15/30일 가용률을 정기 점검합니다.",
      "supportCta": "Request ID로 문제 신고",
      "quickstartCta": "빠른 시작으로 돌아가기"
    },
    "support": {
      "documentTitle": "지원",
      "eyebrow": "고객 지원",
      "title": "도움 받기 및 Request ID 공유",
      "subtitle": "사용 내역에서 복사한 Request ID를 우선 제공해 주세요. 기록 전 실패한 요청은 X-Request-ID와 X-Client-Request-ID 응답 헤더를 함께 전달해 주세요.",
      "contactTitle": "설정된 지원 연락처",
      "contactConfiguredHint": "이 사이트 운영자가 설정한 공개 연락처입니다.",
      "contactEmptyTitle": "공개 지원 연락처가 아직 설정되지 않았습니다",
      "contactEmptyDescription": "관리자가 아직 공개 contact_info를 등록하지 않았습니다. 콘솔 공지 또는 조직 관리자에게 문의하세요.",
      "copyContact": "연락처 복사",
      "copied": "복사됨",
      "requestIdTitle": "Request ID 찾기 및 복사 방법",
      "requestIdSteps": {
        "fromUsageTitle": "방법 1 — 사용 내역 페이지에서 복사 (우선)",
        "fromUsageBody": "로그인 후 사용 내역을 열고 해당 요청 행의 Request ID 열에서 복사하세요(일반 HTTP는 client:<X-Client-Request-ID>).",
        "fromHeaderTitle": "방법 2 — 실패 시 X-Request-ID와 X-Client-Request-ID 함께 전달",
        "fromHeaderBody": "사용 내역에 남기 전에 실패한 요청은 HTTP 응답 헤더의 X-Request-ID와 X-Client-Request-ID를 모두 전달해 주세요."
      },
      "openUsageCta": "사용 내역 열기",
      "openKeyUsageCta": "공개 키 사용량 조회",
      "openStatusCta": "서비스 상태 확인",
      "helperTitle": "지원 요약 작성 도우미",
      "helperDescription": "사용 내역 Request ID(실패 시 X-Request-ID / X-Client-Request-ID), 모델명, 설명을 입력해 복사하세요.",
      "requestIdInputLabel": "사용 내역 Request ID (또는 X-Client-Request-ID / X-Request-ID)",
      "requestIdInputPlaceholder": "예: client:550e8400-e29b-41d4-a716-446655440000",
      "modelInputLabel": "모델 (선택)",
      "modelInputPlaceholder": "예: gpt-4o / claude-sonnet-4-5",
      "issueInputLabel": "발생한 문제 (선택)",
      "issueInputPlaceholder": "HTTP 상태 코드, 실패 시 X-Request-ID, 오류 메시지 등",
      "copySummary": "지원 요약 복사",
      "summaryCopied": "요약이 복사되었습니다",
      "channelsLabel": "사용 가능한 문의 채널",
      "operatorNoteLabel": "운영자 안내 메모",
      "openLink": "링크 열기",
      "sendEmail": "이메일 보내기",
      "selfServiceTitle": "셀프 점검 바로가기",
      "openDocsCta": "문서 보기",
      "openHelpCenterCta": "도움말 센터",
      "copyValue": "복사",
      "timeInputLabel": "발생 시각(선택)",
      "timeInputPlaceholder": "예: 2026-12-01 14:30 KST",
      "fillCurrentTime": "현재 시각 입력",
      "clearForm": "초기화",
      "copyFailed": "복사에 실패했습니다. 텍스트를 직접 선택해 복사하세요",
      "copyOnlyNote": "이 도구는 문제 요약을 정리해 복사하는 용도이며, 티켓을 자동 제출하거나 메시지를 전송하지 않습니다.",
      "summaryPreviewLabel": "요약 미리보기"
    },
    "terms": {
      "documentTitle": "고객 약관 및 동의서",
      "eyebrow": "정책 및 약관",
      "title": "서비스 이용약관",
      "subtitle": "{siteName} 이용에 적용되는 공식 법적 약관으로, 제품 사용 규칙, 결제 및 환불, 데이터 무보관, 면책 조항 및 위반 시 조치를 규정합니다.",
      "updatedAt": "최종 업데이트: {date}",
      "openDocument": "문서 읽기",
      "availableDocumentsTitle": "전체 약관 문서",
      "summaryTitle": "계정 등록·로그인 및 API 이용 시 법적 효력 발생",
      "summaryBody": "{siteName}에서 계정을 등록하거나 로그인하고, 선불 크레딧이나 구독을 구매하거나 API 엔드포인트를 호출함으로써 귀하는 본 서비스 이용약관과 개인정보 및 데이터 무보관 정책, 환불 정책에 법적으로 구속됨에 동의합니다.",
      "sections": {
        "serviceAccount": {
          "title": "1. 서비스 범위 및 계정 보안",
          "body": "{siteName}는 통합 프로토콜 호환성, 실시간 사용량 계량 및 워크스페이스 접근 제어를 제공하는 상용 AI API 게이트웨이입니다:",
          "itemEligibility": "귀하는 만 18세 이상(또는 거주 관할권의 법정 성년)이어야 하며, 법인 또는 단체를 대표하여 이용하는 경우 해당 조직을 본 약관에 구속할 적법한 권한을 보유해야 합니다.",
          "itemSecurity": "로그인 자격 증명, 2단계 인증(TOTP/Passkey) 및 계정에서 발급된 모든 API 키의 보안 유지 책임은 전적으로 귀하에게 있으며, 유출 의심 시 즉시 키를 폐기하고 지원팀에 알려야 합니다."
        },
        "usageRules": {
          "title": "2. 제품 사용 규칙 및 금지 행위",
          "body": "{siteName}를 통해 라우팅되는 모든 API 트래픽은 적법하고 안전하며 공정하게 사용되어야 합니다:",
          "itemLawful": "적용되는 국내외 법률 및 수출 통제 규정을 준수하여 합법적인 상업, 연구 또는 소프트웨어 개발 목적으로만 서비스를 이용해야 합니다.",
          "itemNoAbuse": "불법 콘텐츠, 아동 성착취물(CSAM), 극단적 폭력, 테러리즘, 악성코드, 피싱, 사기, 개인정보 침해 또는 지식재산권 침해 콘텐츠의 생성·유포·지원을 엄격히 금지합니다.",
          "itemNoBypass": "속도 제한·동시성·지출 한도·과금 계량 우회, 다중 계정을 통한 무료 체험 악용, DDoS 또는 무단 침투 테스트, 게이트웨이 역공학, 무단 자격 증명 재판매를 금지합니다.",
          "itemUpstream": "모든 API 요청은 기반 업스트림 AI 모델 제공업체의 허용 사용 정책 및 안전 가이드라인도 함께 준수해야 합니다."
        },
        "billingRefunds": {
          "title": "3. 결제, 선불 크레딧 및 환불",
          "body": "{siteName}는 모든 공개 모델에 대해 투명한 실시간 계량과 명확한 과금을 제공합니다:",
          "itemPricing": "토큰 기준(입력/출력/캐시) 및 요청당 요금은 공개적으로 게시되며, API 호출 완료 시 실제 사용량에 따라 자동 차감됩니다.",
          "itemPayment": "온라인 결제는 PCI 준수 결제 대행사 또는 Merchant of Record를 통해 안전하게 처리되며, 적용 세금은 결제 시 안내되고 콘솔에서 전자 결제 영수증(Payment Receipt)을 다운로드할 수 있습니다.",
          "itemRefunds": "미사용 선불 잔액 및 중복 결제의 환불 자격과 셀프 서비스 절차는 환불 정책을 따릅니다. 이미 소비된 사용량, 프로모션 크레딧 및 약관 위반 관련 금액은 환불되지 않습니다.",
          "refundPolicyCta": "전체 환불 정책 보기"
        },
        "privacyZdr": {
          "title": "4. 데이터 개인정보 보호 및 데이터 무보관(ZDR)",
          "body": "{siteName}는 개인정보 보호를 최우선으로 하는 패스스루 API 게이트웨이로 설계되었습니다:",
          "itemZeroRetention": "API 프롬프트, 시스템 지침, 도구 호출 페이로드 및 생성된 응답은 메모리에서만 스트리밍 처리되며 영구 로그에 저장되거나 AI 모델 학습에 절대 사용되지 않습니다.",
          "itemMetadata": "정확한 과금, 보안 및 장애 진단을 위해 콘텐츠가 제외된 최소 메타데이터(시각, 모델 ID, 토큰 수, USD 청구액, HTTP 상태, 요청 ID, 일시적 보안 텔레메트리)만 기록하며, 프로필에서 GDPR 데이터 내보내기 및 영구 삭제를 직접 수행할 수 있습니다.",
          "privacyPolicyCta": "전체 개인정보 및 ZDR 정책 보기"
        },
        "disclaimers": {
          "title": "5. 서비스 가용성, 면책 조항 및 책임 제한",
          "body": "{siteName} 이용에 적용되는 운영 범위 및 책임 제한은 다음과 같습니다:",
          "itemAsIs": "플랫폼과 모든 API는 상품성, 특정 목적 적합성, 비침해성 또는 무중단·무오류 운영에 대한 명시적·묵시적 보증 없이 ‘있는 그대로(AS IS)’ 및 ‘이용 가능한 상태로(AS AVAILABLE)’ 제공됩니다.",
          "itemAiOutput": "AI 모델은 확률적으로 동작하며 부정확하거나 의도치 않은 출력을 생성할 수 있습니다. 당사는 AI 생성 결과의 정확성, 적법성 또는 적합성을 보증하지 않으며, 프로덕션·의료·법률·금융 의사결정에 활용하기 전에 반드시 독립적으로 검증해야 합니다.",
          "itemUpstreamOutage": "업스트림 모델 제공업체 장애, 속도 제한, 모델 지원 종료, 정기 점검, 네트워크 장애 또는 불가항력 사유로 인한 지연이나 중단에 대해 당사는 책임을 지지 않습니다.",
          "itemLiabilityCap": "관련 법령이 허용하는 최대 범위 내에서 간접·부수적·결과적 손해 및 영업이익 손실에 대한 책임을 배제하며, 당사의 총 누적 배상 책임은 청구 사유 발생 직전 12개월간 귀하가 실제 지불한 수수료 총액(지불 금액이 없는 경우 미화 100달러) 또는 법령상 허용되는 최소 한도를 초과하지 않습니다."
        },
        "userBreach": {
          "title": "6. 이용자 위반, 제재 조치 및 배상 책임",
          "body": "플랫폼 안정성과 결제 규정 준수를 보호하기 위해 {siteName}는 위반 행위에 엄격히 대응합니다:",
          "itemEnforcement": "약관 위반, 남용, 불법 행위 또는 결제 사기가 확인되거나 합리적으로 의심되는 경우, 사전 통지 없이 즉시 트래픽 제한, API 키 폐기, 잔액 검토 보류, 계정 정지 또는 영구 해지를 시행할 수 있으며 위반 관련 비용은 환불되지 않습니다.",
          "itemChargeback": "API 크레딧을 소비한 후 정당한 사유 없이 무단 또는 악의적 지불거절(Chargeback)을 신청하는 행위는 중대한 약관 위반으로, 즉시 계정 정지·키 폐기·크레딧 회수 및 결제 네트워크에 사용 로그와 영수증 제출 조치가 이루어집니다.",
          "itemAccountability": "귀하의 계정 및 발급된 API 키를 통해 발생한 모든 API 요청, 전송 콘텐츠, 하위 애플리케이션 및 비용에 대한 법적·재정적 책임은 전적으로 귀하에게 있습니다.",
          "itemIndemnification": "귀하의 약관 위반, 법령 위반 또는 제3자 권리 침해로 인해 플랫폼, 운영자 및 계열사에 발생한 제3자 청구, 규제 벌금, 업스트림 제재, 손해 및 합리적 법률 비용에 대해 귀하는 당사를 방어하고 전액 배상할 책임이 있습니다."
        },
        "ipChanges": {
          "title": "7. 지식재산권, 약관 변경 및 분쟁 해결",
          "body": "{siteName}의 권리 귀속, 약관 개정 및 분쟁 해결 절차는 다음과 같습니다:",
          "itemOwnership": "관련 법령 및 업스트림 모델 약관이 허용하는 범위 내에서 입력 프롬프트와 생성된 출력에 대한 권리는 귀하에게 귀속되며, 플랫폼 소프트웨어, UI, 상표 및 문서에 대한 모든 지식재산권은 당사와 라이선스 제공자에게 독점 귀속됩니다.",
          "itemModifications": "중요한 약관 변경 시 웹사이트 공지, 이메일 또는 효력 발생일 업데이트를 통해 사전에 안내하며, 발효일 이후 서비스를 계속 이용하면 개정 약관에 동의한 것으로 간주됩니다.",
          "itemDisputes": "분쟁 발생 시 양 당사자는 먼저 공식 지원 채널을 통해 성실히 협의하며, 합의되지 않는 경우 운영 주체 소재 관할권의 준거법에 따라 해결합니다."
        }
      },
      "contactNoteTitle": "약관이나 결제에 대해 궁금하신가요?",
      "contactNoteEmpty": "공개 운영자 연락처가 아직 설정되지 않았습니다.",
      "corePoliciesTitle": "개인정보 및 환불 정책",
      "privacyCardHint": "프롬프트 및 응답 데이터 무보관(Zero Data Retention) 정책",
      "refundCardHint": "미사용 크레딧 환불 자격 및 셀프 서비스 절차",
      "backToQuickstart": "빠른 시작 가이드",
      "goToSupport": "지원",
      "goToLogin": "로그인"
    },
    "privacy": {
      "documentTitle": "개인정보 및 데이터 무보관 정책",
      "eyebrow": "개인정보 및 데이터 처리",
      "title": "개인정보 및 데이터 무보관 정책",
      "subtitle": "{siteName}가 API 트래픽, 과금 메타데이터 및 계정 정보를 엄격한 데이터 무보관(Zero Data Retention) 원칙에 따라 처리하는 방법을 안내합니다.",
      "zdrHighlightTitle": "API 프롬프트 및 응답 내용 무보관(Zero Data Retention)",
      "zdrHighlightBody": "{siteName}는 API 프롬프트, 시스템 지침 또는 모델 응답을 영구 로그에 저장하지 않으며 고객 추론 데이터를 AI 모델 학습에 절대 사용하지 않습니다.",
      "sections": {
        "noStorage": {
          "title": "1. 저장하거나 학습에 사용하지 않는 데이터",
          "body": "{siteName}는 개발자 개인정보 보호에 중점을 둔 패스스루 API 게이트웨이로 동작합니다:",
          "itemPrompts": "프롬프트, 대화 메시지, 도구 호출 및 생성된 응답은 메모리에서 스트리밍 전달된 후 즉시 폐기됩니다.",
          "itemTraining": "고객 추론 페이로드는 모델 학습, 파인튜닝 또는 데이터셋 구축을 위해 보관되지 않습니다.",
          "itemTransit": "애플리케이션, 당사 게이트웨이 및 업스트림 모델 제공자 간의 모든 통신은 TLS로 암호화됩니다."
        },
        "metadataLogged": {
          "title": "2. 기록되는 과금 및 운영 메타데이터",
          "body": "정확한 사용량 정산, 속도 제한 및 문제 해결을 위해 콘텐츠가 포함되지 않은 최소한의 메타데이터만 기록합니다:",
          "itemUsage": "요청 시각, 모델 ID, API 키 참조, 입력/출력/캐시 토큰 수 및 USD 청구 금액.",
          "itemDiagnostics": "지원 조사를 위한 HTTP 상태 코드, 지연 시간 및 추적 가능한 요청 ID(X-Client-Request-ID / X-Request-ID).",
          "itemSecurity": "게이트웨이 가용성 보호 및 ACL 적용에 필요한 일시적 IP 및 남용 방지 원격 측정."
        },
        "accountBilling": {
          "title": "3. 계정, 청구 및 결제 정보",
          "body": "{siteName} 계정을 생성하거나 잔액을 충전할 때 서비스 운영에 필요한 최소 정보만 보관합니다:",
          "itemProfile": "계정 이메일, 인증 연동 정보, 결제 영수증(Payment Receipt) 발급용 선택적 청구 프로필(회사/개인명, 주소, 국가, VAT/세금 ID) 및 주문 기록.",
          "itemProcessors": "카드 번호 등 민감한 결제 정보는 PCI 준수 결제 대행사(Stripe, Airwallex 등)에서 직접 처리하며 당사 서버에 저장되지 않습니다."
        },
        "upstreamSecurity": {
          "title": "4. 업스트림 AI 제공자 및 보안 제어",
          "body": "{siteName}를 통해 라우팅된 요청은 업스트림 상용 AI API 엔드포인트로 전달됩니다. 범위 지정 API 키, 사용량 한도, 2단계 인증(TOTP) 및 패스키로 워크스페이스를 보호할 수 있습니다."
        },
        "cookies": {
          "title": "5. 필수 쿠키만 사용",
          "body": "{siteName}는 인증 세션, 보안 토큰, 테마 및 언어 설정에 필요한 필수 쿠키와 로컬 스토리지만 사용하며 제3자 광고 추적기는 사용하지 않습니다."
        },
        "dataRights": {
          "title": "6. 사용자의 데이터 제어권 및 GDPR 셀프 서비스",
          "body": "프로필 설정에서 언제든지 청구 정보를 수정·삭제하거나 API 키를 즉시 폐기할 수 있으며 개인정보 문의는 {siteName} 지원팀에 연락해 주세요.",
          "gdprSelfService": "GDPR 및 관련 개인정보 보호법에 따라 프로필 설정에서 계정 데이터를 JSON으로 직접 내보내거나 계정을 영구 삭제할 수 있습니다.",
          "managePrivacyCta": "프로필에서 개인정보 및 데이터 관리 열기"
        }
      },
      "contactTitle": "개인정보 및 데이터 보호 문의",
      "discordSupport": "Discord 지원"
    },
    "refundPolicy": {
      "documentTitle": "환불 정책",
      "eyebrow": "결제 및 환불",
      "title": "환불 정책",
      "subtitle": "{siteName}의 미사용 크레딧 환불 자격, 셀프 서비스 요청 절차 및 처리 기간을 투명하게 안내합니다.",
      "summaryTitle": "미사용 선불 크레딧에 대한 공정한 환불",
      "summaryBody": "{siteName}의 환불 지원 결제 수단으로 충전한 미사용 선불 잔액은 원래 결제 수단으로 환불 신청할 수 있으며, 주문 페이지에서 즉시 환불 견적을 확인할 수 있습니다.",
      "sections": {
        "eligibility": {
          "title": "1. 환불 가능 사유",
          "body": "다음의 경우 환불을 요청할 수 있습니다:",
          "itemUnused": "환불 가능한 결제 수단(예: Stripe)으로 완료된 충전 주문의 미사용 선불 크레딧.",
          "itemDuplicate": "실수로 발생한 중복 결제 또는 확인된 플랫폼 과금 오류.",
          "itemPartial": "충전 금액의 일부만 사용한 경우 남은 미사용 잔액에 대한 부분 환불 견적이 자동 계산됩니다."
        },
        "exclusions": {
          "title": "2. 환불 불가 항목",
          "itemConsumed": "모델 API 호출 및 토큰 사용으로 이미 소진된 크레딧.",
          "itemBonus": "프로모션 크레딧, 충전 보너스, 추천 리베이트 및 바우처/리딤 코드 크레딧.",
          "itemAbuse": "사기, 차지백 악용 또는 고객 약관 위반으로 정지된 계정의 잔액."
        },
        "selfService": {
          "title": "3. 셀프 서비스 환불 절차",
          "body": "환불 대상 잔액 주문은 콘솔에서 직접 환불을 요청할 수 있습니다:",
          "step1": "로그인 후 대시보드의 '내 주문' 페이지로 이동합니다.",
          "step2": "환불 가능한 완료 잔액 주문에서 '환불 요청'을 클릭하여 실시간 환불 가능 금액 견적을 확인합니다.",
          "step3": "간단한 사유를 입력하고 확인하면 미사용 잔액이 차감되고 원래 결제 수단으로 환불이 진행됩니다."
        },
        "processing": {
          "title": "4. 처리 기간 및 결제 수단 안내",
          "body": "승인된 카드/Stripe 환불은 즉시 개시되며 카드사에 따라 일반적으로 영업일 기준 5~10일 이내에 반영됩니다. 암호화폐(USDT) 등 수동 결제 수단은 지원팀 확인이 필요할 수 있습니다."
        },
        "disputes": {
          "title": "5. 결제 문의 및 분쟁 해결",
          "body": "{siteName} 결제 내역에 의문이 있는 경우 카드사에 차지백을 제기하기 전에 먼저 지원팀에 연락하거나 온라인 티켓을 등록해 주시면 신속히 도와드리겠습니다."
        }
      },
      "openOrdersCta": "내 주문으로 이동",
      "contactTitle": "결제 및 환불 지원"
    },
    "tokushoho": {
      "documentTitle": "특정상거래법 표기",
      "eyebrow": "법적 고지 (일본)",
      "title": "特定商取引法に基づく表記",
      "subtitle": "일본에서 {siteName}를 이용하는 고객을 위한 법정 상거래 표기입니다.",
      "fields": {
        "seller": "사업자",
        "serviceName": "서비스명",
        "address": "사업장 주소",
        "contact": "문의처",
        "price": "서비스 요금",
        "priceValue": "모델 광장 및 충전 페이지에 모델·플랜별 USD 가격 표시",
        "additionalFees": "추가 비용",
        "additionalFeesValue": "인터넷 연결 및 통신 비용은 고객 부담이며 결제 수수료가 있는 경우 결제 전 표시됩니다.",
        "paymentMethods": "결제 수단",
        "paymentMethodsValue": "신용/체크카드(Stripe, 활성 시 Apple Pay / Google Pay / JCB 포함) 및 결제 화면에 표시된 수단.",
        "paymentTiming": "결제 시점",
        "paymentTimingValue": "잔액 충전 또는 구독 구매 시 선결제. 자동 충전 설정 시 임계값 미만일 때 자동 결제됩니다.",
        "deliveryTiming": "서비스 제공 시점",
        "deliveryTimingValue": "결제 확인 즉시 API 크레딧 또는 구독이 제공됩니다.",
        "returns": "취소 및 환불",
        "returnsValue": "미사용 선불 잔액은 환불 정책에 따라 환불 요청할 수 있습니다.",
        "disclosedUponRequest": "지원 이메일로 요청 시 지체 없이 공개합니다.",
        "contactViaSupport": "지원 페이지를 통해 문의해 주세요."
      }
    },
    "partners": {
      "documentTitle": "파트너 및 리셀러 프로그램",
      "eyebrow": "파트너 · 리셀러 모집",
      "title": "{siteName}와 함께 AI API 비즈니스를 확장하세요",
      "subtitle": "API 리셀러·중계 채널, 개발자 커뮤니티·기술 크리에이터, AI 앱/SaaS 스튜디오 및 솔루션 통합사를 위한 공식 파트너 프로그램입니다. 멀티모델 호환성, 실시간 모니터링, 제로 데이터 보존(ZDR), 1:1 기술 지원을 제공합니다.",
      "applyTicketCta": "지원 티켓으로 신청",
      "applyEmailCta": "이메일 문의 {email}",
      "ticketSubject": "파트너 및 리셀러 제휴 신청",
      "quickOverviewTitle": "프로그램 핵심 포인트",
      "highlights": {
        "protocols": "OpenAI · Anthropic · Gemini 네이티브 호환 엔드포인트",
        "stability": "실시간 채널 상태 모니터링 및 멀티 업스트림 장애 조치",
        "privacy": "엄격한 제로 데이터 보존(ZDR): 프롬프트·응답 미저장 및 학습 미사용",
        "support": "1:1 비즈니스 협의 및 엔지니어 직결 티켓 지원"
      },
      "tracksTitle": "모집 파트너 유형",
      "tracksSubtitle": "API 유통 채널, 개발자 커뮤니티, 고객사 AI 구축 등 비즈니스 모델에 맞는 협력 방식을 제안해 드립니다.",
      "tracks": {
        "resellers": {
          "title": "API 리셀러 및 중계 채널",
          "description": "중계 플랫폼과 API 유통 채널에 안정적인 멀티모델 업스트림과 투명한 실시간 계량을 제공합니다."
        },
        "creators": {
          "title": "개발자 커뮤니티 및 크리에이터",
          "description": "코딩 커뮤니티, 기술 블로그, 교육 과정에서 높은 재사용률을 가진 통합 API 게이트웨이를 소개하세요."
        },
        "studios": {
          "title": "AI 앱 및 SaaS 스튜디오",
          "description": "클라이언트 프로젝트와 멀티테넌트 SaaS를 단일 게이트웨이와 프로젝트별 API 키로 간편하게 운영하세요."
        },
        "integrators": {
          "title": "솔루션 통합사 및 에이전시",
          "description": "대화·코딩·이미지·도구 모델을 산업별 워크플로에 통합하며 전담 기술 지원을 받을 수 있습니다."
        }
      },
      "advantagesTitle": "{siteName}와 함께해야 하는 이유",
      "advantagesSubtitle": "프로덕션 트래픽의 안정성, 투명한 운영, 강력한 프라이버시 보장으로 장기적인 파트너십을 지원합니다.",
      "advantages": {
        "unifiedApi": {
          "title": "통합 멀티모델 및 네이티브 프로토콜",
          "description": "Claude, GPT, DeepSeek, Gemini, GLM, Kimi, MiniMax를 네이티브 OpenAI·Anthropic 프로토콜로 제공하며 Claude Code, Cursor, Cline, OpenCode, Codex CLI와 매끄럽게 연동됩니다."
        },
        "pricing": {
          "title": "투명하고 경쟁력 있는 요금 구조",
          "description": "공개 모델 요율과 실시간 사용량 과금으로 숨은 수수료 없이 건강한 유통 마진을 설계할 수 있습니다."
        },
        "monitoring": {
          "title": "실시간 채널 상태 가시성",
          "description": "공개 상태 페이지와 자동 장애 전환을 통해 응답 지연을 예측 가능하게 유지하고 사후 대응 부담을 줄입니다."
        },
        "privacy": {
          "title": "기본 적용되는 제로 데이터 보존(ZDR)",
          "description": "패스스루 게이트웨이 구조로 프롬프트와 출력을 저장하거나 모델 학습에 사용하지 않습니다."
        },
        "management": {
          "title": "범위 지정 키 및 투명한 정산 로그",
          "description": "프로젝트·고객별 독립 API 키 발급과 실시간 토큰·잔액 내역으로 깔끔한 정산이 가능합니다."
        },
        "engineeringSupport": {
          "title": "Request ID 기반 신속 기술 지원",
          "description": "온라인 티켓에 Request ID를 첨부하면 연동 테스트부터 운영 이슈까지 빠르게 원인 분석을 지원합니다."
        }
      },
      "benefitsTitle": "파트너 혜택",
      "benefitsSubtitle": "사업 구조와 트래픽 특성에 맞춰 1:1로 최적의 협력안을 구성합니다.",
      "benefits": {
        "tailoredPlan": {
          "title": "맞춤형 제휴 구조",
          "description": "채널 유통, 업스트림 공급, 커뮤니티 추천 등 각 모델에 맞는 유연한 협력 방식을 1:1로 협의합니다."
        },
        "priorityRouting": {
          "title": "전담 온보딩 및 라우팅 가이드",
          "description": "모델 그룹 선택, 프로토콜 호환성, 프롬프트 캐싱 및 동시성 설계를 지원합니다."
        },
        "transparentBilling": {
          "title": "셀프 서비스 기반 투명한 내역 확인",
          "description": "콘솔에서 요청 로그, 잔액 변동 및 과금 내역을 언제든 투명하게 검증할 수 있습니다."
        },
        "enablement": {
          "title": "바로 활용 가능한 다국어 문서",
          "description": "빠른 시작 가이드, SDK 예제, 공개 모델 가격표를 고객 안내 자료로 바로 활용하세요."
        }
      },
      "processTitle": "제휴 진행 절차",
      "processSubtitle": "신청부터 프로덕션 오픈까지 4단계로 빠르게 진행됩니다.",
      "process": {
        "step1": {
          "title": "제휴 신청서 제출",
          "description": "제목이 자동 입력되는 온라인 티켓 또는 비즈니스 이메일로 파트너 유형과 활용 시나리오를 알려주세요."
        },
        "step2": {
          "title": "1:1 협력 방안 협의",
          "description": "필요한 모델 범위, 프로토콜 요구사항 및 협력 구조를 담당 팀과 함께 맞춥니다."
        },
        "step3": {
          "title": "연동 테스트 및 권한 설정",
          "description": "테스트 키와 모델 그룹 권한을 설정하고 스트리밍, 캐싱, 도구 호출 안정성을 검증합니다."
        },
        "step4": {
          "title": "정식 오픈 및 지속 지원",
          "description": "실서비스 투입 후에도 실시간 모니터링과 기술 티켓 지원으로 성장을 함께합니다."
        }
      },
      "contactTitle": "지금 파트너로 합류하세요",
      "contactSubtitle": "온라인 티켓(제목 자동 입력, 가장 빠름) 또는 비즈니스 이메일로 {siteName} 팀에 문의해 주세요.",
      "ticketCardTitle": "온라인 지원 티켓 (추천)",
      "ticketCardDescription": "「파트너 및 리셀러 제휴 신청」 제목이 자동 입력되며 콘솔에서 바로 답변을 확인할 수 있습니다.",
      "emailCardTitle": "비즈니스 이메일",
      "emailCardDescription": "이메일 상담을 선호하신다면 공식 비즈니스 메일로 제휴 개요를 보내주세요.",
      "checklistTitle": "신청 시 함께 보내주시면 좋은 정보",
      "checklistHint": "아래 4가지를 포함해 주시면 첫 답변부터 적합한 방안을 안내해 드립니다:",
      "copyTemplateCta": "템플릿 복사",
      "checklist": {
        "role": "파트너 유형 (API 리셀러/중계, 커뮤니티/크리에이터, AI SaaS 스튜디오, 시스템 통합사 등)",
        "models": "주요 관심 모델 및 프로토콜 (Claude, GPT, DeepSeek, Gemini, OpenAI/Anthropic SDK 등)",
        "scenario": "활용 시나리오 및 대상 고객 (코딩 도구, API 중계, 자체 제품 백엔드, 커뮤니티 추천 등)",
        "contact": "선호 연락 수단 및 소통 가능 시간대 (이메일, 콘솔 계정 등)"
      },
      "faqTitle": "자주 묻는 질문",
      "faq": {
        "who": {
          "question": "누가 파트너 프로그램에 지원할 수 있나요?",
          "answer": "적법한 상용 또는 개발자 대상 서비스를 운영하는 API 리셀러, 중계 플랫폼, 개발자 커뮤니티, 기술 크리에이터, AI SaaS 스튜디오 및 통합사 모두 지원할 수 있습니다."
        },
        "protocols": {
          "question": "어떤 프로토콜과 개발 도구를 지원하나요?",
          "answer": "표준 OpenAI 호환 API, 네이티브 Anthropic Messages API, Gemini 엔드포인트를 지원하며 Claude Code, Cursor, Cline, Roo Code, OpenCode, Codex CLI와 호환됩니다."
        },
        "terms": {
          "question": "구체적인 협력 조건과 정산 방식은 어떻게 확정되나요?",
          "answer": "유통 채널, SaaS 팀, 커뮤니티 홍보의 구조가 서로 다르므로 신청 내용을 검토한 뒤 1:1 상담을 통해 협력 조건과 정산 방식을 확정합니다."
        },
        "privacy": {
          "question": "고객 데이터 프라이버시와 서비스 안정성은 어떻게 보장되나요?",
          "answer": "제로 데이터 보존(ZDR) 정책으로 프롬프트와 응답을 저장·학습에 사용하지 않으며, 실시간 채널 상태 모니터링과 Request ID 진단을 제공합니다."
        }
      }
    }
  },
  "blog": {
    "title": "블로그",
    "description": "제품 업데이트, AI 엔지니어링 노트, 성능 분석 및 실전 연동 가이드를 확인하세요.",
    "readMore": "글 읽기",
    "publishedAt": "게시일: {date}",
    "backToList": "블로그 목록으로",
    "onThisPage": "이 페이지 목차",
    "emptyTitle": "게시된 글이 아직 없습니다",
    "emptyDescription": "글이 게시되면 이곳에 표시됩니다.",
    "emptyPageTitle": "이 페이지에 글이 없습니다",
    "backToFirstPage": "첫 페이지로 이동",
    "notFoundTitle": "글을 찾을 수 없습니다",
    "notFoundDescription": "이 글은 게시가 철회되었거나 이동 또는 삭제되었을 수 있습니다.",
    "unavailableTitle": "블로그를 이용할 수 없습니다",
    "unavailableDescription": "현재 사이트 모드에서는 블로그 글의 공개 접근이 제한되어 있습니다.",
    "loadFailedTitle": "블로그를 불러올 수 없습니다",
    "loadFailedDescription": "네트워크 연결을 확인하고 다시 시도해 주세요.",
    "retry": "다시 시도",
    "prevPage": "이전",
    "nextPage": "다음",
    "pageOf": "{page} / {total} 페이지",
    "totalPosts": "총 {count}개의 글",
    "translation": {
      "title": "글 번역",
      "hint": "Bilibili Index-Translate가 제목, 요약, Markdown 본문을 백그라운드에서 번역하고 언어별 링크를 만듭니다. 번역은 원문이 게시되면 공개됩니다.",
      "source": "원문 언어",
      "queue": "선택한 언어로 번역",
      "selectAll": "모두 선택",
      "selectNone": "선택 해제",
      "missing": "미번역",
      "queued": "대기 중",
      "running": "번역 중",
      "ready": "게시 대기",
      "live": "게시됨",
      "stale": "원문 변경됨",
      "failed": "번역 실패",
      "retrying": "재시도 대기 중",
      "open": "번역 보기",
      "statusFailed": "번역 상태를 불러올 수 없습니다.",
      "queuedToast": "번역을 요청했습니다. 편집기를 닫아도 계속 진행됩니다.",
    },
    "editorial": {
      "mastheadLabel": "공식 블로그",
      "mastheadHeadline": "엔지니어링 노트",
      "latestLabel": "최신",
      "subscribeRss": "RSS로 구독",
      "rssFeed": "RSS 피드",
      "coverStory": "커버 스토리",
      "readStory": "글 읽기",
      "moreStories": "더 많은 글",
      "publishedLabel": "게시일",
      "readingLabel": "읽는 시간",
      "readingMinutes": "약 {minutes}분",
      "copyLink": "링크 복사",
      "copiedLink": "복사됨",
      "allPosts": "전체 글",
      "keepReading": "이어서 읽기",
      "backPagesDocsLabel": "문서",
      "backPagesDocsTitle": "{siteName} 연동 가이드, API 레퍼런스 및 설정 문서를 확인하세요.",
      "backPagesDocsAction": "문서 보기",
      "backPagesSupportLabel": "지원",
      "backPagesSupportTitle": "{siteName} 운영 중 궁금한 점, 서비스 상태 및 지원 안내를 확인하세요.",
      "backPagesSupportAction": "지원 센터",
      "backPagesSubscribeLabel": "구독",
      "backPagesSubscribeBody": "새 글이 게시되면 RSS 리더로 바로 받아보세요. 별도 계정이 필요하지 않습니다.",
      "backPagesQuickstartPrompt": "{siteName}가 처음이신가요?",
      "backPagesQuickstartAction": "빠른 시작 보기"
    }
  },
  "profile": {
    "balanceNotify": {
      "webhookUrl": "Webhook 알림 URL (Discord / Slack / 사용자 정의 JSON)",
      "webhookUrlHint": "잔액이 임계값 미만으로 떨어지면 Discord/Slack 호환 JSON 알림을 수신할 선택적 공개 HTTPS Webhook URL입니다. 비워 두면 비활성화됩니다.",
      "webhookUrlPlaceholder": "https://discord.com/api/webhooks/... 또는 https://hooks.slack.com/services/...",
      "webhookUrlInvalid": "유효한 http:// 또는 https:// Webhook URL을 입력하세요.",
      "webhookUrlTooLong": "Webhook URL은 500자 이하여야 합니다.",
      "webhookSaved": "Webhook 알림 URL이 저장되었습니다",
      "webhookCleared": "Webhook 알림 URL이 삭제되었습니다",
      "webhookTestButton": "테스트 알림 보내기",
      "webhookTesting": "전송 중...",
      "webhookTestSuccess": "테스트 Webhook 알림이 전송되었습니다",
      "webhookTestFailed": "테스트 Webhook 알림 전송에 실패했습니다"
    },
    "gdpr": {
      "title": "개인정보 및 데이터 관리 (GDPR)",
      "description": "계정 데이터의 JSON 사본을 다운로드하거나 계정을 영구적으로 삭제할 수 있습니다.",
      "exportTitle": "내 계정 데이터 내보내기",
      "exportDescription": "프로필, 청구 정보, 연동 계정, 마스킹된 API 키 정보, 주문 내역 및 팀 멤버십이 포함된 JSON 파일을 다운로드합니다(비밀번호/시크릿 제외).",
      "exportButton": "내 데이터 내보내기 (JSON)",
      "exporting": "내보내는 중...",
      "exportSuccess": "계정 데이터 내보내기 파일이 다운로드되었습니다",
      "deleteTitle": "계정 삭제",
      "deleteDescription": "계정을 영구 비활성화하고 모든 API 키 폐기 및 저장된 결제 수단을 해제합니다. 이 작업은 되돌릴 수 없습니다.",
      "deleteButton": "계정 삭제",
      "deleteModalTitle": "계정 영구 삭제",
      "deleteWarning": "모든 API 키가 즉시 폐기되고 자동 충전 카드가 해제되며 계정이 영구적으로 비활성화됩니다.",
      "confirmEmailLabel": "확인을 위해 계정 이메일을 입력하세요",
      "confirmEmailPlaceholder": "정확한 이메일 주소 입력",
      "passwordLabel": "현재 비밀번호 (OAuth 전용 계정은 선택)",
      "passwordPlaceholder": "현재 비밀번호 입력",
      "confirmDeleteButton": "계정 삭제 확인",
      "deleting": "삭제 중...",
      "deleteSuccess": "계정이 삭제되었습니다",
      "adminForbidden": "관리자 계정은 스스로 삭제할 수 없습니다.",
      "teamOwnershipActive": "계정을 삭제하기 전에 다른 멤버가 있는 소유 팀을 삭제하거나 정리하세요.",
      "emailMismatch": "입력한 이메일이 계정 이메일과 일치하지 않습니다."
    },
    "trialCredit": {
      "claimableTitle": "무료 체험 크레딧 받기",
      "claimableDescription": "아래에서 {providers} 계정을 연동하면 최대 ${amount} USD 무료 체험 크레딧이 자동 지급됩니다.",
      "claimedBadge": "체험 크레딧 지급됨",
      "claimedDescription": "이 계정에서 총 ${amount} USD 체험 크레딧을 받았습니다.",
      "allowedGroupsHint": "체험 크레딧은 지정된 그룹에서만 사용할 수 있습니다: {groups}."
    }
  },
  "teams": {
    "title": "팀 워크스페이스",
    "subtitle": "하나의 USD 잔액 풀을 팀원과 공유하고 멤버별 지출 한도와 사용량을 투명하게 관리하세요.",
    "createTeam": "팀 생성",
    "createModalTitle": "팀 워크스페이스 생성",
    "createSuccess": "팀 워크스페이스가 생성되었습니다",
    "teamName": "팀 이름",
    "teamNamePlaceholder": "예: Acme AI Engineering",
    "monthlyBudget": "팀 월간 예산 (USD)",
    "monthlyBudgetHint": "선택적 팀 월간 예산 목표 (0 = 무제한).",
    "unlimited": "무제한",
    "sharedBalance": "공유 잔액 풀",
    "membersCount": "{count}명",
    "empty": {
      "title": "공유 USD 잔액 풀로 함께 협업하세요",
      "description": "경량 팀 워크스페이스를 만들어 중앙 잔액에서 멤버별 한도가 적용된 API 키를 발급하고 멤버별 절감 효과를 추적하세요.",
      "featurePool": "팀 소유자 계정에서 직접 차감되는 공유 USD 잔액 풀",
      "featureCaps": "모든 팀 API 키에 멤버별 USD 지출 한도 자동 적용",
      "featureUsage": "멤버별 요청 수, 토큰, 청구 금액 및 공식가 대비 절감액 확인",
      "cta": "첫 팀 만들기"
    },
    "roles": {
      "owner": "소유자",
      "admin": "관리자",
      "member": "멤버"
    },
    "tabs": {
      "members": "멤버 및 초대",
      "keys": "팀 API 키",
      "usage": "사용량 및 절감액"
    },
    "settings": {
      "button": "팀 설정",
      "title": "팀 설정",
      "saveSuccess": "팀 설정이 저장되었습니다",
      "dangerTitle": "위험 구역",
      "dangerDesc": "팀을 삭제하면 모든 팀 API 키와 대기 중인 초대가 즉시 폐기됩니다. 기존 사용 기록은 보존됩니다.",
      "deleteButton": "팀 삭제",
      "deleteConfirm": "\"{name}\" 팀을 삭제하시겠습니까? 모든 팀 API 키가 즉시 폐기됩니다.",
      "deleteSuccess": "팀이 삭제되었습니다"
    },
    "members": {
      "title": "팀 멤버",
      "member": "멤버",
      "role": "역할",
      "budgetLimit": "지출 한도 (USD)",
      "joinedAt": "가입일",
      "actions": "작업",
      "editBudget": "멤버 수정",
      "updateSuccess": "멤버 설정이 업데이트되었습니다",
      "remove": "제거",
      "removeConfirm": "{name}님을 팀에서 제거할까요? 해당 멤버의 팀 API 키가 폐기됩니다.",
      "removeSuccess": "멤버가 제거되었습니다",
      "leave": "팀 나가기",
      "leaveConfirm": "\"{name}\" 팀에서 나가시겠습니까? 이 팀의 본인 API 키가 폐기됩니다.",
      "leaveSuccess": "팀에서 나갔습니다",
      "you": "나"
    },
    "invites": {
      "title": "멤버 초대",
      "email": "팀원 이메일",
      "emailPlaceholder": "teammate{'@'}company.com",
      "role": "역할",
      "budgetLimit": "멤버 지출 한도 (USD)",
      "budgetLimitHint": "0 = 팀 풀 내에서 무제한",
      "send": "초대 링크 생성",
      "createdSuccess": "초대가 생성되었습니다 — 링크를 복사해 공유하세요",
      "pendingTitle": "대기 중인 초대",
      "empty": "대기 중인 초대가 없습니다.",
      "expiresAt": "만료: {date}",
      "copyLink": "초대 링크 복사",
      "linkCopied": "초대 링크가 복사되었습니다",
      "revoke": "취소",
      "revokedSuccess": "초대가 취소되었습니다"
    },
    "keys": {
      "title": "팀 API 키",
      "description": "팀 API 키는 팀 소유자 공유 잔액에서 차감되며 각 멤버의 USD 지출 한도를 준수합니다.",
      "create": "팀 키 생성",
      "createModalTitle": "팀 API 키 생성",
      "name": "키 이름",
      "namePlaceholder": "예: Claude Code - Frontend",
      "group": "모델 그룹",
      "groupPlaceholder": "모델 그룹 선택 (선택)",
      "member": "할당 멤버",
      "quota": "키 지출 한도 (USD)",
      "quotaHint": "0 = 무제한 (멤버 한도 이하).",
      "quotaExceedsMemberCap": "키 한도는 멤버의 예산 한도(${limit})를 초과할 수 없습니다.",
      "keyColumn": "API 키",
      "ownerColumn": "멤버",
      "spendColumn": "사용 / 한도",
      "statusColumn": "상태",
      "empty": "생성된 팀 API 키가 없습니다.",
      "copyKey": "키 복사",
      "copied": "복사됨",
      "revoke": "폐기",
      "revokeConfirm": "팀 키 \"{name}\"을(를) 폐기할까요? 이 키를 사용하는 요청은 즉시 실패합니다.",
      "createdSuccess": "팀 API 키가 생성되었습니다",
      "revokedSuccess": "팀 API 키가 폐기되었습니다"
    },
    "usage": {
      "title": "멤버별 사용량 및 절감액",
      "description": "팀 멤버별 API 지출, 토큰 사용량 및 공식 가격 대비 절감액을 확인하세요.",
      "member": "멤버",
      "requests": "요청 수",
      "tokens": "토큰",
      "billedCost": "청구 금액",
      "savedCost": "공식 대비 절감액",
      "budgetUsage": "예산 사용률",
      "empty": "기록된 팀 사용량이 없습니다.",
      "totalBilled": "총 청구 금액",
      "totalSaved": "총 절감액",
      "totalRequests": "총 요청 수"
    },
    "invitePage": {
      "title": "팀 초대",
      "subtitle": "아래 워크스페이스 세부 정보를 확인하고 초대를 수락하세요.",
      "invitedTo": "초대된 워크스페이스",
      "roleLabel": "할당 역할",
      "budgetLabel": "지출 한도",
      "inviterLabel": "초대자",
      "invitedEmailLabel": "초대 이메일",
      "expiresLabel": "만료일",
      "acceptButton": "수락하고 팀 참여",
      "accepting": "참여 중...",
      "acceptSuccess": "{name}에 오신 것을 환영합니다!",
      "goToTeams": "팀으로 이동",
      "invalidTitle": "초대를 사용할 수 없음",
      "wrongEmailHint": "초대가 발송된 이메일 주소로 로그인했는지 확인하세요.",
      "statusExpired": "이 초대 링크는 만료되었습니다.",
      "statusRevoked": "이 초대는 취소되었습니다.",
      "statusAccepted": "이 초대는 이미 수락되었습니다."
    }
  },
  "admin": {
    "accounts": {
      "deepSeekTemperatureCompat": "DeepSeek temperature 호환성(Bailian 프록시)",
      "deepSeekTemperatureCompatHint": "Bailian으로 전달하는 프록시에서만 활성화하세요. DeepSeek 요청에서 0 미만은 0으로, 2 이상은 1.99로 조정됩니다. 꺼두면 temperature를 변경 없이 그대로 전달합니다."
    },
    "groups": {
      "translationSettings": {
        "title": "번역 엔진 설정",
        "description": "그룹, 블로그 및 문서에서 공유하는 번역 제공자(Bilibili Index-Translate 또는 OpenAI 호환 API)를 선택합니다."
      },
      "batchTranslate": {
        "button": "일괄 번역",
        "title": "그룹 일괄 자동 번역",
        "description": "설정된 번역 제공자를 사용하여 모든 그룹의 누락된 이름과 설명 번역을 자동으로 채웁니다.",
        "targetLocales": "대상 언어",
        "selectAll": "전체 선택",
        "clearSelection": "초기화",
        "overwriteLabel": "기존 번역 덮어쓰기",
        "overwriteHint": "기본적으로 꺼져 있어 기존 번역을 유지하고 누락된 항목만 채웁니다.",
        "start": "일괄 번역 시작",
        "running": "번역 중...",
        "progressCurrent": "\"{name}\" 번역 중 ({current}/{total})...",
        "summaryTitle": "일괄 번역 결과",
        "summaryTotal": "총 {total}개 그룹 처리",
        "statTranslated": "번역됨",
        "statSkipped": "건너뜀",
        "statFailed": "실패",
        "errorsTitle": "실패한 그룹",
        "completedSuccess": "일괄 번역 완료: {translated}개 번역, {skipped}개 건너뜀.",
        "completedWithErrors": "일괄 번역 완료(오류 포함): {translated}개 번역, {skipped}개 건너뜀, {failed}개 실패.",
        "failed": "일괄 번역에 실패했습니다. 번역 설정을 확인하고 다시 시도하세요."
      },
      "limitHours": "{hours}시간",
      "subscription": {
        "windowHours": "롤링 버스트 윈도우 (시간)",
        "windowHoursHint": "0으로 설정하면 비활성화됩니다. 예: 5시간으로 설정하면 5시간 롤링 급증 사용량 한도를 적용합니다(0–168시간).",
        "windowOff": "끄기",
        "windowHoursOption": "{hours}시간",
        "windowHoursInvalid": "롤링 윈도우 시간은 0에서 168 사이의 정수여야 합니다",
        "windowLimit": "롤링 윈도우 한도 (USD)",
        "windowLimitHint": "매 {hours}시간 롤링 윈도우 내 허용되는 최대 사용액입니다. 비워 두면 무제한입니다.",
        "allowBalanceOverflow": "추가 사용 허용 (잔액 오버플로)",
        "allowBalanceOverflowHint": "구독 한도에 도달하면 추가 사용을 활성화한 사용자는 HTTP 429 오류 대신 선불 지갑 잔액으로 자동 과금되어 계속 요청할 수 있습니다.",
        "extraUsageBadge": "추가 사용 지원"
      },
      "explicitPricing": {
        "deepseekToolsTitle": "DeepSeek 도구 가격 설정",
        "deepseekToolsHint": "Search, Fetch, OCR, TTS, ASR 도구 엔드포인트에 적용됩니다. 비워 두면 공식 기본 가격을 사용하며 0은 무료입니다. Fetch가 비어 있으면 Search 기본 가격을 상속합니다. 기본값으로 그룹/사용자 유효 배율(피크 배율 제외)이 적용되며 독립 도구 배율을 활성화할 수도 있습니다.",
        "deepseekToolsEnableHint": "이 그룹에서 활성화할 DeepSeek 독립 도구 엔드포인트를 선택하세요. 비활성화된 도구는 모델 플라자에서 숨겨지며 /v1/tools/* 요청이 차단됩니다.",
        "deepseekToolsSelectAll": "모두 선택",
        "deepseekToolsDisableAll": "모두 끄기",
        "deepseekToolsAllDisabledNotice": "이 그룹의 모든 DeepSeek 독립 도구가 비활성화되었습니다. 모델 플라자에 표시되지 않으며 /v1/tools/* 요청은 403을 반환합니다.",
        "deepseekToolPreviewDisabled": "비활성화",
        "toolRateIndependent": "도구 독립 배율 사용",
        "toolRateMultiplier": "도구 독립 배율",
        "deepseekSearchPricePer1k": "Search 기본 가격 (1,000회당)",
        "deepseekSearchPricePlaceholder": "기본값 5",
        "deepseekFetchPricePer1k": "Fetch 기본 가격 (1,000회당)",
        "deepseekFetchPricePlaceholder": "기본값 Search 상속 (또는 5)",
        "ocrPricePer1kPages": "OCR 기본 가격 (1,000페이지당)",
        "ocrPricePlaceholder": "기본값 1.5",
        "deepseekTtsPerMillionChars": "TTS 기본 가격 (100만 자당)",
        "deepseekTtsPlaceholder": "기본값 300 (1만 자당 3)",
        "deepseekAsrPerHour": "ASR 기본 가격 (시간당)",
        "deepseekAsrPlaceholder": "기본값 0.78",
        "deepseekToolPreviewTitle": "현재 배율 실청구 단가 미리보기 ({multiplier}x)",
        "deepseekToolPreviewFree": "무료",
        "deepseekToolPreviewInherited": "Search 상속",
        "deepseekToolPreviewDefault": "기본값",
        "invalidDeepseekToolPrice": "DeepSeek 도구 가격과 도구 독립 배율은 0 이상의 숫자여야 합니다. 비워 두면 기본값이 적용됩니다.",
        "searchProviderBaseUrl": "검색/가져오기 전용 기본 URL",
        "searchProviderBaseUrlPlaceholder": "비워 두면 모델 계정의 base_url 사용",
        "searchProviderApiKey": "검색/가져오기 전용 API 키",
        "searchProviderApiKeyPlaceholder": "비워 두면 유지됨 (저장된 키는 다시 표시되지 않음)",
        "searchProviderApiKeyConfigured": "키가 구성되어 있습니다. 유지하려면 비워 두세요.",
        "searchProviderApiKeyClear": "저장된 검색 키 삭제"
      }
    },
    "subscriptions": {
      "window": "롤링 윈도우",
      "windowHoursLabel": "{hours}h",
      "resetQuotaSelectWindows": "'{user}'에 대해 초기화할 할당량 윈도우를 선택하세요:",
      "resetRollingWindow": "롤링 윈도우 초기화",
      "resetRollingWindowHours": "롤링 윈도우 초기화 ({hours}시간)",
      "resetQuotaSelectAtLeastOne": "초기화할 할당량 윈도우를 하나 이상 선택하세요",
      "resetQuotaHint": "선택한 윈도우의 사용량이 0으로 초기화되고 타이머가 다시 시작됩니다.",
      "extraUsageOn": "추가 사용: 켜짐",
      "extraUsageOff": "추가 사용: 꺼짐",
      "autoRenewWaffo": "자동 갱신: Waffo",
      "autoRenewWaffoPastDue": "Waffo: 결제 연체",
      "autoRenewWaffoCanceling": "Waffo: 기간 종료 시 해지",
      "autoRenewWaffoCanceled": "Waffo: 해지됨",
      "autoRenewWallet": "자동 갱신: 잔액/카드",
      "autoRenewFailed": "갱신 실패 ({count}회)"
    },
    "channels": {
      "form": {
        "defaultPrices": "기본 요금(일치하는 구간이 없을 때 적용)"
      }
    },
    "settings": {
      "emailProvider": {
        "label": "이메일 제공업체",
        "smtp": "SMTP",
        "resend": "Resend (HTTP API)",
        "smtpHint": "표준 SMTP 서버를 통해 이메일을 발송합니다.",
        "resendHint": "SMTP 포트를 열지 않고 Resend HTTP API를 통해 이메일을 발송합니다."
      },
      "resend": {
        "title": "Resend 설정",
        "description": "안정적인 트랜잭션 이메일 발송을 위한 Resend HTTP API 설정",
        "apiKey": "Resend API 키",
        "apiKeyPlaceholder": "re_xxxxxxxxx",
        "apiKeyConfiguredPlaceholder": "설정됨 (유지하려면 비워 두세요)",
        "apiKeyHint": "Resend 대시보드에서 API 키를 생성하세요:",
        "apiKeyConfiguredHint": "API 키가 설정되어 있습니다. 현재 값을 유지하려면 비워 두거나 다음에서 관리하세요:",
        "apiKeysLink": "Resend API Keys",
        "fromEmail": "발신 이메일",
        "fromEmailPlaceholder": "noreply{'@'}mail.yourdomain.com",
        "fromEmailHint": "인증된 도메인 주소(예: noreply{'@'}mail.yourdomain.com) 또는 샌드박스 테스트용 onboarding{'@'}resend.dev를 사용하세요.",
        "fromName": "발신자 이름",
        "fromNamePlaceholder": "Sub2API",
        "fromNameHint": "선택 사항이며 수신자에게 표시되는 발신자 이름입니다.",
        "replyTo": "회신 이메일 (Reply-To)",
        "replyToPlaceholder": "support{'@'}yourdomain.com",
        "replyToHint": "선택 사항이며 시스템 이메일에 대한 회신을 받을 주소입니다.",
        "connectionSuccess": "Resend API 연결이 확인되었습니다",
        "failedToTest": "Resend API 연결 확인에 실패했습니다",
        "broadcastSectionTitle": "브로드캐스트 및 서브도메인 격리 (선택 사항)",
        "broadcastSectionDescription": "마케팅 수신 거부나 반송이 인증 코드·비밀번호 재설정 같은 트랜잭션 이메일 도달률에 영향을 주지 않도록 전용 서브도메인(예: news{'@'}news.yourdomain.com) 사용을 권장합니다. 비워 두면 위 발신 이메일을 그대로 사용합니다.",
        "openBroadcastsLink": "고객 브로드캐스트 열기",
        "broadcastFromEmail": "브로드캐스트 발신 이메일",
        "broadcastFromEmailPlaceholder": "news{'@'}news.yourdomain.com",
        "broadcastFromEmailHint": "선택 사항이며 전용 서브도메인 주소(예: news{'@'}news.yourdomain.com)를 입력하세요. 비워 두면 위 발신 이메일을 사용합니다.",
        "broadcastFromName": "브로드캐스트 발신자 이름",
        "broadcastFromNamePlaceholder": "Sub2API 업데이트",
        "broadcastFromNameHint": "선택 사항인 브로드캐스트 표시 이름입니다. 비워 두면 발신자 이름 또는 사이트 이름을 사용합니다.",
        "broadcastReplyTo": "브로드캐스트 회신 이메일 (Reply-To)",
        "broadcastReplyToPlaceholder": "hello{'@'}yourdomain.com",
        "broadcastReplyToHint": "선택 사항인 브로드캐스트 회신 주소입니다. 비워 두면 위 회신 이메일을 사용합니다."
      },
      "testEmail": {
        "descriptionResend": "Resend를 통해 테스트 이메일을 발송하여 API 키와 발신 설정을 확인합니다"
      },
      "payment": {
        "providerWaffo": "Waffo Pancake (MoR)",
        "field_taxCategory": "세금 카테고리",
        "field_environment": "환경",
        "field_allowPromotionCodes": "프로모션 코드 허용",
        "field_webhookPublicKey": "Webhook 공개 키",
        "field_waffoMerchantIdHint": "Waffo 대시보드에서 확인한 Merchant ID(예: MER_xxx).",
        "field_waffoStoreIdHint": "Waffo 대시보드에서 확인한 Store ID(예: STO_xxx).",
        "field_waffoPrivateKeyHint": "Waffo API 요청 서명에 사용되는 가맹점 RSA 개인 키(PEM 또는 Base64 형식 PKCS#8 / PKCS#1). 수정 시 비워 두면 저장된 키가 유지됩니다.",
        "field_waffoProductIdHint": "선택 사항인 Waffo 상품 ID(예: PROD_xxx). 비워 두면 기본 동적 가격 상품을 자동으로 생성하거나 재사용합니다.",
        "field_waffoTaxCategoryHint": "Waffo MoR 글로벌 세금 계산에 사용되는 세금 카테고리(기본값: saas).",
        "field_waffoEnvironmentHint": "auto를 선택하면 API 기본 URL을 따르며, prod 또는 test 모드를 직접 지정할 수도 있습니다.",
        "field_waffoAllowPromotionCodesHint": "호스팅 결제 페이지에서 사용자가 프로모션 코드를 입력할 수 있는지 여부(기본값: false).",
        "field_waffoWebhookPublicKeyHint": "Webhook 서명 검증에 사용하는 선택적 Waffo RSA 공개 키(PEM 또는 Base64). 비워 두면 해당 환경의 기본 공개 키를 사용합니다.",
        "field_waffoApiBaseHint": "Waffo Pancake API 기본 URL. 기본값: https://api.waffo.ai.",
        "waffoWebhookHint": "호스팅 결제가 완료되면 주문이 자동으로 반영되도록 아래 URL을 Waffo 대시보드의 Webhook 엔드포인트로 설정하세요:",
        "waffoGuideSummary": "Merchant of Record(MoR) 세금 처리가 포함된 Waffo Pancake 호스팅 체크아웃으로 글로벌 결제를 수락합니다.",
        "waffoGuideStep1": "Waffo 대시보드에서 Merchant ID, Store ID 및 RSA 개인 키를 입력합니다.",
        "waffoGuideStep2": "아래 Webhook URL을 Waffo 대시보드에 등록합니다(필요 시 사용자 지정 Webhook 공개 키도 입력).",
        "waffoGuideStep3": "호스팅 결제 페이지에 대해 팝업 또는 리디렉션 모드를 선택합니다. 주문은 검증된 Webhook 수신 시 입금 처리됩니다.",
        "waffoGuideNote": "Waffo Pancake은 Merchant of Record(MoR)로 동작하므로 자동 API 환불이 비활성화됩니다. 환불은 Waffo 대시보드에서 직접 처리하세요.",
        "waffoRefundDisabledNote": "Waffo Pancake(MoR) 환불은 Waffo 대시보드에서 처리해야 하므로 자동 환불 스위치가 비활성화되어 있습니다."
      }
    },
    "emailBroadcasts": {
      "title": "이메일 브로드캐스트",
      "description": "고객 세그먼트를 동기화하고 Resend Broadcasts를 통해 신규 모델 출시, 제품 업데이트 및 공지 이메일을 발송합니다.",
      "actions": {
        "emailSettings": "이메일 설정",
        "openResendDashboard": "Resend 대시보드 열기",
        "refresh": "새로고침",
        "newBroadcast": "새 브로드캐스트"
      },
      "status": {
        "fromLabel": "브로드캐스트 발신",
        "replyToLabel": "회신 주소",
        "notConfigured": "미설정",
        "dedicatedDomainBadge": "전용 브로드캐스트 도메인 사용 중",
        "subdomainTipBadge": "서브도메인 격리 권장",
        "subdomainTipHint": "트랜잭션 이메일과 동일한 발신자를 사용 중입니다. 이메일 설정에서 전용 서브도메인(예: news{'@'}news.yourdomain.com)을 지정하면 도달률을 보호할 수 있습니다.",
        "unsubscribedBadge": "{count}명 수신거부"
      },
      "alerts": {
        "notConfiguredTitle": "Resend API 키가 설정되지 않았습니다",
        "notConfiguredDesc": "연락처를 동기화하거나 브로드캐스트를 발송하기 전에 이메일 설정에서 Resend API 키와 인증된 발신 도메인을 구성하세요.",
        "goToSettings": "이메일 설정으로 이동",
        "fullAccessTitle": "Resend Full Access API 키 필요",
        "fullAccessDesc": "Resend 브로드캐스트, 세그먼트 및 연락처 API에는 Full Access 권한의 API 키가 필요합니다(발송 전용 키 불가). Resend에서 Full Access 키를 발급해 이메일 설정에 업데이트하세요.",
        "openResendApiKeys": "Resend API Keys 열기"
      },
      "tabs": {
        "broadcasts": "브로드캐스트",
        "directBatch": "배치 직접 발송",
        "segmentsSync": "세그먼트 및 고객 동기화"
      },
      "table": {
        "name": "캠페인",
        "subject": "제목",
        "segment": "세그먼트",
        "status": "상태",
        "time": "예약 / 발송 시간",
        "actions": "작업",
        "untitled": "제목 없는 브로드캐스트",
        "sentAt": "발송됨",
        "scheduledAt": "예약됨",
        "createdAt": "생성됨",
        "emptyTitle": "이메일 브로드캐스트가 없습니다",
        "emptyDesc": "고객 세그먼트를 동기화한 뒤 첫 번째 브로드캐스트 캠페인을 만들어 보세요.",
        "viewDetail": "상세",
        "sendNow": "지금 발송",
        "schedule": "예약 발송",
        "delete": "삭제"
      },
      "broadcastStatuses": {
        "draft": "임시저장",
        "queued": "대기 중",
        "sending": "발송 중",
        "sent": "발송 완료",
        "scheduled": "예약됨",
        "cancelled": "취소됨"
      },
      "composer": {
        "title": "새 이메일 브로드캐스트",
        "starterTemplates": "빠른 시작 템플릿",
        "templates": {
          "model_launch": "신규 모델 출시",
          "product_update": "제품 업데이트",
          "promo_offer": "특별 혜택 / 충전 프로모션"
        },
        "nameLabel": "캠페인 이름",
        "namePlaceholder": "예: Q2 신규 모델 출시 안내",
        "segmentLabel": "대상 세그먼트",
        "segmentPlaceholder": "Resend 세그먼트 선택",
        "noSegmentsHint": "아직 세그먼트가 없습니다.",
        "manageSegmentsLink": "세그먼트 생성 또는 동기화",
        "subjectLabel": "이메일 제목",
        "subjectPlaceholder": "이메일 제목을 입력하세요",
        "previewTextLabel": "미리보기 텍스트",
        "previewTextPlaceholder": "받은편지함에 표시되는 짧은 요약 (선택 사항)",
        "senderOverridesToggle": "발신자 재정의 (선택 사항)",
        "fromEmailLabel": "발신 이메일 재정의",
        "fromNameLabel": "발신자 이름 재정의",
        "replyToLabel": "회신 주소 재정의",
        "htmlContentLabel": "HTML 본문",
        "htmlPlaceholder": "반응형 HTML 이메일 본문을 붙여넣거나 작성하세요...",
        "viewSplit": "분할",
        "viewHtml": "HTML",
        "viewPreview": "미리보기",
        "mergeTagsLabel": "태그 삽입",
        "mergeTagFirstNameTitle": "기본값이 포함된 수신자 이름 삽입",
        "mergeTagUnsubscribeTitle": "Resend 원클릭 수신 거부 링크 URL 삽입",
        "previewHeading": "샌드박스 실시간 미리보기",
        "complianceNote": "모든 브로드캐스트에는 List-Unsubscribe 헤더와 원클릭 수신 거부 바닥글이 자동으로 보장됩니다.",
        "testPreviewLabel": "테스트 미리보기 발송",
        "testPreviewPlaceholder": "admin{'@'}yourdomain.com",
        "sendTestPreview": "테스트 발송",
        "sendingTest": "테스트 발송 중...",
        "scheduleAtLabel": "예약 발송 시간",
        "saveDraft": "임시저장",
        "scheduleSend": "예약 발송",
        "sendNow": "지금 발송",
        "saving": "저장 중...",
        "sending": "발송 중...",
        "validationRequired": "대상 세그먼트를 선택하고 제목과 HTML 본문을 모두 입력하세요.",
        "validationTestEmail": "테스트 미리보기를 받을 유효한 이메일 주소를 입력하세요.",
        "validationScheduleTime": "예약할 유효한 날짜와 시간을 선택하세요."
      },
      "detail": {
        "title": "브로드캐스트 상세",
        "from": "발신자",
        "replyTo": "회신 주소",
        "segment": "세그먼트",
        "status": "상태",
        "subject": "제목",
        "previewText": "미리보기 텍스트",
        "createdAt": "생성 시각",
        "scheduledAt": "예약 시각",
        "sentAt": "발송 시각",
        "htmlPreview": "샌드박스 HTML 미리보기"
      },
      "confirmSend": {
        "title": "브로드캐스트 즉시 발송 확인",
        "message": "선택한 세그먼트의 모든 구독 중인 연락처에게 이 브로드캐스트를 즉시 발송 대기열에 등록합니다.",
        "segmentLabel": "대상 세그먼트",
        "subjectLabel": "제목",
        "confirmButton": "확인 후 지금 발송"
      },
      "scheduleDialog": {
        "title": "임시저장 브로드캐스트 예약",
        "message": "Resend가 이 임시저장 브로드캐스트를 발송할 날짜와 시간을 선택하세요.",
        "datetimeLabel": "발송 시각",
        "confirmButton": "브로드캐스트 예약"
      },
      "confirmDeleteBroadcast": {
        "title": "브로드캐스트 삭제",
        "message": "브로드캐스트 \"{name}\"을(를) 삭제하시겠습니까? 이 작업은 되돌릴 수 없습니다."
      },
      "segments": {
        "title": "Resend 세그먼트",
        "description": "Resend 계정에 저장된 대상 고객 세그먼트를 관리합니다.",
        "createPlaceholder": "새 세그먼트 이름 (예: 활성 개발자)",
        "createButton": "세그먼트 생성",
        "emptyTitle": "세그먼트가 없습니다",
        "emptyDesc": "여기에서 새 세그먼트를 만들거나 오른쪽 고객 동기화 시 바로 생성할 수 있습니다.",
        "copyId": "ID 복사",
        "copiedId": "복사됨",
        "createdAt": "생성됨",
        "delete": "세그먼트 삭제",
        "confirmDeleteTitle": "세그먼트 삭제",
        "confirmDeleteMessage": "Resend에서 세그먼트 \"{name}\"을(를) 삭제할까요? 연락처는 유지되지만 이 세그먼트와의 연결이 해제됩니다."
      },
      "sync": {
        "title": "Sub2API 고객을 세그먼트로 동기화",
        "description": "Sub2API 활성 사용자를 조건별로 필터링해 브로드캐스트용 Resend 세그먼트로 동기화합니다.",
        "targetSegmentLabel": "대상 세그먼트",
        "modeExisting": "기존 세그먼트",
        "modeCreateNew": "새 세그먼트 생성",
        "newSegmentNamePlaceholder": "예: 유료 고객",
        "audienceFilterLabel": "대상 필터",
        "filters": {
          "all_active": "모든 활성 사용자",
          "positive_balance": "유료 / 잔액 보유 사용자",
          "group": "특정 그룹 사용자",
          "recent_active": "최근 활성 사용자"
        },
        "groupLabel": "대상 그룹",
        "groupPlaceholder": "그룹 선택",
        "daysLabel": "최근 활동 기간",
        "daysUnit": "일",
        "limitLabel": "최대 동기화 수",
        "limitHint": "실행당 안전 한도 (1 ~ 5,000명).",
        "previewButton": "일치 사용자 미리보기",
        "previewing": "미리보기 중...",
        "syncButton": "Resend 세그먼트로 동기화",
        "syncing": "동기화 중...",
        "unsubscribeNote": "Resend에서 이미 수신 거부된 연락처 상태는 엄격하게 유지되며 절대로 다시 구독 처리되지 않습니다.",
        "previewMatchedCount": "일치하는 사용자 {count}명",
        "previewSampleLabel": "샘플 일치 이메일:",
        "freeTierWarning": "Resend 무료 플랜 한도({limit}명)를 초과합니다",
        "resultTitle": "동기화 요약 — {segment}",
        "metrics": {
          "totalMatched": "총 일치",
          "created": "신규 생성",
          "linkedExisting": "기존 연결",
          "preservedUnsubscribed": "수신 거부 유지",
          "skippedInvalid": "유효하지 않음 건너뜀",
          "failed": "실패"
        },
        "errorsTitle": "일부 동기화 오류 (민감 정보 마스킹됨):",
        "validationTarget": "기존 세그먼트를 선택하거나 새 세그먼트 이름을 입력하세요.",
        "validationGroup": "그룹 필터를 사용하려면 그룹을 선택하세요.",
        "statusRunning": "백그라운드 동기화 중",
        "statusCompleted": "완료됨",
        "statusFailed": "실패",
        "statusCancelled": "취소됨",
        "progressLabel": "{processed} / {total} 처리됨",
        "cancelButton": "동기화 취소",
        "cancelling": "취소 중...",
        "backgroundHint": "동기화는 서버 백그라운드에서 비동기로 실행됩니다. 페이지를 새로고침하거나 닫아도 중단되지 않으며 나중에 다시 확인할 수 있습니다."
      },
      "directBatch": {
        "bannerTitle": "Resend 연락처 한도 미사용 — Resend Batch API 직접 발송",
        "bannerDesc": "필터링된 Sub2API 사용자에게 100통씩 묶어 직접 발송하여 발송 한도만 사용하며 1,000명 연락처 제한을 우회합니다. 모든 이메일에 서명된 RFC 8058 원클릭 수신거부 링크와 헤더가 자동 포함됩니다.",
        "audienceTitle": "1. 대상 오디언스",
        "audienceDesc": "데이터베이스에서 활성 사용자를 직접 필터링하며 수신거부 이메일은 자동 제외됩니다.",
        "limitLabel": "최대 발송 한도",
        "limitHint": "실행당 안전 한도 (1 ~ 50,000명).",
        "previewButton": "수신자 미리보기",
        "previewing": "계산 중...",
        "previewSummary": "발송 대상 {eligible}명 · {batches}개 배치 ({batchSize}통/배치)",
        "previewSkippedUnsub": "수신거부 {count}명 제외",
        "previewSkippedInvalid": "잘못된 이메일 {count}개 제외",
        "composerTitle": "2. 이메일 작성 및 직접 발송",
        "composerDesc": "수신자 이름과 원클릭 수신거부 치환 태그를 지원합니다. 테스트 메일을 먼저 보내 확인한 뒤 배치 발송을 시작하세요.",
        "launchButton": "배치 직접 발송 시작",
        "launching": "시작 중...",
        "validationRequired": "제목과 HTML 본문을 모두 입력해 주세요.",
        "confirmTitle": "배치 직접 발송 확인",
        "confirmMessage": "백그라운드 작업을 시작하여 Resend Batch API로 대상 사용자에게 직접 발송합니다 (연락처 한도 미사용).",
        "confirmAudienceLabel": "대상 필터",
        "confirmEstimatedLabel": "예상 수신자 수",
        "confirmSubjectLabel": "제목",
        "confirmButton": "확인 및 발송 시작",
        "progressTitle": "실시간 배치 발송 진행률",
        "progressBatches": "배치 {completed} / {total}",
        "backgroundHint": "서버 백그라운드에서 비동기 발송됩니다. 페이지를 새로고침하거나 닫아도 중단되지 않습니다.",
        "cancelButton": "발송 중지",
        "cancelling": "중지 중...",
        "metrics": {
          "totalMatched": "대상 수신자",
          "sent": "발송 완료",
          "failed": "실패",
          "skippedUnsubscribed": "수신거부 제외",
          "skippedInvalid": "무효 제외",
          "batches": "완료 배치"
        },
        "historyTitle": "최근 배치 발송 기록",
        "historyEmpty": "현재 서버 세션에 기록된 배치 발송이 없습니다.",
        "historyColumns": {
          "campaign": "캠페인 / 제목",
          "audience": "대상",
          "progress": "발송 진행",
          "status": "상태",
          "startedAt": "시작 시각"
        },
        "statusRunning": "백그라운드 발송 중",
        "statusCompleted": "완료",
        "statusFailed": "실패",
        "statusCancelled": "취소됨",
        "errorsTitle": "배치 오류 (마스킹됨):"
      },
      "toasts": {
        "loadFailed": "Resend 브로드캐스트 API 호출에 실패했습니다",
        "broadcastCreatedDraft": "브로드캐스트가 임시저장되었습니다",
        "broadcastSent": "브로드캐스트가 발송 대기열에 등록되었습니다",
        "broadcastScheduled": "브로드캐스트가 예약되었습니다",
        "broadcastDeleted": "브로드캐스트가 삭제되었습니다",
        "testSent": "{email}(으)로 테스트 미리보기를 발송했습니다 (ID: {id})",
        "segmentCreated": "세그먼트 \"{name}\"이(가) 생성되었습니다",
        "segmentDeleted": "세그먼트가 삭제되었습니다",
        "syncCompleted": "고객 동기화가 완료되었습니다 (신규 {created}, 연결 {linked})",
        "syncStarted": "백그라운드 연락처 동기화가 시작되었습니다 (일치 {total}명)",
        "syncCancelled": "연락처 동기화가 취소되었습니다",
        "directBatchStarted": "배치 발송이 시작되었습니다 ({total}명, {batches}개 배치)",
        "directBatchCompleted": "배치 발송이 완료되었습니다 (성공 {sent}, 실패 {failed})",
        "directBatchCancelled": "배치 발송이 취소되었습니다",
        "directBatchEmpty": "조건에 맞는 유효한 수신자가 없습니다"
      }
    }
  },
  "keys": {
    "title": "API 키"
  },
  "planOps": {
    "tags": {
      "recommended": "추천",
      "popular": "인기",
      "new": "신규"
    }
  },
  "availableChannels": {
    "pricing": {
      "videoPrice": "동영상 요금",
      "unitPerSecond": "/ 초"
    }
  },
  "payment": {
    "methods": {
      "bepusdt_local": "USDT 온체인 결제",
      "waffo": "Waffo Pancake"
    },
    "qr": {
      "cryptoTitle": "USDT / USDC 결제",
      "cryptoHint": "암호화폐 지갑으로 스캔하거나 아래 버튼을 눌러 결제 페이지를 여세요",
      "renderFailed": "QR 코드를 생성하지 못했습니다",
      "openHere": "결제 페이지 열기"
    },
    "errors": {
      "USDT_NETWORK_REQUIRED": "주문을 생성하기 전에 USDT 네트워크를 선택하세요",
      "USDT_UNAVAILABLE": "현재 이 네트워크에서는 내장 USDT 결제를 사용할 수 없습니다"
    },
    "planCard": {
      "windowLimit": "버스트 윈도우",
      "extraUsageSupported": "추가 사용 지원",
      "waffoAutoRenew": "Waffo 자동 갱신"
    },
    "admin": {
      "windowLimit": "버스트 윈도우",
      "extraUsage": "추가 사용",
      "extraUsageSupported": "지원",
      "extraUsageDisabled": "비활성화",
      "waffoProductId": "Waffo 구독 상품 ID (선택)",
      "waffoProductIdPlaceholder": "PRD_... (비워 두면 일회성 결제)",
      "waffoProductIdHint": "입력 시 Waffo 결제에서 이 Waffo Pancake 정기 구독 상품을 사용하여 매 주기 자동으로 갱신 결제됩니다."
    }
  },
  "subscriptionProgress": {
    "windowShort": "{hours}h"
  },
  "userSubscriptions": {
    "rollingWindow": "롤링 윈도우 ({hours}시간)",
    "extraUsageTitle": "추가 사용 (종량제 잔액 오버플로)",
    "extraUsageDesc": "구독 한도에 도달하면 HTTP 429 오류를 반환하지 않고 선불 지갑 잔액으로 자동 과금하여 요청을 계속 처리합니다.",
    "extraUsageOn": "사용 중",
    "extraUsageOff": "꺼짐",
    "extraUsageEnabled": "추가 사용이 활성화되었습니다 — 한도 초과 시 지갑 잔액으로 과금됩니다",
    "extraUsageDisabled": "추가 사용이 비활성화되었습니다",
    "extraUsageUpdateFailed": "추가 사용 설정을 업데이트하지 못했습니다",
    "autoRenewTitle": "자동 갱신",
    "autoRenewOn": "사용 중",
    "autoRenewOff": "꺼짐",
    "autoRenewWalletDesc": "만료 전 지갑 잔액을 우선 사용하여 자동 갱신하며, 잔액이 부족한 경우 등록된 카드로 자동 결제를 시도합니다.",
    "autoRenewWaffoActive": "Waffo 자동 갱신",
    "autoRenewWaffoPastDue": "결제 연체",
    "autoRenewWaffoCanceling": "기간 종료 시 해지 예정",
    "autoRenewWaffoDesc": "이 구독은 Waffo에서 자동으로 결제됩니다. 결제 수단 변경이나 해지는 Waffo 고객 포털에서 관리하세요.",
    "manageInWaffoPortal": "Waffo 포털에서 관리",
    "autoRenewPlanLabel": "갱신 플랜",
    "autoRenewEnabled": "자동 갱신이 활성화되었습니다",
    "autoRenewDisabled": "자동 갱신이 비활성화되었습니다",
    "autoRenewUpdateFailed": "자동 갱신 설정을 업데이트하지 못했습니다",
    "waffoPortalOpenFailed": "Waffo 결제 포털을 열지 못했습니다",
    "autoRenewLastError": "최근 자동 갱신 오류: {error}"
  },
  "usdt": {
    "network": "네트워크",
    "scan": "지갑으로 QR 코드를 스캔하거나 주소를 복사하세요",
    "copy": "주소 복사",
    "status": {
      "disabled": "비활성화",
      "healthy": "정상",
      "error": "오류"
    },
    "admin": {
      "confirm": "{count}개 블록 확인 필요",
      "block": "확인된 블록",
      "saved": "USDT 설정이 저장되었습니다",
      "error": "USDT 설정을 불러오거나 저장하지 못했습니다"
    },
    "local": {
      "title": "내장 BEpusdt 결제",
      "intro": "고정 주소로 잔액 충전 및 구독용 USDT를 수령합니다. 별도의 결제 서버, 지갑 개인키 또는 시드 구문이 필요하지 않습니다.",
      "key": "노드 자격 증명을 암호화하려면 모든 노드에 동일하고 영구적인 TOTP_ENCRYPTION_KEY를 설정하세요.",
      "watching": "{count}건의 주문 확인 중",
      "enable": "새 주문 허용",
      "contract": "토큰 컨트랙트",
      "solid": "확정된(Solidified) 블록의 성공한 전송만 인정됩니다",
      "receive": "전용 수령 주소",
      "keep": "암호화된 엔드포인트가 저장되어 있습니다. 유지하려면 비워 두세요.",
      "tronKey": "선택 사항. 엔드포인트 변경 시 다시 입력하세요.",
      "hint": "네트워크별로 하나씩 저장하세요. 비활성화해도 진행 중인 주문은 계속 확인합니다. 확인이 모두 끝난 후 주소를 변경할 수 있습니다. 이벤트 조회를 지원하는 메인넷 API를 사용하세요.",
      "securityWarning": "읽기 전용 감시 모드: 공개 수령 주소만 입력하세요. 개인키, 시드 구문 또는 니모닉을 절대 붙여넣지 말고, 다른 결제나 자동 집금 시스템과 주소를 공유하지 마세요.",
      "approve": "메인넷 수령 주소와 노드를 확인했으며, 이 주소를 다른 결제나 자동 집금 없이 이 결제 전용으로 사용함을 확인합니다.",
      "save": "네트워크 설정 저장",
      "before": "1 USDT = $1입니다. 주문 매칭을 위해 0.01 USDT 미만의 고유 소수 금액이 추가되며 크레딧에는 포함되지 않습니다. 소수점 6자리를 지원하는 지갑을 사용하세요.",
      "exact": "정확한 입금 금액 (매칭 소수 포함)",
      "copyAmount": "정확한 금액 복사",
      "instruction": "{network} 네트워크로만 USDT를 전송하세요. QR 코드에는 주소만 포함됩니다. 수수료는 별도로 부담하고 위 금액을 한 번에 정확히 보내세요. 분할 송금이나 금액 불일치는 자동 반영되지 않습니다.",
      "confirmed": "입금이 확인되었습니다. 주문을 처리 중이니 다시 송금하지 마세요.",
      "review": "주문 처리에 실패했습니다. 다시 송금하지 말고 주문 번호와 트랜잭션 해시를 고객 지원에 전달하세요.",
      "waiting": "온체인 입금을 확인하는 중입니다. 송금 후 취소하거나 다시 결제하지 마세요. 페이지를 닫아도 확인은 계속됩니다.",
      "expired": "지금 송금하지 마세요. 만료 전에 블록에 포함된 결제는 계속 확인됩니다. 내 주문에서 결과를 확인하세요.",
      "resume": "QR 코드 보기",
      "unavailable": "이 주문은 종료되었거나 조회할 수 없습니다. 결제 전 내 주문에서 확인하세요.",
      "errors": {
        "USDT_BAD_ADDRESS": "메인넷 수령 주소와 체크섬을 확인하세요.",
        "USDT_PROBE_FAILED": "검증에 실패했습니다. 메인넷, 노드 자격 증명 및 이벤트 조회 권한을 확인하세요.",
        "USDT_NODE_REQUIRED": "HTTPS 엔드포인트와 해당 API 키를 함께 입력하세요.",
        "USDT_NODE_INVALID": "유효한 메인넷 HTTPS 엔드포인트를 입력하세요.",
        "USDT_CONFIG_CHANGED": "설정이 변경되었습니다. 새로고침 후 다시 시도하세요.",
        "USDT_IN_FLIGHT": "이전 주소의 주문 확인이 모두 끝날 때까지 기다리세요.",
        "USDT_ADDRESS_CONFLICT": "직접 입금 지갑과 분리된 별도 주소를 사용하세요.",
        "USDT_KEY_REQUIRED": "영구적인 TOTP_ENCRYPTION_KEY를 먼저 설정하세요.",
        "USDT_NETWORK_REQUIRED": "주문을 생성하기 전에 USDT 네트워크를 선택하세요.",
        "USDT_UNAVAILABLE": "현재 이 네트워크에서는 내장 USDT 결제를 사용할 수 없습니다."
      }
    }
  },
  festival
}
