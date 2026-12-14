<template>
  <section class="card">
    <h2 class="text-xl font-medium mb-3 pb-3 border-b border-border-subtle">{{ t('admin.logs.title') }}</h2>
    <p class="mb-4 mt-0 text-body text-text-secondary">{{ t('admin.logs.intro') }}</p>
    <div class="mb-4 flex flex-wrap items-center gap-2 sm:flex-nowrap">
      <select
        :value="filter"
        class="form-select min-w-[120px] sm:max-w-56 sm:shrink-0"
        @change="$emit('update:filter', ($event.target as HTMLSelectElement).value); $emit('load')"
      >
        <option value="">{{ t('admin.logs.allLevels') }}</option>
        <!-- A level and those above it: WARN shows the errors too. -->
        <option v-for="level in ['DEBUG','INFO','WARN']" :key="level" :value="level">{{ t('admin.logs.andAbove', { level }) }}</option>
        <option value="ERROR">ERROR</option>
      </select>
      <button class="btn btn-secondary btn-sm shrink-0 whitespace-nowrap" :disabled="loading" @click="$emit('load')">
        {{ loading ? t('common.loading') : t('admin.logs.refresh') }}
      </button>
      <button
        class="btn btn-sm shrink-0 whitespace-nowrap"
        :class="autoRefresh ? 'btn-primary' : 'btn-secondary'"
        @click="$emit('toggle-auto-refresh')"
      >
        {{ autoRefresh ? t('admin.logs.autoOn') : t('admin.logs.autoOff') }}
      </button>
      <button
        class="btn btn-secondary btn-sm inline-flex shrink-0 items-center gap-1 whitespace-nowrap"
        :disabled="logs.length === 0"
        :title="t('admin.logs.exportTitle')"
        @click="$emit('export')"
      >
        <Download :size="14" /> {{ t('admin.logs.export') }}
      </button>
    </div>
    <div class="max-h-[500px] overflow-y-auto bg-surface border border-border-subtle rounded-sm p-2 font-mono text-chip leading-relaxed">
      <div v-if="logs.length === 0 && !loading" class="text-center py-8 text-text-muted font-sans">
        {{ t('admin.logs.empty') }}
      </div>
      <div
        v-for="(entry, i) in logs"
        :key="i"
        class="flex gap-2 px-1 py-[0.15rem] rounded-[2px] hover:bg-card"
        :class="logLevelClass(entry.level)"
      >
        <span class="text-text-muted shrink-0" :title="entry.timestamp">{{ logTime(entry.timestamp) }}</span>
        <span class="shrink-0 min-w-[48px] text-center font-semibold rounded-[2px] px-1 log-level-badge">{{ entry.level }}</span>
        <span class="break-words">{{ entry.message }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { LogEntry } from '@/types'
import { Download } from 'lucide-vue-next'
import { t } from '@/i18n'

defineProps<{
  logs: LogEntry[]
  loading: boolean
  filter: string
  autoRefresh: boolean
}>()

defineEmits<{
  load: []
  'toggle-auto-refresh': []
  export: []
  'update:filter': [val: string]
}>()

// The time; with the day too for an entry of another day (one kept from before a restart).
function logTime(timestamp: string): string {
  const time = timestamp.substring(11, 19)
  const day = timestamp.substring(0, 10)
  if (day === new Date().toISOString().substring(0, 10)) return time
  return `${day.substring(8, 10)}/${day.substring(5, 7)} ${time}`
}

// The AI agent names its levels as Python does (WARNING, CRITICAL).
function logLevelClass(level: string) {
  switch (level) {
    case 'ERROR':
    case 'CRITICAL': return 'log-error'
    case 'WARN':
    case 'WARNING': return 'log-warn'
    case 'DEBUG': return 'log-debug'
    case 'TRACE': return 'log-trace'
    default: return 'log-info'
  }
}
</script>

<style scoped>
/* Log level badge colors — too many color variants to express cleanly as Tailwind
   arbitrary values inside :class bindings; keep as scoped CSS for clarity. */
.log-error .log-level-badge,
.log-error .break-words { color: var(--status-error-fg); }
.log-warn .log-level-badge { color: var(--status-warning-fg); }
.log-debug .log-level-badge { color: var(--status-info-fg); }
.log-trace .log-level-badge { color: var(--status-neutral-fg); }
.log-info .log-level-badge { color: var(--status-success-fg); }
</style>
