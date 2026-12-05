export type PlaygroundMode = 'chat' | 'image'
export type PlaygroundProtocolChoice = 'auto' | 'openai' | 'anthropic'
export type ResolvedProtocol = 'openai' | 'anthropic'
export type RunStatus = 'idle' | 'streaming' | 'completed' | 'stopped' | 'error'

export type ImageSizeOption =
  | 'auto'
  | '1024x1024'
  | '1024x1536'
  | '1536x1024'
  | '1792x1024'
  | '1024x1792'

export type ImageQualityOption =
  | 'auto'
  | 'standard'
  | 'hd'
  | 'low'
  | 'medium'
  | 'high'

export type AllowedVisionMimeType = 'image/png' | 'image/jpeg' | 'image/webp'

export interface PlaygroundModelEntry {
  id: string
  displayName: string
  source: 'key' | 'plaza'
  platform: string
  isImageModel: boolean
  billingMode: string
  groupId: number | null
  groupName: string
  rate: number | null
  baseInput: number | null
  baseOutput: number | null
  effectiveInput: number | null
  effectiveOutput: number | null
  savingsPercent: number | null
  priceLine: string
  optionLabel: string
}

export interface ChatAttachment {
  id: string
  name: string
  mimeType: AllowedVisionMimeType
  size: number
  dataUrl: string
  base64: string
}

export interface ChatMessageMetrics {
  ttftMs: number | null
  tps: number | null
  inputTokens: number
  outputTokens: number
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  content: string
  reasoning: string
  attachments: ChatAttachment[]
  inlineImages: string[]
  model?: string
  status?: RunStatus
  error?: string
  createdAt: number
  metrics?: ChatMessageMetrics
}

export interface GeneratedImageItem {
  id: string
  src: string
  prompt: string
  revisedPrompt?: string
  model: string
  size: string
  quality: string
  elapsedMs: number
  createdAt: number
  viaChat?: boolean
}

export interface PlaygroundCodeSnippets {
  curl: string
  python: string
  node: string
  claudeEnv: string
}
