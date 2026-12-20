<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t(texts.intro) }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="field-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.fieldSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState
      v-else-if="!rows.length"
      :title="t('stats.fieldSuggestions.emptyTitle')"
      :message="t(texts.emptyBody)"
      data-testid="field-suggestions-empty"
    />

    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <!-- The proposals of one value, or every one. -->
        <select v-if="valueCounts.length > 1" v-model="filter" class="form-select !w-auto max-w-full" :aria-label="t('stats.fieldSuggestions.filter')" data-testid="field-suggestions-filter">
          <option value="">{{ t('stats.fieldSuggestions.allValues', { count: rows.length }) }}</option>
          <option v-for="entry in valueCounts" :key="entry.value" :value="entry.value">{{ valueLabel(entry.value) }} ({{ entry.count }})</option>
        </select>
        <div class="ms-auto flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" data-testid="field-check-all" @click="tick(shown, true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" data-testid="field-uncheck-all" @click="tick(shown, false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
        </div>
      </div>

      <ul class="m-0 flex list-none flex-col gap-1 p-0">
        <li
          v-for="row in shown"
          :key="row.coinId"
          class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-1 rounded-sm px-2 py-2 transition-colors hover:bg-card-hover sm:grid-cols-[auto_minmax(0,1fr)_auto]"
          data-testid="field-suggestion"
        >
          <input :id="`field-suggestion-${row.coinId}`" v-model="row.checked" type="checkbox" class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)]" />
          <label :for="`field-suggestion-${row.coinId}`" class="min-w-0 cursor-pointer">
            <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
            <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
              <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
              <span v-if="row.country">{{ row.country }}</span>
              <span v-if="row.year != null">· {{ formatNumistaYear(row.year) }}</span>
              <span v-if="row.denomination">· {{ row.denomination }}</span>
            </span>
          </label>
          <span class="col-start-2 flex min-w-0 flex-col sm:col-start-3 sm:items-end">
            <span class="flex items-center gap-1.5 text-body font-medium text-gold" data-testid="field-suggestion-value">
              <CountryFlag v-if="field === 'country'" :country="row.value" class="shrink-0" />
              {{ valueLabel(row.value) }}
            </span>
            <span v-if="row.written" class="text-chip text-text-muted" data-testid="field-suggestion-written">{{ t('stats.fieldSuggestions.written', { mint: row.written }) }}</span>
          </span>
        </li>
      </ul>

      <!-- What is ticked, applied in one go (one bulk action per value); clear of the add button in the corner. -->
      <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="field-suggestions-apply-bar">
        <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
        <BaseButton variant="primary" :disabled="!ticked.length" :loading="applying" data-testid="field-suggestions-apply" @click="apply">
          {{ t('stats.fieldSuggestions.apply', { count: ticked.length }) }}
        </BaseButton>
      </div>
    </template>

    <!-- The ones Numista says nothing sure of: each to fix by hand, on its edit page. -->
    <details v-if="!loading && !failed && unresolved" class="rounded-md border border-border-subtle p-3" data-testid="field-suggestions-unresolved">
      <summary class="cursor-pointer text-chip text-text-muted">{{ t('stats.fieldSuggestions.unresolved', { count: unresolved }) }}</summary>
      <ul v-if="unresolvedItems.length" class="m-0 mt-2 flex list-none flex-col gap-1 p-0">
        <li v-for="item in unresolvedItems" :key="item.coinId" class="flex flex-wrap items-center justify-between gap-2 px-1 py-1" data-testid="field-unresolved-item">
          <span class="flex min-w-0 items-center gap-2">
            <CountryFlag v-if="item.country" :country="item.country" class="shrink-0" />
            <span class="truncate text-body text-text-primary" :title="item.name">{{ item.name }}</span>
            <span v-if="item.written" class="shrink-0 text-chip text-text-muted">{{ t('stats.fieldSuggestions.written', { mint: item.written }) }}</span>
          </span>
          <RouterLink :to="`/edit/${item.coinId}`" class="shrink-0 text-chip text-gold underline-offset-2 hover:underline">{{ t('stats.fieldSuggestions.fix') }}</RouterLink>
        </li>
      </ul>
    </details>
  </div>
</template>

<script setup lang="ts">
// A face value, country, material or place on the map of mints proposed for
// each item of the collection that lacks it, from what the app keeps of its
// Numista type (no Numista request). All are sure, so ticked; the ticked ones
// are applied at once, one bulk action per value (undone at once), and
// nothing is saved before.
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { bulkAction, getDataSuggestions, newBulkUndoKey, type DataSuggestion } from '@/api/client'
import CountryFlag from '@/components/CountryFlag.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { useToast } from '@/composables/useToast'
import { t, type MessageKey } from '@/i18n'
import { materialLabel } from '@/utils/format'
import { formatNumistaYear } from '@/utils/numistaCatalog'

/** The fields this panel proposes. */
export type SuggestedField = 'denomination' | 'country' | 'material' | 'mintLocation'

const props = defineProps<{ field: SuggestedField }>()

interface Row extends DataSuggestion {
  value: string
  checked: boolean
}

const TEXTS: Record<SuggestedField, { intro: MessageKey; emptyBody: MessageKey }> = {
  denomination: { intro: 'stats.fieldSuggestions.denominationIntro', emptyBody: 'stats.fieldSuggestions.denominationEmpty' },
  country: { intro: 'stats.fieldSuggestions.countryIntro', emptyBody: 'stats.fieldSuggestions.countryEmpty' },
  material: { intro: 'stats.fieldSuggestions.materialIntro', emptyBody: 'stats.fieldSuggestions.materialEmpty' },
  mintLocation: { intro: 'stats.fieldSuggestions.mintLocationIntro', emptyBody: 'stats.fieldSuggestions.mintLocationEmpty' },
}
// The bulk action that stores each field; a place on the map comes with the mint that names it.
const ACTIONS: Record<SuggestedField, string> = { denomination: 'denomination', country: 'country', material: 'material', mintLocation: 'mint' }

const texts = computed(() => TEXTS[props.field])

const { showToast } = useToast()
// Applied, with «Anular» for a while: undone, the proposals come back.
const { announce } = useBulkUndo()
// Saúde counts again what is missing after a change, and after it is undone.
const emit = defineEmits<{ changed: [] }>()
async function reloadAfterUndo() {
  emit('changed')
  await load()
}
const rows = ref<Row[]>([])
const unresolved = ref(0)
const unresolvedItems = ref<DataSuggestion[]>([])
const loading = ref(true)
const failed = ref(false)
const applying = ref(false)
const filter = ref('')

function valueLabel(value: string): string {
  return props.field === 'material' ? materialLabel(value) : value
}

const valueCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.value, (counts.get(row.value) ?? 0) + 1)
  return [...counts.entries()]
    .map(([value, count]) => ({ value, count }))
    .sort((a, b) => b.count - a.count || valueLabel(a.value).localeCompare(valueLabel(b.value)))
})

const shown = computed(() => rows.value.filter((row) => !filter.value || row.value === filter.value))

// Every ticked row, shown or not.
const ticked = computed(() => rows.value.filter((row) => row.checked))

function tick(list: Row[], checked: boolean) {
  for (const row of list) row.checked = checked
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const res = await getDataSuggestions(props.field)
    rows.value = (res.data.suggestions ?? [])
      .filter((suggestion): suggestion is DataSuggestion & { value: string } => !!suggestion.value)
      .map((suggestion) => ({ ...suggestion, checked: true }))
    unresolved.value = res.data.unresolved ?? 0
    unresolvedItems.value = res.data.unresolvedItems ?? []
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function apply() {
  const byValue = new Map<string, Row[]>()
  for (const row of ticked.value) byValue.set(row.value, [...(byValue.get(row.value) ?? []), row])
  applying.value = true
  const applied = new Set<number>()
  // One change, whatever the number of values: undone at once.
  const undoKey = newBulkUndoKey()
  let undoable = false
  try {
    for (const [value, list] of byValue) {
      const result = await bulkAction(list.map((row) => row.coinId), ACTIONS[props.field], { value, undoKey })
      undoable = undoable || result.undoable
      for (const row of list) applied.add(row.coinId)
    }
  } catch {
    showToast(t('stats.fieldSuggestions.failed'), 'error')
  } finally {
    applying.value = false
    // The completed ones have it now: they leave the list.
    if (applied.size) {
      rows.value = rows.value.filter((row) => !applied.has(row.coinId))
      if (filter.value && !rows.value.some((row) => row.value === filter.value)) filter.value = ''
      announce(t('stats.fieldSuggestions.applied', { count: applied.size }), undoable ? undoKey : undefined, reloadAfterUndo)
      emit('changed')
    }
  }
}

onMounted(load)

// loading: Saúde waits for the proposals before going down to them.
defineExpose({ loading })
</script>
