import { watch } from 'vue'

// One open form and unchanged payload represent one intent, including network retries.
export function useSubmissionKey(draft: () => unknown) {
  let key = ''
  watch(draft, () => { key = '' }, { deep: true, flush: 'sync' })
  return () => key ||= globalThis.crypto?.randomUUID?.() ?? `ui-${Date.now()}-${Math.random().toString(36).slice(2)}`
}
