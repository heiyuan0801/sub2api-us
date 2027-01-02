export default {
  // Groups (shared)
  groups: {
    subscription: 'Sub'
  },

  // Model Plaza (public group/model pricing showcase)
  modelPlaza: {
    title: 'Model Plaza',
    description: 'Browse available models and pricing by group',
    loading: 'Loading...',
    empty: 'No groups to display',
    loadFailed: 'Failed to load model plaza',
    noSearchResult: 'No matching models',
    anonymousHint: 'Showing publicly visible models. Additional flagship models, exclusive groups, and personal rates may be available after signing in.',
    filters: {
      platformLabel: 'Platform',
      groupLabel: 'Group',
      allGroups: 'All groups',
      rateLabel: 'Rate',
      allRates: 'All rates',
      modelLabel: 'Model',
      searchPlaceholder: 'Search models',
      all: 'All',
      resetFilters: 'Reset filters',
      clearFilters: 'Clear filters',
      autoRelaxedHint: 'Conflicting filter automatically reset to All'
    },
    badges: {
      exclusive: 'Exclusive',
      subscription: 'Subscription'
    },
    detail: {
      noModels: 'No models configured for this group',
      noPricing: 'Pricing not configured',
      peakNote: 'Peak hours {window}: billing rate ×{multiplier}',
      independentRateItemImage: 'Image ×{multiplier}',
      independentRateItemVideo: 'Video ×{multiplier}',
      independentRateItemTool: 'Tools ×{multiplier}',
      independentRateNote: 'Independent billing rate: {items} (fixed multiplier; does not inherit group or personal rate)',
      longContextDisabledNote: 'Long-context tier pricing is disabled for this group: requests above the threshold are billed at the base tier; official tiers are for reference only'
    },
    table: {
      model: 'Model',
      copyModelId: 'Copy model ID {model}',
      input: 'Input',
      output: 'Output',
      cache: 'Cache',
      cacheWrite: 'Write',
      cacheRead: 'Read',
      cacheWriteShort: 'W',
      cacheReadShort: 'R',
      tierHint: 'The whole request is billed at the tier matching its total context (input + cache write + cache read)',
      tierHintMarginal: 'Only the portion above the threshold is billed at this tier; output is unaffected',
      reasoningMultiplierBadge: '{effort} ×{multiplier}',
      reasoningMultiplierHint: 'When the forwarded reasoning effort is {effort}, billing and quota usage for the request are multiplied by {multiplier}. Unconfigured levels use 1×',
      marginalBadge: 'excess-only tiers',
      timePricingHint: 'Requests made in this period ({timezone} time) are billed at {rate}x (rate {base} × period multiplier {multiplier})',
      timePricingHintWeekdays:
        'On weekdays (Mon–Fri) only, requests made in this period ({timezone} time) are billed at {rate}x (rate {base} × period multiplier {multiplier}); weekends use the standard price',
      timePricingHintPeak:
        '; this rate excludes the peak-hour rate — where the period overlaps the peak hours {window}, the overlapping portion is additionally multiplied by ×{multiplier}',
      timePricingRowHint: 'Requests made within this period ({timezone} time) are billed at the prices in this row',
      timePricingRowHintWeekdays:
        'On weekdays (Mon–Fri) only, requests made within this period ({timezone} time) are billed at the prices in this row; weekends use the standard prices',
      timePricingRowHintPeak:
        '; prices in this row exclude the peak-hour rate — where this period overlaps the peak hours {window}, the overlapping portion is additionally multiplied by ×{multiplier}',
      timePricingPeak: 'Peak',
      timePricingWeekdays: 'Weekdays',
      timePricingRateHint: 'Effective rate {rate} × period multiplier {multiplier}',
      paidPrice: 'Your Price (Discounted)',
      officialPrice: 'Official Price',
      customReference: 'Custom',
      customReferenceHint: 'This group has a custom price for this model; the reference column shows your custom base price, while long-context tiers still follow the official preset.',
      rate: 'Rate',
      unitPerMillion: '$ / 1M tokens',
      unitPerMillionCny: '¥ / 1M tokens',
      unitPerMillionNeutral: '/ 1M tokens',
      perUnitRequest: '/ request',
      perUnitImage: '/ image',
      perUnitVideo: '/ s',
      perUnitPage: '/ page',
      perUnitMillionChars: '/ 1M chars',
      perUnitHour: '/ hr',
      perRequest: 'Per request',
      perImage: 'Per image',
      perVideo: 'Per second',
      perTool: 'Tool',
      billingLabel: 'Billing ID',
      toolSearch: 'Web & Image Search',
      toolFetch: 'Web Fetch',
      toolOcr: 'Document OCR',
      toolTts: 'Speech TTS',
      toolAsr: 'Speech ASR',
      videoCapabilitiesTitle: 'Video & Multimodal Capabilities',
      videoDuration: 'Duration',
      videoResolutions: 'Resolutions',
      videoRefImages: 'Max Ref Images',
      videoRefVideos: 'Max Ref Videos',
      videoRefAudios: 'Max Ref Audios',
      videoRefImagesLimit: 'Up to {count}',
      videoRefVideosLimit: 'Up to {count}',
      videoRefAudiosLimit: 'Up to {count}',
      videoRefImagesShort: 'Img ≤{count}',
      videoRefVideosShort: 'Vid ≤{count}',
      videoRefAudiosShort: 'Aud ≤{count}',
      videoFirstLastFrame: 'First / Last Frame Control',
      videoFirstLastFrameShort: 'First/Last',
      videoEditExtend: 'Video Edit / Extend',
      videoEditExtendShort: 'Edit/Extend',
      videoRefBilling: 'Ref Video Billing',
      videoSupported: 'Supported',
      videoUnsupported: 'Not supported'
    },
    nav: {
      login: 'Sign In',
      backToDashboard: 'Back to Console'
    }
  },

  // Empty States
  empty: {
    noData: 'No data found'
  },

  // Pagination
  pagination: {
    showing: 'Showing',
    to: 'to',
    of: 'of',
    results: 'results',
    page: 'Page',
    pageOf: 'Page {page} of {total}',
    pageOfAtLeast: 'Page {page} of at least {total}',
    ofAtLeast: 'of at least',
    previous: 'Previous',
    next: 'Next',
    perPage: 'Per page',
    goToPage: 'Go to page {page}',
    jumpTo: 'Jump to',
    jumpPlaceholder: 'Page',
    jumpAction: 'Go'
  },

  // Errors
  errors: {
    somethingWentWrong: 'Something went wrong',
    pageNotFound: 'Page not found',
    pageNotFoundDescription: 'The page you are looking for doesn\'t exist or has been moved.',
    goBack: 'Go Back',
    goToDashboard: 'Go to Dashboard',
    goToHome: 'Go to Home',
    needHelp: 'Need help?',
    contactSupport: 'Contact support',
    unauthorized: 'Unauthorized',
    forbidden: 'Forbidden',
    serverError: 'Server error',
    networkError: 'Network error',
    timeout: 'Request timeout',
    tryAgain: 'Please try again'
  }
}
