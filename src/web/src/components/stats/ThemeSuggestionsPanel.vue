<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t('stats.themeSuggestions.intro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="theme-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState
      v-else-if="!rows.length"
      :title="t('stats.themeSuggestions.emptyTitle')"
      :message="t('stats.themeSuggestions.emptyBody')"
      data-testid="theme-suggestions-empty"
    />

    <template v-else>
      <!-- The suggestions of one theme, or every one. -->
      <div class="flex flex-wrap gap-2" role="group" :aria-label="t('stats.themeSuggestions.filter')" data-testid="theme-suggestions-filter">
        <BaseChip :active="filter === ''" @click="filter = ''">{{ t('stats.themeSuggestions.all', { count: rows.length }) }}</BaseChip>
        <BaseChip v-for="entry in themeCounts" :key="entry.theme" :active="filter === entry.theme" :data-testid="`theme-filter-${entry.theme}`" @click="filter = entry.theme">
          {{ themeLabel(entry.theme) }} ({{ entry.count }})
        </BaseChip>
      </div>

      <section v-for="group in groups" :key="group.source" class="rounded-md border border-border-subtle p-4" :data-testid="`theme-suggestions-${group.source}`">
        <header class="mb-3 flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0">
            <h3 class="m-0 text-base font-semibold">{{ group.title }} <span class="font-normal text-text-muted">({{ group.rows.length }})</span></h3>
            <p class="m-0 mt-1 text-body text-text-secondary">{{ group.hint }}</p>
          </div>
          <div v-if="group.open && group.rows.length" class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`check-all-${group.source}`" @click="tick(group.rows, true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" :data-testid="`uncheck-all-${group.source}`" @click="tick(group.rows, false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
          </div>
        </header>

        <ul v-if="group.open" class="m-0 flex list-none flex-col gap-1 p-0">
          <li
            v-for="row in group.rows"
            :key="row.coinId"
            class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-2 rounded-sm px-2 py-2 transition-colors hover:bg-card-hover sm:grid-cols-[auto_minmax(0,1fr)_14rem]"
            data-testid="theme-suggestion"
          >
            <input :id="`theme-suggestion-${row.coinId}`" v-model="row.checked" type="checkbox" class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)]" />
            <label :for="`theme-suggestion-${row.coinId}`" class="min-w-0 cursor-pointer">
              <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
              <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
                <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
                <span v-if="row.country">{{ row.country }} ·</span>
                <span>{{ row.kind === 'banknote' ? t('stats.themeSuggestions.banknote') : t('stats.themeSuggestions.coin') }} ·</span>
                <span class="text-gold">{{ t('stats.themeSuggestions.found', { words: row.match }) }}</span>
              </span>
            </label>
            <!-- The theme to give it: the suggested one, or another; picking one ticks it. -->
            <ThemeSelect v-model="row.theme" class="col-span-2 sm:col-span-1" :aria-label="t('coinFields.theme')" @update:model-value="row.checked = !!$event" />
          </li>
        </ul>
        <button
          v-if="group.source === 'description' && group.rows.length"
          type="button"
          class="mt-2 cursor-pointer rounded-sm text-body text-gold underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
          :aria-expanded="showDescription"
          data-testid="theme-suggestions-description-toggle"
          @click="showDescription = !showDescription"
        >
          {{ showDescription ? t('stats.themeSuggestions.hideDescription') : t('stats.themeSuggestions.showDescription', { count: group.rows.length }) }}
        </button>
      </section>

      <!-- What is ticked, applied in one go (one bulk action per theme); clear of the add button in the corner. -->
      <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="theme-suggestions-apply-bar">
        <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
        <BaseButton variant="primary" :disabled="!ticked.length" :loading="applying" data-testid="theme-suggestions-apply" @click="apply">
          {{ t('stats.themeSuggestions.apply', { count: ticked.length }) }}
        </BaseButton>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
// A theme proposed for each coin or banknote of the collection with none,
// from the words of its name (the surest, ticked) or of its sides'
// descriptions (weaker clues, unticked and folded away): each one's theme
// can be changed, and the ticked ones are applied at once, one bulk action
// per theme. Nothing is saved before.
import { computed, onMounted, ref } from 'vue'
import { bulkAction, newBulkUndoKey, getThemeSuggestions, type ThemeSuggestion } from '@/api/client'
import CountryFlag from '@/components/CountryFlag.vue'
import ThemeSelect from '@/components/coin/ThemeSelect.vue'
import { BaseButton, BaseChip, BaseEmptyState } from '@/components/ui'
import { useToast } from '@/composables/useToast'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { t } from '@/i18n'
import { themeLabel } from '@/i18n/coinVocabulary'

interface Row extends ThemeSuggestion {
  checked: boolean
  /** The theme it suggested, for the filter. */
  suggested: string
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
const showDescription = ref(false)

const themeCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.suggested, (counts.get(row.suggested) ?? 0) + 1)
  return [...counts.entries()]
    .map(([theme, count]) => ({ theme, count }))
    .sort((a, b) => b.count - a.count || themeLabel(a.theme).localeCompare(themeLabel(b.theme)))
})

const shown = computed(() => rows.value.filter((row) => !filter.value || row.suggested === filter.value))

const groups = computed(() => [
  {
    source: 'name' as const,
    title: t('stats.themeSuggestions.byName'),
    hint: t('stats.themeSuggestions.byNameHint'),
    rows: shown.value.filter((row) => row.source === 'name'),
    open: true,
  },
  {
    source: 'description' as const,
    title: t('stats.themeSuggestions.byDescription'),
    hint: t('stats.themeSuggestions.byDescriptionHint'),
    rows: shown.value.filter((row) => row.source === 'description'),
    open: showDescription.value,
  },
].filter((group) => group.rows.length))

// Every ticked row with a theme, shown or not.
const ticked = computed(() => rows.value.filter((row) => row.checked && row.theme))

function tick(list: Row[], checked: boolean) {
  for (const row of list) row.checked = checked
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const res = await getThemeSuggestions()
    rows.value = (res.data.suggestions ?? []).map((suggestion) => ({
      ...suggestion,
      suggested: suggestion.theme,
      checked: suggestion.source === 'name',
    }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function apply() {
  const byTheme = new Map<string, Row[]>()
  for (const row of ticked.value) byTheme.set(row.theme, [...(byTheme.get(row.theme) ?? []), row])
  applying.value = true
  const applied = new Set<number>()
  // One change, whatever the number of values: undone at once.
  const undoKey = newBulkUndoKey()
  let undoable = false
  try {
    for (const [theme, list] of byTheme) {
      const result = await bulkAction(list.map((row) => row.coinId), 'theme', { value: theme, undoKey })
      undoable = undoable || result.undoable
      for (const row of list) applied.add(row.coinId)
    }
  } catch {
    showToast(t('stats.themeSuggestions.failed'), 'error')
  } finally {
    applying.value = false
    // The ones given a theme have one now: they leave the list.
    if (applied.size) {
      rows.value = rows.value.filter((row) => !applied.has(row.coinId))
      if (filter.value && !rows.value.some((row) => row.suggested === filter.value)) filter.value = ''
      announce(t('stats.themeSuggestions.applied', { count: applied.size }), undoable ? undoKey : undefined, reloadAfterUndo)
      emit('changed')
    }
  }
}

onMounted(load)

// loading: Saúde waits for the suggestions before going down to them.
defineExpose({ loading })
</script>
