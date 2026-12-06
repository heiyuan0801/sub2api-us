type MessageRecord = Record<string, any>

function isPlainObject(value: unknown): value is MessageRecord {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/**
 * Deep-merges locale message trees without mutating inputs.
 * Used to layer lazy console/admin messages over lightweight public stubs.
 */
export function deepMergeMessages(base: MessageRecord, patch: MessageRecord): MessageRecord {
  const result: MessageRecord = { ...base }
  for (const [key, value] of Object.entries(patch)) {
    const existing = result[key]
    result[key] =
      isPlainObject(existing) && isPlainObject(value)
        ? deepMergeMessages(existing, value)
        : value
  }
  return result
}
