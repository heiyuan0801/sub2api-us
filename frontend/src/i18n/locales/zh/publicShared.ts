export default {
  // Groups (shared)
  groups: {
    subscription: '订阅'
  },

  // Model Plaza (public group/model pricing showcase)
  modelPlaza: {
    title: '模型广场',
    description: '按分组浏览可用模型与价格',
    loading: '加载中...',
    empty: '暂无可展示的分组',
    loadFailed: '加载模型广场失败',
    noSearchResult: '没有匹配的模型',
    anonymousHint: '当前仅展示公开可见模型；登录后可能开放更多旗舰模型、专属分组与个人费率。',
    filters: {
      platformLabel: '平台',
      groupLabel: '分组',
      allGroups: '全部分组',
      rateLabel: '倍率',
      allRates: '全部倍率',
      modelLabel: '模型',
      searchPlaceholder: '搜索模型名称',
      all: '全部',
      resetFilters: '重置筛选',
      clearFilters: '清空筛选',
      autoRelaxedHint: '已自动放宽冲突筛选项'
    },
    badges: {
      exclusive: '专属分组',
      subscription: '订阅'
    },
    detail: {
      noModels: '该分组暂未配置模型',
      noPricing: '未配置定价',
      peakNote: '高峰时段 {window} 计费倍率 ×{multiplier}',
      independentRateItemImage: '生图 ×{multiplier}',
      independentRateItemVideo: '视频 ×{multiplier}',
      independentRateItemTool: '工具 ×{multiplier}',
      independentRateNote: '独立计费倍率：{items}（按固定倍率计费，不随分组或个人倍率变动）',
      longContextDisabledNote: '该分组未启用长上下文阶梯计费，超阈值请求仍按基础档计费，官方阶梯仅供参考'
    },
    table: {
      model: '模型',
      copyModelId: '复制模型 ID {model}',
      input: '输入',
      output: '输出',
      cache: '缓存',
      cacheWrite: '写入',
      cacheRead: '读取',
      cacheWriteShort: '写',
      cacheReadShort: '读',
      tierHint: '按单次请求的总上下文（输入 + 缓存写入 + 缓存读取）所在档位对整单计价',
      tierHintMarginal: '仅超过阈值的部分按该档计价，输出不加价',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: '最终转发的思考等级为 {effort} 时，整次请求的计费与额度消耗乘以 {multiplier}；未配置的等级按 1 倍计费',
      marginalBadge: '超出部分计价',
      timePricingHint: '按 {timezone} 时间，该时段内发起的请求按 {rate}x 计费（折扣倍率 {base} × 时段倍率 {multiplier}）',
      timePricingHintWeekdays:
        '按 {timezone} 时间，仅工作日（周一至周五）该时段内发起的请求按 {rate}x 计费（折扣倍率 {base} × 时段倍率 {multiplier}），周末全天按标准价',
      timePricingHintPeak: '；该倍率未含高峰倍率，与高峰时段 {window} 重叠的部分实付再乘 ×{multiplier}',
      timePricingRowHint: '按 {timezone} 时间，在该时段内发起的请求按本行价格计费',
      timePricingRowHintWeekdays:
        '按 {timezone} 时间，仅工作日（周一至周五）在该时段内发起的请求按本行价格计费，周末全天按标准价',
      timePricingRowHintPeak: '；本行价格未含高峰倍率，与高峰时段 {window} 重叠的部分实付再乘 ×{multiplier}',
      timePricingPeak: '高峰',
      timePricingWeekdays: '工作日',
      timePricingRateHint: '生效倍率 {rate} × 时段倍率 {multiplier}',
      paidPrice: '实付价格(折后)',
      officialPrice: '官方价格',
      customReference: '自定义价',
      customReferenceHint: '本分组为该模型配置了自定义价格；参考价列显示你的自定义起步价，长上下文阶梯仍沿用官方预设。',
      rate: '折扣倍率',
      unitPerMillion: '$ / 1M token',
      unitPerMillionCny: '¥ / 1M token',
      unitPerMillionNeutral: '/ 1M token',
      perUnitRequest: '/ 次',
      perUnitImage: '/ 张',
      perUnitVideo: '/ 秒',
      perUnitPage: '/ 页',
      perUnitMillionChars: '/ 百万字符',
      perUnitHour: '/ 小时',
      perRequest: '按次计费',
      perImage: '按图片计费',
      perVideo: '按秒计费',
      perTool: '工具计费',
      billingLabel: '账单标识',
      toolSearch: '网页与图片搜索',
      toolFetch: '网页抓取',
      toolOcr: '文档识别 OCR',
      toolTts: '语音合成 TTS',
      toolAsr: '语音识别 ASR',
      videoCapabilitiesTitle: '多模态与视频能力参数',
      videoDuration: '时长范围',
      videoResolutions: '分辨率档位',
      videoRefImages: '参考图上限',
      videoRefVideos: '参考视频上限',
      videoRefAudios: '参考音频上限',
      videoRefImagesLimit: '最多 {count} 张',
      videoRefVideosLimit: '最多 {count} 段',
      videoRefAudiosLimit: '最多 {count} 段',
      videoRefImagesShort: '图 ≤{count}',
      videoRefVideosShort: '视 ≤{count}',
      videoRefAudiosShort: '音 ≤{count}',
      videoFirstLastFrame: '首尾帧控制 (first_frame / last_frame)',
      videoFirstLastFrameShort: '首尾帧',
      videoEditExtend: '视频编辑 / 延长 (edit / extend)',
      videoEditExtendShort: '编辑/延长',
      videoRefBilling: '参考视频计费说明',
      videoSupported: '支持',
      videoUnsupported: '不支持'
    },
    nav: {
      login: '登录',
      backToDashboard: '回到后台'
    }
  },

  // Empty States
  empty: {
    noData: '暂无数据'
  },

  // Pagination
  pagination: {
    showing: '显示',
    to: '至',
    of: '共',
    results: '条结果',
    page: '页',
    pageOf: '第 {page} / {total} 页',
    pageOfAtLeast: '第 {page} 页，至少 {total} 页',
    ofAtLeast: '至少',
    previous: '上一页',
    next: '下一页',
    perPage: '每页',
    goToPage: '跳转到第 {page} 页',
    jumpTo: '跳转页',
    jumpPlaceholder: '页码',
    jumpAction: '跳转'
  },

  // Errors
  errors: {
    somethingWentWrong: '出错了',
    pageNotFound: '页面未找到',
    pageNotFoundDescription: '您访问的页面不存在或已被移动。',
    goBack: '返回上一页',
    goToDashboard: '前往控制台',
    goToHome: '返回首页',
    needHelp: '需要帮助？',
    contactSupport: '联系支持',
    unauthorized: '未授权',
    forbidden: '禁止访问',
    serverError: '服务器错误',
    networkError: '网络错误',
    timeout: '请求超时',
    tryAgain: '请重试'
  }
}
