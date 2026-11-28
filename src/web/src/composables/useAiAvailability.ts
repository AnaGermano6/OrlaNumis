// Whether the AI the admin set up (Admin › IA) can be used: Anthropic with
// its key, or Ollama answering with its model. Without it, identifying a
// coin and the agent are not offered. Asked when the app opens for an
// account, and again when the admin saves the AI's settings; until the
// server answers, the last answer this browser had holds (none: not
// offered), and when it cannot answer they are not offered.
import { readonly, ref } from 'vue'
import { getAIStatus } from '@/api/client'

const STORAGE_KEY = 'aiAvailable'

function stored(): boolean {
  try {
    return localStorage.getItem(STORAGE_KEY) === 'true'
  } catch {
    return false
  }
}

const available = ref(stored())
let asking: Promise<boolean> | null = null

function keep(value: boolean): boolean {
  available.value = value
  try {
    localStorage.setItem(STORAGE_KEY, String(value))
  } catch {
    // A private window, or storage turned off: asked again next time.
  }
  return value
}

/** Asks the server (once, unless asked again), and says whether the AI can be used. */
export function loadAiAvailability(again = false): Promise<boolean> {
  if (asking && !again) return asking
  // Whatever goes wrong only means the AI is not offered: it never fails its caller.
  asking = Promise.resolve()
    .then(() => getAIStatus())
    .then(({ data }) => keep(data?.available === true))
    .catch(() => keep(false))
  return asking
}

/** Another account, or none: what the last one was told does not hold. */
export function resetAiAvailability() {
  asking = null
  keep(false)
}

export function useAiAvailability() {
  return { aiAvailable: readonly(available) }
}
