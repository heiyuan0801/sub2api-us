export const GROWTH_LOCALES = [
  'en',
  'zh',
  'zh-TW',
  'ja',
  'ko',
  'es',
  'fr',
  'de',
  'pt-BR',
] as const

export type GrowthLocale = (typeof GROWTH_LOCALES)[number]

export interface GrowthCopy {
  payment: {
    parityBadge: string
    parityNote: string
  }
  modelPlaza: {
    saveTemplate: string
    capabilitiesTitle: string
    capabilities: {
      streaming: string
      toolCalling: string
      promptCaching: string
      vision: string
      reasoning: string
    }
  }
  codingTools: {
    sectionEyebrow: string
    sectionTitle: string
    sectionSubtitle: string
    apiKeyPreviewLabel: string
    apiKeyPreviewPlaceholder: string
    apiKeyPreviewNote: string
    copyButton: string
    copiedButton: string
    copyBaseUrlButton: string
    copiedBaseUrlButton: string
    sdkPythonTab: string
    sdkNodeTab: string
    tabs: {
      claudeCode: string
      codexCli: string
      cursor: string
      clineRoo: string
      opencode: string
      sdk: string
    }
    descriptions: {
      claudeCode: string
      codexCli: string
      cursor: string
      clineRoo: string
      opencode: string
      sdk: string
    }
    hints: {
      claudeCode: string
      codexCli: string
      cursor: string
      clineRoo: string
      opencode: string
      sdk: string
    }
    cursorSteps: {
      settingsPath: string
      apiKeyField: string
      baseUrlField: string
      modelTip: string
    }
    clineSteps: {
      settingsPath: string
      providerField: string
      baseUrlField: string
      apiKeyField: string
      anthropicOption: string
    }
  }
  spendCap: {
    quickPresetsLabel: string
    dailyPresetsLabel: string
    unlimited: string
    helperText: string
  }
  registerTrial: {
    badgeTemplate: string
  }
}

const EN_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT Billing',
    parityNote: '$1 paid = $1.00 API credit. Discounts apply automatically via route/group rates.',
  },
  modelPlaza: {
    saveTemplate: 'Save {percent}%',
    capabilitiesTitle: 'Model Capabilities',
    capabilities: {
      streaming: 'Streaming',
      toolCalling: 'Tool Calling',
      promptCaching: 'Prompt Caching',
      vision: 'Vision',
      reasoning: 'Reasoning',
    },
  },
  codingTools: {
    sectionEyebrow: '1-Click Tool Setup',
    sectionTitle: 'Connect your AI coding tools in seconds',
    sectionSubtitle: 'Copy a ready-to-run configuration for your editor, CLI agent, or SDK with this gateway Base URL pre-filled.',
    apiKeyPreviewLabel: 'API Key placeholder (local preview only)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'Stays in your browser only — never sent or stored.',
    copyButton: 'Copy',
    copiedButton: 'Copied',
    copyBaseUrlButton: 'Copy Base URL',
    copiedBaseUrlButton: 'Base URL Copied',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: 'Point Anthropic Claude Code directly at this gateway via shell variables or ~/.claude/settings.json.',
      codexCli: 'Configure OpenAI Codex CLI with Responses API support and an environment variable for your key.',
      cursor: 'Override OpenAI Base URL in Cursor Settings to route chats and Composer through your API key.',
      clineRoo: 'Set Cline or Roo Code to OpenAI Compatible (or Anthropic) with the gateway Base URL below.',
      opencode: 'Drop an opencode.json file in your workspace or ~/.config/opencode/ to connect OpenCode.',
      sdk: 'Use the official OpenAI or Anthropic SDKs with zero code rewrites — just swap base_url and api_key.',
    },
    hints: {
      claudeCode: 'Anthropic clients append /v1/messages automatically, so use the root gateway URL without /v1.',
      codexCli: 'Export SUB2API_API_KEY in your shell profile, then restart your terminal before running codex.',
      cursor: 'Open Cursor → Settings → Models → OpenAI API Key, enable "Override OpenAI Base URL", and click Verify.',
      clineRoo: 'Open the Cline / Roo Code settings panel (gear icon), pick OpenAI Compatible, and paste Base URL + API Key.',
      opencode: 'Restart OpenCode after saving opencode.json, then run /models to pick any enabled model.',
      sdk: 'OpenAI SDK expects the /v1 Base URL; Anthropic SDK expects the root Base URL without /v1.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'Add any model ID from Model Plaza under Custom Models if it is not listed by default.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'For Anthropic provider mode, enable "Use custom base URL" and set the root URL (without /v1).',
    },
  },
  spendCap: {
    quickPresetsLabel: 'Quick spend cap (USD)',
    dailyPresetsLabel: 'Quick daily cap (USD)',
    unlimited: 'Unlimited',
    helperText: 'Protect your balance from runaway agent loops.',
  },
  registerTrial: {
    badgeTemplate: 'New accounts can claim up to ${amount} free trial credit',
  },
}

const ZH_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT 计费',
    parityNote: '支付 $1 = 到账 $1.00 API 额度，渠道/分组折扣倍率将在调用时自动生效。',
  },
  modelPlaza: {
    saveTemplate: '省 {percent}%',
    capabilitiesTitle: '模型能力',
    capabilities: {
      streaming: '流式输出',
      toolCalling: '工具调用',
      promptCaching: '提示词缓存',
      vision: '视觉理解',
      reasoning: '深度推理',
    },
  },
  codingTools: {
    sectionEyebrow: '主流工具一键接入',
    sectionTitle: '数秒内接入主流 AI 编程工具',
    sectionSubtitle: '已自动填入当前站点 Base URL，直接复制配置即可用于 CLI Agent、编辑器或官方 SDK。',
    apiKeyPreviewLabel: 'API Key 预览替换（仅在本地生效）',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: '仅保留在当前浏览器内存中，不会上传或保存。',
    copyButton: '复制',
    copiedButton: '已复制',
    copyBaseUrlButton: '复制 Base URL',
    copiedBaseUrlButton: '已复制 Base URL',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: '通过终端环境变量或 ~/.claude/settings.json 将 Claude Code 指向当前网关。',
      codexCli: '配置 Codex CLI（Responses API），并使用环境变量安全加载 API Key。',
      cursor: '在 Cursor 设置中开启 Override OpenAI Base URL，即可将对话与 Composer 路由到当前网关。',
      clineRoo: '在 Cline 或 Roo Code 中选择 OpenAI Compatible（或 Anthropic）并填入下方 Base URL 与 Key。',
      opencode: '将 opencode.json 放入项目目录或 ~/.config/opencode/ 即可接入 OpenCode。',
      sdk: '无需修改业务逻辑，在官方 OpenAI 或 Anthropic SDK 中替换 base_url 与 api_key 即可。',
    },
    hints: {
      claudeCode: 'Anthropic 客户端会自动拼接 /v1/messages，因此 Base URL 请使用不带 /v1 的根地址。',
      codexCli: '在 Shell 配置中导出 SUB2API_API_KEY 并重新打开终端后再运行 codex。',
      cursor: '打开 Cursor → Settings → Models → OpenAI API Key，开启 Override OpenAI Base URL 并点击 Verify。',
      clineRoo: '打开 Cline / Roo Code 设置面板，选择 OpenAI Compatible 并粘贴 Base URL 与 API Key。',
      opencode: '保存 opencode.json 后重启 OpenCode，输入 /models 即可选择可用模型。',
      sdk: 'OpenAI SDK 请填写带 /v1 的地址；Anthropic SDK 请填写不带 /v1 的根地址。',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: '若默认列表未包含目标模型，可在 Custom Models 中添加模型广场的 Model ID。',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: '若使用 Anthropic 模式，请勾选 Use custom base URL 并填写不带 /v1 的根地址。',
    },
  },
  spendCap: {
    quickPresetsLabel: '快捷预算上限（USD）',
    dailyPresetsLabel: '快捷每日上限（USD）',
    unlimited: '不限额',
    helperText: '防止 Agent 异常循环消耗过多余额。',
  },
  registerTrial: {
    badgeTemplate: '新账号最高可领 ${amount} 免费体验额度',
  },
}

const ZH_TW_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT 計費',
    parityNote: '支付 $1 = 入帳 $1.00 API 額度，路由/分組折扣倍率將於呼叫時自動套用。',
  },
  modelPlaza: {
    saveTemplate: '省 {percent}%',
    capabilitiesTitle: '模型能力',
    capabilities: {
      streaming: '串流輸出',
      toolCalling: '工具呼叫',
      promptCaching: '提示詞快取',
      vision: '視覺理解',
      reasoning: '深度推理',
    },
  },
  codingTools: {
    sectionEyebrow: '主流工具一鍵接入',
    sectionTitle: '數秒內連接主流 AI 程式設計工具',
    sectionSubtitle: '已自動帶入目前站點 Base URL，直接複製即可用於編輯器、CLI Agent 或官方 SDK。',
    apiKeyPreviewLabel: 'API Key 預覽替換（僅在本地生效）',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: '僅保留於目前瀏覽器，不會傳送或儲存。',
    copyButton: '複製',
    copiedButton: '已複製',
    copyBaseUrlButton: '複製 Base URL',
    copiedBaseUrlButton: '已複製 Base URL',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: '透過環境變數或 ~/.claude/settings.json 將 Claude Code 指向目前閘道。',
      codexCli: '設定 Codex CLI（Responses API），並以環境變數安全載入 API Key。',
      cursor: '在 Cursor 設定中啟用 Override OpenAI Base URL，即可透過您的 API Key 路由請求。',
      clineRoo: '在 Cline 或 Roo Code 選擇 OpenAI Compatible（或 Anthropic）並填入下方設定。',
      opencode: '將 opencode.json 放於專案目錄或 ~/.config/opencode/ 即可連接 OpenCode。',
      sdk: '使用官方 OpenAI 或 Anthropic SDK，無須改寫程式碼，只要替換 base_url 與 api_key。',
    },
    hints: {
      claudeCode: 'Anthropic 用戶端會自動附加 /v1/messages，請使用不含 /v1 的根網址。',
      codexCli: '先在終端匯出 SUB2API_API_KEY，再重新開啟終端執行 codex。',
      cursor: '開啟 Cursor → Settings → Models → OpenAI API Key，啟用 Override OpenAI Base URL 並驗證。',
      clineRoo: '開啟 Cline / Roo Code 設定面板，選擇 OpenAI Compatible 並貼上 Base URL 與 API Key。',
      opencode: '儲存 opencode.json 後重啟 OpenCode，執行 /models 選擇模型。',
      sdk: 'OpenAI SDK 使用含 /v1 的網址；Anthropic SDK 使用不含 /v1 的根網址。',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: '可在 Custom Models 手動新增模型廣場中的任何 Model ID。',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: '若使用 Anthropic 模式，請啟用 Use custom base URL 並填入不含 /v1 的根網址。',
    },
  },
  spendCap: {
    quickPresetsLabel: '快速預算上限（USD）',
    dailyPresetsLabel: '快速每日上限（USD）',
    unlimited: '無上限',
    helperText: '防止 Agent 失控迴圈耗盡您的帳戶餘額。',
  },
  registerTrial: {
    badgeTemplate: '新帳號最高可領 ${amount} 免費體驗額度',
  },
}

const JA_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT 課金',
    parityNote: '$1 のお支払い = $1.00 の API クレジット。割引はルート・グループレートで自動適用されます。',
  },
  modelPlaza: {
    saveTemplate: '{percent}% OFF',
    capabilitiesTitle: 'モデル機能',
    capabilities: {
      streaming: 'ストリーミング',
      toolCalling: 'ツール呼び出し',
      promptCaching: 'プロンプトキャッシュ',
      vision: 'ビジョン',
      reasoning: '推論',
    },
  },
  codingTools: {
    sectionEyebrow: '1クリック設定ガイド',
    sectionTitle: '主要な AI コーディングツールを数秒で接続',
    sectionSubtitle: '現在のゲートウェイ Base URL を自動挿入済み。エディタ、CLI、SDK の設定をそのままコピーできます。',
    apiKeyPreviewLabel: 'API Key プレビュー（ブラウザ内のみ）',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'ブラウザ内でのみ置換され、送信・保存されません。',
    copyButton: 'コピー',
    copiedButton: 'コピー済み',
    copyBaseUrlButton: 'Base URL をコピー',
    copiedBaseUrlButton: 'コピー済み',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: '環境変数または ~/.claude/settings.json で Claude Code をこのゲートウェイに接続します。',
      codexCli: 'Responses API 対応の Codex CLI を設定し、環境変数からキーを読み込みます。',
      cursor: 'Cursor の設定で Override OpenAI Base URL を有効にしてリクエストをルーティングします。',
      clineRoo: 'Cline / Roo Code で OpenAI Compatible（または Anthropic）を選択し、Base URL を設定します。',
      opencode: 'プロジェクトまたは ~/.config/opencode/ に opencode.json を保存して接続します。',
      sdk: '公式 OpenAI / Anthropic SDK の base_url と api_key を差し替えるだけでそのまま動作します。',
    },
    hints: {
      claudeCode: 'Anthropic クライアントは /v1/messages を自動付与するため、/v1 なしのルート URL を指定してください。',
      codexCli: 'SUB2API_API_KEY をエクスポートしてターミナルを再起動してから codex を実行してください。',
      cursor: 'Cursor → Settings → Models → OpenAI API Key を開き、Override OpenAI Base URL を有効にして Verify を押します。',
      clineRoo: 'Cline / Roo Code の設定から OpenAI Compatible を選び、Base URL と API Key を貼り付けてください。',
      opencode: 'opencode.json 保存後に OpenCode を再起動し、/models でモデルを選択します。',
      sdk: 'OpenAI SDK は /v1 付き、Anthropic SDK は /v1 なしのベース URL を使用します。',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'リストにないモデルは Custom Models にモデル ID を追加してください。',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'Anthropic プロバイダを使う場合は Use custom base URL を有効にし、/v1 なしの URL を入力します。',
    },
  },
  spendCap: {
    quickPresetsLabel: 'クイック利用上限 (USD)',
    dailyPresetsLabel: '1日あたりの上限 (USD)',
    unlimited: '無制限',
    helperText: 'エージェントの暴走ループから残高を保護します。',
  },
  registerTrial: {
    badgeTemplate: '新規アカウントは最大 ${amount} の無料トライアルクレジットを獲得できます',
  },
}

const KO_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT 결제',
    parityNote: '$1 결제 = $1.00 API 크레딧 적립. 할인은 라우트/그룹 배율로 자동 적용됩니다.',
  },
  modelPlaza: {
    saveTemplate: '{percent}% 절약',
    capabilitiesTitle: '모델 기능',
    capabilities: {
      streaming: '스트리밍',
      toolCalling: '도구 호출',
      promptCaching: '프롬프트 캐싱',
      vision: '비전',
      reasoning: '추론',
    },
  },
  codingTools: {
    sectionEyebrow: '원클릭 도구 설정',
    sectionTitle: '주요 AI 코딩 도구를 몇 초 만에 연결하세요',
    sectionSubtitle: '현재 게이트웨이 Base URL이 자동 입력된 설정을 복사해 에디터, CLI, SDK에 바로 적용할 수 있습니다.',
    apiKeyPreviewLabel: 'API 키 미리보기 (브라우저 전용)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: '브라우저에서만 치환되며 서버로 전송되거나 저장되지 않습니다.',
    copyButton: '복사',
    copiedButton: '복사됨',
    copyBaseUrlButton: 'Base URL 복사',
    copiedBaseUrlButton: '복사됨',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: '환경 변수 또는 ~/.claude/settings.json으로 Claude Code를 이 게이트웨이에 연결합니다.',
      codexCli: 'Responses API를 사용하는 Codex CLI와 환경 변수 기반 키 인증을 설정합니다.',
      cursor: 'Cursor 설정에서 Override OpenAI Base URL을 활성화해 요청을 게이트웨이로 라우팅합니다.',
      clineRoo: 'Cline 또는 Roo Code에서 OpenAI Compatible(또는 Anthropic)을 선택해 연결합니다.',
      opencode: '프로젝트 또는 ~/.config/opencode/ 경로에 opencode.json을 저장해 연결합니다.',
      sdk: '공식 OpenAI / Anthropic SDK에서 base_url과 api_key만 변경하면 바로 사용할 수 있습니다.',
    },
    hints: {
      claudeCode: 'Anthropic 클라이언트는 /v1/messages를 자동 추가하므로 /v1 없는 루트 URL을 사용하세요.',
      codexCli: '셸 프로필에 SUB2API_API_KEY를 설정하고 터미널을 다시 연 뒤 codex를 실행하세요.',
      cursor: 'Cursor → Settings → Models에서 Override OpenAI Base URL을 켜고 Verify를 클릭하세요.',
      clineRoo: 'Cline / Roo Code 설정에서 OpenAI Compatible을 선택하고 Base URL과 API Key를 붙여넣으세요.',
      opencode: 'opencode.json 저장 후 OpenCode를 재시작하고 /models로 모델을 선택하세요.',
      sdk: 'OpenAI SDK는 /v1 포함 URL을, Anthropic SDK는 /v1 없는 루트 URL을 사용합니다.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: '목록에 없는 모델은 Custom Models에 모델 ID를 추가하세요.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'Anthropic 모드에서는 Use custom base URL을 켜고 /v1 없는 루트 URL을 입력하세요.',
    },
  },
  spendCap: {
    quickPresetsLabel: '빠른 지출 한도 (USD)',
    dailyPresetsLabel: '빠른 일일 한도 (USD)',
    unlimited: '무제한',
    helperText: '에이전트 무한 루프로부터 잔액을 보호합니다.',
  },
  registerTrial: {
    badgeTemplate: '신규 계정은 최대 ${amount} 무료 체험 크레딧을 받을 수 있습니다',
  },
}

const ES_COPY: GrowthCopy = {
  payment: {
    parityBadge: 'Facturación 1:1 USD / USDT',
    parityNote: '$1 pagado = $1.00 en crédito API. Los descuentos se aplican automáticamente según las tarifas de ruta/grupo.',
  },
  modelPlaza: {
    saveTemplate: 'Ahorra {percent}%',
    capabilitiesTitle: 'Capacidades del modelo',
    capabilities: {
      streaming: 'Streaming',
      toolCalling: 'Llamada a herramientas',
      promptCaching: 'Caché de prompts',
      vision: 'Visión',
      reasoning: 'Razonamiento',
    },
  },
  codingTools: {
    sectionEyebrow: 'Configuración en 1 clic',
    sectionTitle: 'Conecta tus herramientas de código con IA en segundos',
    sectionSubtitle: 'Copia una configuración lista para usar con la Base URL de este gateway ya rellenada.',
    apiKeyPreviewLabel: 'Vista previa de API Key (solo local)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'Permanece solo en tu navegador; nunca se envía ni se guarda.',
    copyButton: 'Copiar',
    copiedButton: 'Copiado',
    copyBaseUrlButton: 'Copiar Base URL',
    copiedBaseUrlButton: 'Base URL copiada',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: 'Apunta Claude Code directamente a este gateway mediante variables de entorno o ~/.claude/settings.json.',
      codexCli: 'Configura Codex CLI con la API Responses y tu clave en una variable de entorno.',
      cursor: 'Activa Override OpenAI Base URL en la configuración de Cursor para enrutar tus peticiones.',
      clineRoo: 'Configura Cline o Roo Code como OpenAI Compatible (o Anthropic) con esta Base URL.',
      opencode: 'Guarda opencode.json en tu proyecto o en ~/.config/opencode/ para conectar OpenCode.',
      sdk: 'Usa los SDK oficiales de OpenAI o Anthropic cambiando únicamente base_url y api_key.',
    },
    hints: {
      claudeCode: 'Los clientes de Anthropic añaden /v1/messages automáticamente; usa la URL raíz sin /v1.',
      codexCli: 'Exporta SUB2API_API_KEY en tu shell y reinicia la terminal antes de ejecutar codex.',
      cursor: 'Abre Cursor → Settings → Models → OpenAI API Key, activa Override OpenAI Base URL y pulsa Verify.',
      clineRoo: 'Abre los ajustes de Cline / Roo Code, elige OpenAI Compatible y pega Base URL + API Key.',
      opencode: 'Reinicia OpenCode tras guardar opencode.json y usa /models para elegir un modelo.',
      sdk: 'El SDK de OpenAI usa la URL con /v1; el de Anthropic usa la URL raíz sin /v1.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'Añade cualquier Model ID de Model Plaza en Custom Models si no aparece por defecto.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'Para el proveedor Anthropic, activa Use custom base URL e indica la URL raíz sin /v1.',
    },
  },
  spendCap: {
    quickPresetsLabel: 'Límite rápido de gasto (USD)',
    dailyPresetsLabel: 'Límite diario rápido (USD)',
    unlimited: 'Sin límite',
    helperText: 'Protege tu saldo frente a bucles descontrolados de agentes.',
  },
  registerTrial: {
    badgeTemplate: 'Las cuentas nuevas pueden reclamar hasta ${amount} en crédito de prueba gratis',
  },
}

const FR_COPY: GrowthCopy = {
  payment: {
    parityBadge: 'Facturation 1:1 USD / USDT',
    parityNote: '1 $ payé = 1,00 $ de crédit API. Les remises s’appliquent automatiquement selon les tarifs de route/groupe.',
  },
  modelPlaza: {
    saveTemplate: '-{percent}%',
    capabilitiesTitle: 'Capacités du modèle',
    capabilities: {
      streaming: 'Streaming',
      toolCalling: 'Appel d’outils',
      promptCaching: 'Cache de prompts',
      vision: 'Vision',
      reasoning: 'Raisonnement',
    },
  },
  codingTools: {
    sectionEyebrow: 'Configuration en 1 clic',
    sectionTitle: 'Connectez vos outils de code IA en quelques secondes',
    sectionSubtitle: 'Copiez une configuration prête à l’emploi avec l’URL de base de cette passerelle préremplie.',
    apiKeyPreviewLabel: 'Aperçu clé API (local uniquement)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'Reste uniquement dans votre navigateur — jamais envoyé ni enregistré.',
    copyButton: 'Copier',
    copiedButton: 'Copié',
    copyBaseUrlButton: 'Copier la Base URL',
    copiedBaseUrlButton: 'Base URL copiée',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: 'Connectez Claude Code à cette passerelle via les variables d’environnement ou ~/.claude/settings.json.',
      codexCli: 'Configurez Codex CLI avec l’API Responses et votre clé via variable d’environnement.',
      cursor: 'Activez Override OpenAI Base URL dans Cursor pour router vos requêtes via votre clé API.',
      clineRoo: 'Configurez Cline ou Roo Code sur OpenAI Compatible (ou Anthropic) avec cette Base URL.',
      opencode: 'Placez opencode.json dans votre projet ou ~/.config/opencode/ pour connecter OpenCode.',
      sdk: 'Utilisez les SDK officiels OpenAI ou Anthropic en remplaçant simplement base_url et api_key.',
    },
    hints: {
      claudeCode: 'Les clients Anthropic ajoutent /v1/messages automatiquement : utilisez l’URL racine sans /v1.',
      codexCli: 'Exportez SUB2API_API_KEY dans votre shell puis relancez votre terminal avant de lancer codex.',
      cursor: 'Ouvrez Cursor → Settings → Models → OpenAI API Key, activez Override OpenAI Base URL et cliquez sur Verify.',
      clineRoo: 'Ouvrez les paramètres Cline / Roo Code, choisissez OpenAI Compatible et collez Base URL + API Key.',
      opencode: 'Redémarrez OpenCode après avoir enregistré opencode.json puis lancez /models.',
      sdk: 'Le SDK OpenAI attend /v1 ; le SDK Anthropic attend l’URL racine sans /v1.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'Ajoutez n’importe quel Model ID depuis Model Plaza dans Custom Models si besoin.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'Pour le mode Anthropic, activez Use custom base URL avec l’URL racine sans /v1.',
    },
  },
  spendCap: {
    quickPresetsLabel: 'Plafond rapide (USD)',
    dailyPresetsLabel: 'Plafond quotidien rapide (USD)',
    unlimited: 'Illimité',
    helperText: 'Protégez votre solde contre les boucles d’agents incontrôlées.',
  },
  registerTrial: {
    badgeTemplate: 'Les nouveaux comptes peuvent obtenir jusqu’à ${amount} de crédit d’essai gratuit',
  },
}

const DE_COPY: GrowthCopy = {
  payment: {
    parityBadge: '1:1 USD / USDT Abrechnung',
    parityNote: '$1 bezahlt = $1.00 API-Guthaben. Rabatte gelten automatisch über Routen-/Gruppentarife.',
  },
  modelPlaza: {
    saveTemplate: '{percent}% sparen',
    capabilitiesTitle: 'Modellfähigkeiten',
    capabilities: {
      streaming: 'Streaming',
      toolCalling: 'Tool Calling',
      promptCaching: 'Prompt Caching',
      vision: 'Vision',
      reasoning: 'Reasoning',
    },
  },
  codingTools: {
    sectionEyebrow: '1-Klick-Setup',
    sectionTitle: 'KI-Coding-Tools in Sekunden verbinden',
    sectionSubtitle: 'Kopiere eine fertige Konfiguration mit vorausgefüllter Gateway-Base-URL für Editor, CLI oder SDK.',
    apiKeyPreviewLabel: 'API-Key-Vorschau (nur lokal)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'Bleibt nur im Browser — wird niemals gesendet oder gespeichert.',
    copyButton: 'Kopieren',
    copiedButton: 'Kopiert',
    copyBaseUrlButton: 'Base URL kopieren',
    copiedBaseUrlButton: 'Base URL kopiert',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: 'Verbinde Claude Code über Umgebungsvariablen oder ~/.claude/settings.json direkt mit diesem Gateway.',
      codexCli: 'Konfiguriere Codex CLI mit Responses API und API-Key per Umgebungsvariable.',
      cursor: 'Aktiviere Override OpenAI Base URL in den Cursor-Einstellungen für deine Anfragen.',
      clineRoo: 'Wähle in Cline oder Roo Code OpenAI Compatible (oder Anthropic) mit dieser Base URL.',
      opencode: 'Speichere opencode.json im Projekt oder in ~/.config/opencode/ für OpenCode.',
      sdk: 'Nutze offizielle OpenAI- oder Anthropic-SDKs — einfach base_url und api_key austauschen.',
    },
    hints: {
      claudeCode: 'Anthropic-Clients hängen /v1/messages automatisch an — verwende die Root-URL ohne /v1.',
      codexCli: 'Exportiere SUB2API_API_KEY in deiner Shell und starte das Terminal neu, bevor du codex startest.',
      cursor: 'Öffne Cursor → Settings → Models → OpenAI API Key, aktiviere Override OpenAI Base URL und klicke auf Verify.',
      clineRoo: 'Öffne die Cline / Roo Code Einstellungen, wähle OpenAI Compatible und füge Base URL + API Key ein.',
      opencode: 'Starte OpenCode nach dem Speichern von opencode.json neu und nutze /models.',
      sdk: 'Das OpenAI-SDK benötigt /v1; das Anthropic-SDK nutzt die Root-URL ohne /v1.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'Füge fehlende Model-IDs aus dem Model Plaza einfach unter Custom Models hinzu.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'Aktiviere im Anthropic-Modus Use custom base URL und verwende die Root-URL ohne /v1.',
    },
  },
  spendCap: {
    quickPresetsLabel: 'Schnelles Ausgabenlimit (USD)',
    dailyPresetsLabel: 'Schnelles Tageslimit (USD)',
    unlimited: 'Unbegrenzt',
    helperText: 'Schützt dein Guthaben vor außer Kontrolle geratenen Agent-Schleifen.',
  },
  registerTrial: {
    badgeTemplate: 'Neue Konten erhalten bis zu ${amount} kostenloses Startguthaben',
  },
}

const PT_BR_COPY: GrowthCopy = {
  payment: {
    parityBadge: 'Cobrança 1:1 USD / USDT',
    parityNote: '$1 pago = $1.00 em crédito de API. Descontos são aplicados automaticamente pelas taxas de rota/grupo.',
  },
  modelPlaza: {
    saveTemplate: 'Economize {percent}%',
    capabilitiesTitle: 'Recursos do modelo',
    capabilities: {
      streaming: 'Streaming',
      toolCalling: 'Chamada de ferramentas',
      promptCaching: 'Cache de prompt',
      vision: 'Visão',
      reasoning: 'Raciocínio',
    },
  },
  codingTools: {
    sectionEyebrow: 'Configuração em 1 clique',
    sectionTitle: 'Conecte suas ferramentas de código com IA em segundos',
    sectionSubtitle: 'Copie a configuração pronta com a Base URL deste gateway preenchida automaticamente.',
    apiKeyPreviewLabel: 'Pré-visualização da API Key (apenas local)',
    apiKeyPreviewPlaceholder: 'YOUR_API_KEY',
    apiKeyPreviewNote: 'Fica apenas no seu navegador — nunca é enviada nem salva.',
    copyButton: 'Copiar',
    copiedButton: 'Copiado',
    copyBaseUrlButton: 'Copiar Base URL',
    copiedBaseUrlButton: 'Base URL copiada',
    sdkPythonTab: 'Python',
    sdkNodeTab: 'TypeScript / Node',
    tabs: {
      claudeCode: 'Claude Code',
      codexCli: 'Codex CLI',
      cursor: 'Cursor',
      clineRoo: 'Cline / Roo Code',
      opencode: 'OpenCode',
      sdk: 'OpenAI / Anthropic SDK',
    },
    descriptions: {
      claudeCode: 'Aponte o Claude Code diretamente para este gateway via variáveis de ambiente ou ~/.claude/settings.json.',
      codexCli: 'Configure o Codex CLI com a API Responses e sua chave em uma variável de ambiente.',
      cursor: 'Ative Override OpenAI Base URL nas configurações do Cursor para rotear suas chamadas.',
      clineRoo: 'Configure Cline ou Roo Code como OpenAI Compatible (ou Anthropic) com a Base URL abaixo.',
      opencode: 'Salve opencode.json no projeto ou em ~/.config/opencode/ para conectar o OpenCode.',
      sdk: 'Use os SDKs oficiais da OpenAI ou Anthropic trocando apenas base_url e api_key.',
    },
    hints: {
      claudeCode: 'Clientes Anthropic adicionam /v1/messages automaticamente; use a URL raiz sem /v1.',
      codexCli: 'Exporte SUB2API_API_KEY no seu shell e reinicie o terminal antes de executar codex.',
      cursor: 'Abra Cursor → Settings → Models → OpenAI API Key, ative Override OpenAI Base URL e clique em Verify.',
      clineRoo: 'Abra as configurações do Cline / Roo Code, escolha OpenAI Compatible e cole Base URL + API Key.',
      opencode: 'Reinicie o OpenCode após salvar opencode.json e execute /models para escolher o modelo.',
      sdk: 'O SDK OpenAI usa a URL com /v1; o SDK Anthropic usa a URL raiz sem /v1.',
    },
    cursorSteps: {
      settingsPath: 'Cursor → Settings → Models',
      apiKeyField: 'OpenAI API Key',
      baseUrlField: 'Override OpenAI Base URL',
      modelTip: 'Adicione qualquer Model ID do Model Plaza em Custom Models se não estiver listado.',
    },
    clineSteps: {
      settingsPath: 'Cline / Roo Code → Settings (⚙)',
      providerField: 'API Provider: OpenAI Compatible',
      baseUrlField: 'Base URL',
      apiKeyField: 'API Key',
      anthropicOption: 'No modo Anthropic, ative Use custom base URL e use a URL raiz sem /v1.',
    },
  },
  spendCap: {
    quickPresetsLabel: 'Limite rápido de gasto (USD)',
    dailyPresetsLabel: 'Limite diário rápido (USD)',
    unlimited: 'Ilimitado',
    helperText: 'Proteja seu saldo contra loops descontrolados de agentes.',
  },
  registerTrial: {
    badgeTemplate: 'Novas contas podem resgatar até ${amount} em crédito de teste grátis',
  },
}

const COPY_BY_LOCALE: Record<GrowthLocale, GrowthCopy> = {
  en: EN_COPY,
  zh: ZH_COPY,
  'zh-TW': ZH_TW_COPY,
  ja: JA_COPY,
  ko: KO_COPY,
  es: ES_COPY,
  fr: FR_COPY,
  de: DE_COPY,
  'pt-BR': PT_BR_COPY,
}

function unwrapLocaleInput(locale: unknown): string {
  if (typeof locale === 'string') return locale
  if (locale && typeof locale === 'object' && 'value' in locale) {
    const val = (locale as { value?: unknown }).value
    return typeof val === 'string' ? val : ''
  }
  return ''
}

export function resolveGrowthLocale(locale?: unknown): GrowthLocale {
  const raw = unwrapLocaleInput(locale).trim().replace(/_/g, '-')
  if (!raw) return 'en'
  if (raw in COPY_BY_LOCALE) return raw as GrowthLocale
  const lower = raw.toLowerCase()
  if (/^zh-(?:hant|tw|hk|mo)(?:-|$)/.test(lower)) return 'zh-TW'
  if (/^zh(?:-|$)/.test(lower)) return 'zh'
  if (/^pt(?:-|$)/.test(lower)) return 'pt-BR'
  const primary = lower.split('-')[0]
  if (primary in COPY_BY_LOCALE) return primary as GrowthLocale
  return 'en'
}

export function getGrowthCopy(locale?: unknown): GrowthCopy {
  return COPY_BY_LOCALE[resolveGrowthLocale(locale)]
}

export function formatSavePercent(locale: unknown, percent: number): string {
  const safePercent = Math.max(1, Math.round(percent))
  return getGrowthCopy(locale).modelPlaza.saveTemplate.replace('{percent}', String(safePercent))
}

export type CodingToolTabId =
  | 'claude-code'
  | 'codex-cli'
  | 'cursor'
  | 'cline-roo'
  | 'opencode'
  | 'sdk'

export interface CodingToolSnippetBlock {
  id: string
  label: string
  content: string
  hint?: string
}

export function normalizeGatewayRoot(rawUrl: string): string {
  const trimmed = rawUrl.trim()
  if (!trimmed) return 'https://your-gateway.example'
  return trimmed.replace(/\/+$/, '').replace(/\/v1$/i, '')
}

export function buildCursorGuideBlocks(baseUrl: string, apiKey: string, locale?: unknown): CodingToolSnippetBlock[] {
  const root = normalizeGatewayRoot(baseUrl)
  const v1 = `${root}/v1`
  const copy = getGrowthCopy(locale).codingTools
  return [
    {
      id: 'cursor-settings',
      label: copy.cursorSteps.settingsPath,
      hint: copy.hints.cursor,
      content: `${copy.cursorSteps.baseUrlField}: ${v1}
${copy.cursorSteps.apiKeyField}: ${apiKey}

# ${copy.cursorSteps.modelTip}`,
    },
  ]
}

export function buildClineGuideBlocks(baseUrl: string, apiKey: string, locale?: unknown): CodingToolSnippetBlock[] {
  const root = normalizeGatewayRoot(baseUrl)
  const v1 = `${root}/v1`
  const copy = getGrowthCopy(locale).codingTools
  return [
    {
      id: 'cline-openai',
      label: `${copy.clineSteps.settingsPath} · OpenAI Compatible`,
      hint: copy.hints.clineRoo,
      content: `${copy.clineSteps.providerField}
${copy.clineSteps.baseUrlField}: ${v1}
${copy.clineSteps.apiKeyField}: ${apiKey}
Model ID: claude-sonnet-4-6  # or gpt-4o / deepseek-chat`,
    },
    {
      id: 'cline-anthropic',
      label: `${copy.clineSteps.settingsPath} · Anthropic`,
      hint: copy.clineSteps.anthropicOption,
      content: `API Provider: Anthropic
Use custom base URL: ${root}
Anthropic API Key: ${apiKey}`,
    },
  ]
}

export function buildSdkGuideBlocks(
  baseUrl: string,
  apiKey: string,
  lang: 'python' | 'node' = 'python',
  locale?: unknown,
): CodingToolSnippetBlock[] {
  const root = normalizeGatewayRoot(baseUrl)
  const v1 = `${root}/v1`
  const copy = getGrowthCopy(locale).codingTools

  if (lang === 'node') {
    return [
      {
        id: 'sdk-openai-node',
        label: 'OpenAI SDK (TypeScript / Node)',
        hint: copy.hints.sdk,
        content: `import OpenAI from "openai";

const client = new OpenAI({
  apiKey: "${apiKey}",
  baseURL: "${v1}",
});

const response = await client.chat.completions.create({
  model: "gpt-4o",
  messages: [{ role: "user", content: "Say hello in one sentence." }],
});
console.log(response.choices[0].message.content);`,
      },
      {
        id: 'sdk-anthropic-node',
        label: 'Anthropic SDK (TypeScript / Node)',
        content: `import Anthropic from "@anthropic-ai/sdk";

const client = new Anthropic({
  apiKey: "${apiKey}",
  baseURL: "${root}",
});

const message = await client.messages.create({
  model: "claude-sonnet-4-6",
  max_tokens: 256,
  messages: [{ role: "user", content: "Say hello in one sentence." }],
});
console.log(message.content);`,
      },
    ]
  }

  return [
    {
      id: 'sdk-openai-python',
      label: 'OpenAI SDK (Python)',
      hint: copy.hints.sdk,
      content: `from openai import OpenAI

client = OpenAI(
    api_key="${apiKey}",
    base_url="${v1}",
)

response = client.chat.completions.create(
    model="gpt-4o",
    messages=[{"role": "user", "content": "Say hello in one sentence."}],
)
print(response.choices[0].message.content)`,
    },
    {
      id: 'sdk-anthropic-python',
      label: 'Anthropic SDK (Python)',
      content: `import anthropic

client = anthropic.Anthropic(
    api_key="${apiKey}",
    base_url="${root}",
)

message = client.messages.create(
    model="claude-sonnet-4-6",
    max_tokens=256,
    messages=[{"role": "user", "content": "Say hello in one sentence."}],
)
print(message.content)`,
    },
  ]
}

export function buildQuickstartToolBlocks(
  tool: CodingToolTabId,
  baseUrl: string,
  apiKey: string,
  options?: { sdkLang?: 'python' | 'node'; locale?: unknown; siteName?: string },
): CodingToolSnippetBlock[] {
  const root = normalizeGatewayRoot(baseUrl)
  const v1 = `${root}/v1`
  const key = apiKey.trim() || 'YOUR_API_KEY'
  const locale = options?.locale
  const providerDisplayName = (options?.siteName || '').trim() || 'API Gateway'
  const copy = getGrowthCopy(locale).codingTools

  switch (tool) {
    case 'claude-code':
      return [
        {
          id: 'claude-code-env',
          label: 'Terminal (macOS / Linux)',
          hint: copy.hints.claudeCode,
          content: `export ANTHROPIC_BASE_URL="${root}"
export ANTHROPIC_AUTH_TOKEN="${key}"
export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`,
        },
        {
          id: 'claude-code-settings',
          label: '~/.claude/settings.json',
          content: JSON.stringify(
            {
              $schema: 'https://json.schemastore.org/claude-code-settings.json',
              env: {
                ANTHROPIC_BASE_URL: root,
                ANTHROPIC_AUTH_TOKEN: key,
                CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: '1',
              },
            },
            null,
            2,
          ),
        },
      ]
    case 'codex-cli':
      return [
        {
          id: 'codex-env',
          label: 'Terminal (macOS / Linux)',
          hint: copy.hints.codexCli,
          content: `export SUB2API_API_KEY="${key}"`,
        },
        {
          id: 'codex-config',
          label: '~/.codex/config.toml',
          content: `model_provider = "gateway"
model = "gpt-5.3-codex"

[model_providers.gateway]
name = "${providerDisplayName.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"
base_url = "${v1}"
env_key = "SUB2API_API_KEY"
wire_api = "responses"
requires_openai_auth = false`,
        },
      ]
    case 'cursor':
      return buildCursorGuideBlocks(root, key, locale)
    case 'cline-roo':
      return buildClineGuideBlocks(root, key, locale)
    case 'opencode':
      return [
        {
          id: 'opencode-json',
          label: 'opencode.json',
          hint: copy.hints.opencode,
          content: JSON.stringify(
            {
              $schema: 'https://opencode.ai/config.json',
              provider: {
                gateway: {
                  npm: '@ai-sdk/openai-compatible',
                  name: providerDisplayName,
                  options: {
                    baseURL: v1,
                    apiKey: key,
                  },
                  models: {
                    'claude-sonnet-4-6': { name: 'Claude Sonnet 4.6' },
                    'gpt-4o': { name: 'GPT-4o' },
                  },
                },
              },
            },
            null,
            2,
          ),
        },
      ]
    case 'sdk':
      return buildSdkGuideBlocks(root, key, options?.sdkLang ?? 'python', locale)
  }
}

