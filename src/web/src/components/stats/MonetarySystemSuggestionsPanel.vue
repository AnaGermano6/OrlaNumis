<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t('stats.monetarySystemSuggestions.intro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="monetary-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.monetarySystemSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState
      v-else-if="!rows.length"
      :title="t('stats.monetarySystemSuggestions.emptyTitle')"
      :message="t('stats.monetarySystemSuggestions.emptyBody')"
      data-testid="monetary-suggestions-empty"
    />

    <template v-else>
      <!-- The suggestions of one system, or every one: a list, as a collection can have scores of systems. -->
      <select v-model="filter" class="form-select !w-auto max-w-full self-start" :aria-label="t('stats.monetarySystemSuggestions.filter')" data-testid="monetary-suggestions-filter">
        <option value="">{{ t('stats.monetarySystemSuggestions.allSystems', { count: rows.length }) }}</option>
        <option v-for="entry in systemCounts" :key="entry.system" :value="entry.system">{{ entry.system }} ({{ entry.count }})</option>
      </select>

      <section v-for="group in groups" :key="group.source" class="rounded-md border border-border-subtle p-4" :data-testid="`monetary-suggestions-${group.source}`">
        <header class="mb-3 flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h3 class="m-0 text-base font-semibold">{{ group.title }} <span class="font-normal text-text-muted">({{ group.rows.length }})</span></h3>
            <p class="m-0 mt-1 text-body text-text-secondary">{{ group.hint }}</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`monetary-check-all-${group.source}`" @click="tick(group.rows, true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`monetary-uncheck-all-${group.source}`" @click="tick(group.rows, false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
          </div>
        </header>

        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <li
            v-for="row in group.rows"
            :key="row.coinId"
            class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-1 rounded-sm px-2 py-2 transition-colors hover:bg-card-hover sm:grid-cols-[auto_minmax(0,1fr)_auto]"
            data-testid="monetary-suggestion"
          >
            <input :id="`monetary-suggestion-${row.coinId}`" v-model="row.checked" type="checkbox" class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)]" />
            <label :for="`monetary-suggestion-${row.coinId}`" class="min-w-0 cursor-pointer">
              <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
              <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
                <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
                <span v-if="row.country">{{ row.country }} ·</span>
                <span>{{ row.kind === 'banknote' ? t('stats.themeSuggestions.banknote') : t('stats.themeSuggestions.coin') }}</span>
                <span v-if="row.year != null">· {{ formatNumistaYear(row.year) }}</span>
                <span v-if="row.denomination">· {{ row.denomination }}</span>
              </span>
            </label>
            <span class="col-start-2 text-body font-medium text-gold sm:col-start-3" data-testid="monetary-suggestion-system">{{ row.monetarySystem }}</span>
          </li>
        </ul>
      </section>

      <!-- What is ticked, applied in one go (one bulk action per system); clear of the add button in the corner. -->
      <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="monetary-suggestions-apply-bar">
        <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
        <BaseButton variant="primary" :disabled="!ticked.length" :loading="applying" data-testid="monetary-suggestions-apply" @click="apply">
          {{ t('stats.monetarySystemSuggestions.apply', { count: ticked.length }) }}
        </BaseButton>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
// A monetary system proposed for each coin or banknote of the collection
// with none: its Numista type's, as the app keeps it (sure, ticked), or the
// only one its country used in its year (a guess, unticked). The ticked ones
// are applied at once, one bulk action per system; nothing is saved before.
import { computed, onMounted, ref } from 'vue'
import { bulkAction, newBulkUndoKey, getMonetarySystemSuggestions, type MonetarySystemSuggestion } from '@/api/client'
import CountryFlag from '@/components/CountryFlag.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useToast } from '@/composables/useToast'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { t } from '@/i18n'
import { formatNumistaYear } from '@/utils/numistaCatalog'

interface Row extends MonetarySystemSuggestion {
  checked: boolean
}

const { showToast } = useToast()
// Applied, with «Anular» for a while: undone, the suggestions come back.
const { announce } = useBulkUndo()
// Saúde counts again what is missing after a change, and after it is undone.
const emit = defineEmits<{ changed: [] }>()
async function reloadAfterUndo() {
  emit('changed')
  await load()
}
const rows = ref<Row[]>([])
const loading = ref(true)
const failed = ref(false)
const applying = ref(false)
const filter = ref('')

const systemCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.monetarySystem, (counts.get(row.monetarySystem) ?? 0) + 1)
  return [...counts.entries()]
    .map(([system, count]) => ({ system, count }))
    .sort((a, b) => b.count - a.count || a.system.localeCompare(b.system))
})

const shown = computed(() => rows.value.filter((row) => !filter.value || row.monetarySystem === filter.value))

const groups = computed(() => [
  {
    source: 'numista' as const,
    title: t('stats.monetarySystemSuggestions.byNumista'),
    hint: t('stats.monetarySystemSuggestions.byNumistaHint'),
    rows: shown.value.filter((row) => row.source === 'numista'),
  },
  {
    source: 'country' as const,
    title: t('stats.monetarySystemSuggestions.byCountry'),
    hint: t('stats.monetarySystemSuggestions.byCountryHint'),
    rows: shown.value.filter((row) => row.source === 'country'),
  },
].filter((group) => group.rows.length))

// Every ticked row, shown or not.
const ticked = computed(() => rows.value.filter((row) => row.checked))

function tick(list: Row[], checked: boolean) {
  for (const row of list) row.checked = checked
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const res = await getMonetarySystemSuggestions()
    rows.value = (res.data.suggestions ?? []).map((suggestion) => ({ ...suggestion, checked: suggestion.source === 'numista' }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function apply() {
  const bySystem = new Map<string, Row[]>()
  for (const row of ticked.value) bySystem.set(row.monetarySystem, [...(bySystem.get(row.monetarySystem) ?? []), row])
  applying.value = true
  const applied = new Set<number>()
  // One change, whatever the number of values: undone at once.
  const undoKey = newBulkUndoKey()
  let undoable = false
  try {
    for (const [system, list] of bySystem) {
      const result = await bulkAction(list.map((row) => row.coinId), 'monetarySystem', { value: system, undoKey })
      undoable = undoable || result.undoable
      for (const row of list) applied.add(row.coinId)
    }
  } catch {
    showToast(t('stats.monetarySystemSuggestions.failed'), 'error')
  } finally {
    applying.value = false
    // The ones given a system have one now: they leave the list.
    if (applied.size) {
      rows.value = rows.value.filter((row) => !applied.has(row.coinId))
      if (filter.value && !rows.value.some((row) => row.monetarySystem === filter.value)) filter.value = ''
      announce(t('stats.monetarySystemSuggestions.applied', { count: applied.size }), undoable ? undoKey : undefined, reloadAfterUndo)
      emit('changed')
    }
  }
}

onMounted(load)

// loading: Saúde waits for the suggestions before going down to them.
defineExpose({ loading })
</script>
