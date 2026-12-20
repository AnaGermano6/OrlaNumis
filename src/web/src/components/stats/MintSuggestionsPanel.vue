<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t('stats.mintSuggestions.intro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="mint-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.mintSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState
      v-else-if="!rows.length"
      :title="t('stats.mintSuggestions.emptyTitle')"
      :message="t('stats.mintSuggestions.emptyBody')"
      data-testid="mint-suggestions-empty"
    />

    <template v-else>
      <!-- The suggestions of one mint, or every one. -->
      <select v-if="mintCounts.length > 1" v-model="filter" class="form-select !w-auto max-w-full self-start" :aria-label="t('stats.mintSuggestions.filter')" data-testid="mint-suggestions-filter">
        <option value="">{{ t('stats.mintSuggestions.allMints', { count: rows.length }) }}</option>
        <option v-for="entry in mintCounts" :key="entry.mint" :value="entry.mint">{{ entry.mint }} ({{ entry.count }})</option>
      </select>

      <section v-for="group in groups" :key="group.source" class="rounded-md border border-border-subtle p-4" :data-testid="`mint-suggestions-${group.source}`">
        <header class="mb-3 flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h3 class="m-0 text-base font-semibold">{{ group.title }} <span class="font-normal text-text-muted">({{ group.rows.length }})</span></h3>
            <p class="m-0 mt-1 text-body text-text-secondary">{{ group.hint }}</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`mint-check-all-${group.source}`" @click="tick(group.rows, true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`mint-uncheck-all-${group.source}`" @click="tick(group.rows, false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
          </div>
        </header>

        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <li
            v-for="row in group.rows"
            :key="row.coinId"
            class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-1 rounded-sm px-2 py-2 transition-colors hover:bg-card-hover sm:grid-cols-[auto_minmax(0,1fr)_auto]"
            data-testid="mint-suggestion"
          >
            <input :id="`mint-suggestion-${row.coinId}`" v-model="row.checked" type="checkbox" class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)]" />
            <label :for="`mint-suggestion-${row.coinId}`" class="min-w-0 cursor-pointer">
              <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
              <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
                <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
                <span v-if="row.country">{{ row.country }}</span>
                <span v-if="row.year != null">· {{ formatNumistaYear(row.year) }}</span>
                <span v-if="row.denomination">· {{ row.denomination }}</span>
              </span>
            </label>
            <span class="col-start-2 flex min-w-0 flex-col sm:col-start-3 sm:items-end">
              <span class="text-body font-medium text-gold" data-testid="mint-suggestion-mint">{{ row.mint }}</span>
              <span v-if="row.mark || !row.onMap" class="text-chip text-text-muted" data-testid="mint-suggestion-detail">
                <template v-if="row.mark">{{ t('stats.mintSuggestions.mark', { mark: row.mark }) }}</template>
                <template v-if="row.mark && !row.onMap"> · </template>
                <span v-if="!row.onMap" :title="t('stats.mintSuggestions.offMapHint')">{{ t('stats.mintSuggestions.offMap') }}</span>
              </span>
            </span>
          </li>
        </ul>
      </section>

      <!-- What is ticked, applied in one go (one bulk action per mint); clear of the add button in the corner. -->
      <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="mint-suggestions-apply-bar">
        <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
        <BaseButton variant="primary" :disabled="!ticked.length" :loading="applying" data-testid="mint-suggestions-apply" @click="apply">
          {{ t('stats.mintSuggestions.apply', { count: ticked.length }) }}
        </BaseButton>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
// A mint proposed for each coin of the collection with none, from what the
// app keeps of its Numista type: the mint every issue of its year names (by
// its mark, or in Numista's note), or the type's only one. Both are sure, so
// ticked; the ticked ones are applied at once, one bulk action per mint, and
// nothing is saved before.
import { computed, onMounted, ref } from 'vue'
import { bulkAction, getMintSuggestions, newBulkUndoKey, type MintSuggestion } from '@/api/client'
import CountryFlag from '@/components/CountryFlag.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { useToast } from '@/composables/useToast'
import { t } from '@/i18n'
import { formatNumistaYear } from '@/utils/numistaCatalog'

interface Row extends MintSuggestion {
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

const mintCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.mint, (counts.get(row.mint) ?? 0) + 1)
  return [...counts.entries()]
    .map(([mint, count]) => ({ mint, count }))
    .sort((a, b) => b.count - a.count || a.mint.localeCompare(b.mint))
})

const shown = computed(() => rows.value.filter((row) => !filter.value || row.mint === filter.value))

const groups = computed(() => [
  {
    source: 'issues' as const,
    title: t('stats.mintSuggestions.byIssues'),
    hint: t('stats.mintSuggestions.byIssuesHint'),
    rows: shown.value.filter((row) => row.source === 'issues'),
  },
  {
    source: 'type' as const,
    title: t('stats.mintSuggestions.byType'),
    hint: t('stats.mintSuggestions.byTypeHint'),
    rows: shown.value.filter((row) => row.source === 'type'),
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
    const res = await getMintSuggestions()
    rows.value = (res.data.suggestions ?? []).map((suggestion) => ({ ...suggestion, checked: true }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function apply() {
  const byMint = new Map<string, Row[]>()
  for (const row of ticked.value) byMint.set(row.mint, [...(byMint.get(row.mint) ?? []), row])
  applying.value = true
  const applied = new Set<number>()
  // One change, whatever the number of mints: undone at once.
  const undoKey = newBulkUndoKey()
  let undoable = false
  try {
    for (const [mint, list] of byMint) {
      const result = await bulkAction(list.map((row) => row.coinId), 'mint', { value: mint, undoKey })
      undoable = undoable || result.undoable
      for (const row of list) applied.add(row.coinId)
    }
  } catch {
    showToast(t('stats.mintSuggestions.failed'), 'error')
  } finally {
    applying.value = false
    // The ones given a mint have one now: they leave the list.
    if (applied.size) {
      rows.value = rows.value.filter((row) => !applied.has(row.coinId))
      if (filter.value && !rows.value.some((row) => row.mint === filter.value)) filter.value = ''
      announce(t('stats.mintSuggestions.applied', { count: applied.size }), undoable ? undoKey : undefined, reloadAfterUndo)
      emit('changed')
    }
  }
}

onMounted(load)

// loading: Saúde waits for the suggestions before going down to them.
defineExpose({ loading })
</script>
