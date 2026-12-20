<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t('stats.gradeBulk.intro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="grade-bulk-failed">
      <span class="text-body text-text-secondary">{{ t('stats.gradeBulk.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState v-else-if="!rows.length" :title="t('stats.gradeBulk.emptyTitle')" :message="t('stats.gradeBulk.emptyBody')" data-testid="grade-bulk-empty" />

    <template v-else>
      <!-- The coins of one country, or every one; each country's by face value, if wanted. -->
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        <CountrySelect
          v-if="countryOptions.length > 2"
          v-model="country"
          class="w-full max-w-xs"
          :options="countryOptions"
          :label="t('stats.gradeBulk.country')"
          data-testid="grade-bulk-country"
        />
        <label class="flex cursor-pointer items-center gap-2 text-body text-text-secondary">
          <input v-model="byFaceValue" type="checkbox" class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)]" data-testid="grade-bulk-by-face-value" />
          {{ t('stats.gradeBulk.byFaceValue') }}
        </label>
      </div>

      <section v-for="group in groups" :key="group.key" class="rounded-md border border-border-subtle p-4" data-testid="grade-bulk-group">
        <header class="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h3 class="m-0 flex min-w-0 items-center gap-2 text-base font-semibold">
            <CountryFlag v-if="group.country" :country="group.country" class="shrink-0" />
            <span class="truncate">{{ group.country || t('stats.gradeBulk.noCountry') }}<template v-if="group.faceValue !== undefined"> · {{ group.faceValue || t('stats.gradeBulk.noFaceValue') }}</template></span>
            <span class="font-normal text-text-muted">({{ group.rows.length }})</span>
          </h3>
          <div class="flex flex-wrap gap-2">
            <button type="button" class="btn btn-secondary btn-sm" data-testid="grade-check-all" @click="tick(group.rows, true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" data-testid="grade-uncheck-all" @click="tick(group.rows, false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
          </div>
        </header>
        <ul class="m-0 grid list-none grid-cols-1 gap-1 p-0 md:grid-cols-2">
          <li v-for="row in group.rows" :key="row.coinId" class="rounded-sm transition-colors hover:bg-card-hover" data-testid="grade-bulk-row">
            <label class="flex cursor-pointer items-center gap-3 px-2 py-2">
              <input v-model="row.checked" type="checkbox" class="h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]" />
              <span class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border-subtle bg-input">
                <AuthenticatedImage v-if="row.imagePath" :media-path="row.imagePath" :alt="row.name" class="h-full w-full object-cover" loading="lazy">
                  <template #fallback><Coins :size="20" :stroke-width="1" class="text-text-primary/30" /></template>
                </AuthenticatedImage>
                <Coins v-else :size="20" :stroke-width="1" class="text-text-primary/30" aria-hidden="true" />
              </span>
              <span class="min-w-0">
                <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
                <span class="flex flex-wrap gap-x-1.5 text-chip text-text-muted">
                  <span v-if="row.kind === 'banknote'">{{ t('stats.gradeBulk.banknote') }}</span>
                  <span v-if="row.year != null">{{ formatNumistaYear(row.year) }}</span>
                  <span v-if="row.denomination">· {{ row.denomination }}</span>
                </span>
              </span>
            </label>
          </li>
        </ul>
      </section>

      <button v-if="shown.length > visible" type="button" class="btn btn-secondary self-center" data-testid="grade-bulk-more" @click="visible += PAGE">
        {{ t('common.loadMore') }} ({{ shown.length - visible }})
      </button>
    </template>

    <!-- One grade for every ticked coin, shown or not, and then asking their prices; clear of the add button in the corner. -->
    <div v-if="!loading && !failed && (rows.length || pricing)" class="sticky bottom-4 z-10 me-[4.5rem] flex flex-col gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="grade-bulk-apply-bar">
      <!-- Graded now, Numista can price them: asked for here, as in the valuations' tabs. -->
      <div v-if="pricing" class="flex flex-wrap items-center justify-between gap-3" :class="rows.length ? 'border-b border-border-subtle pb-3' : ''" data-testid="grade-bulk-prices">
        <span class="text-body text-text-secondary">
          <template v-if="pricingState === 'asking'">{{ t('stats.valueSuggestions.asking', { done: priceDone, count: pricing.ids.length }) }}</template>
          <template v-else-if="pricingState === 'done'">{{ t('stats.gradeBulk.pricesAsked') }}</template>
          <template v-else>{{ t('stats.gradeBulk.priceIntro', { count: pricing.ids.length }) }}</template>
        </span>
        <div class="flex flex-wrap gap-2">
          <button v-if="pricingState === 'asking'" type="button" class="btn btn-secondary btn-sm" data-testid="grade-bulk-prices-stop" @click="stopPricing = true">{{ t('stats.valueSuggestions.stop') }}</button>
          <template v-else-if="pricingState === 'done'">
            <button v-if="pricing.missing" type="button" class="btn btn-secondary btn-sm" data-testid="grade-bulk-open-values" @click="emit('open-tab', 'values')">{{ t('stats.gradeBulk.openValues') }}</button>
            <button v-if="pricing.stale" type="button" class="btn btn-secondary btn-sm" data-testid="grade-bulk-open-stale" @click="emit('open-tab', 'staleValues')">{{ t('stats.gradeBulk.openStaleValues') }}</button>
          </template>
          <template v-else>
            <button type="button" class="btn btn-secondary btn-sm" data-testid="grade-bulk-prices-ask" @click="askPrices">{{ t('stats.gradeBulk.askPrices', { count: pricing.ids.length }) }}</button>
            <button type="button" class="btn btn-secondary btn-sm" @click="pricing = null">{{ t('common.close') }}</button>
          </template>
        </div>
      </div>
      <div v-if="rows.length" class="flex flex-wrap items-center justify-between gap-3">
        <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
        <div class="flex flex-wrap items-center gap-2">
          <select v-model="grade" class="form-select !w-auto max-w-full" :aria-label="t('stats.gradeBulk.grade')" data-testid="grade-bulk-grade">
            <option value="" disabled>{{ t('stats.gradeBulk.chooseGrade') }}</option>
            <option v-for="option in gradeOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
          </select>
          <BaseButton variant="primary" :disabled="!ticked.length || !grade" :loading="applying" data-testid="grade-bulk-apply" @click="apply">
            {{ t('stats.gradeBulk.apply', { count: ticked.length }) }}
          </BaseButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// The collection's coins and banknotes without a conservation grade, by
// country, with their photos: the ones ticked get the grade chosen, in one
// bulk action that can be undone. Nothing is proposed: the grade is seen on
// the coin, and Numista prices the coins by it.
import { computed, onMounted, ref, watch } from 'vue'
import { Coins } from 'lucide-vue-next'
import { VALUE_FETCH_BATCH, bulkAction, fetchValueSuggestions, getDataSuggestions, newBulkUndoKey, type DataSuggestion } from '@/api/client'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import CountryFlag from '@/components/CountryFlag.vue'
import CountrySelect from '@/components/CountrySelect.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { useToast } from '@/composables/useToast'
import { intlLocale, t } from '@/i18n'
import { BANKNOTE_GRADES, banknoteGradeLabel } from '@/utils/banknoteAttributes'
import { COIN_FINISHES, COIN_GRADES, coinGradeLabel } from '@/utils/coinAttributes'
import { compareFaceValues } from '@/utils/faceValues'
import { formatNumistaYear } from '@/utils/numistaCatalog'

interface Row extends DataSuggestion {
  checked: boolean
}

/** How many coins are shown at first, and at each «Load more». */
const PAGE = 60

const emit = defineEmits<{ changed: []; 'open-tab': [tab: 'values' | 'staleValues'] }>()

const { showToast } = useToast()
// Applied, with «Anular» for a while: undone, the coins come back.
const { announce } = useBulkUndo()
// Each country's coins by face value, as the gallery's filter orders them.
const byFaceValue = ref(false)
// The coins just graded that Numista can now price (linked to it, with no
// value or an old one), and how asking for their prices goes.
const pricing = ref<{ ids: number[]; missing: number; stale: number } | null>(null)
const pricingState = ref<'idle' | 'asking' | 'done'>('idle')
const priceDone = ref(0)
const stopPricing = ref(false)
const rows = ref<Row[]>([])
const loading = ref(true)
const failed = ref(false)
const applying = ref(false)
const country = ref('')
const grade = ref('')
const visible = ref(PAGE)

watch(country, () => { visible.value = PAGE })

const countryOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.country ?? '', (counts.get(row.country ?? '') ?? 0) + 1)
  const countries = [...counts.entries()]
    .sort(([a], [b]) => a.localeCompare(b, intlLocale()))
    .map(([value, count]) => ({ value: value || NO_COUNTRY, label: `${value || t('stats.gradeBulk.noCountry')} (${count})`, country: value || undefined }))
  return [{ value: '', label: t('stats.gradeBulk.allCountries', { count: rows.value.length }) }, ...countries]
})
// The value of the coins with no country among the country menu's.
const NO_COUNTRY = '\u0000'

const shown = computed(() => rows.value.filter((row) => !country.value || (row.country || NO_COUNTRY) === country.value))

// The shown coins in the list's order: by country, as the server lists them,
// and within each country by face value when wanted (those without one last).
const ordered = computed(() => {
  if (!byFaceValue.value) return shown.value
  const countries = new Map<string, number>()
  for (const row of shown.value) if (!countries.has(row.country ?? '')) countries.set(row.country ?? '', countries.size)
  return [...shown.value].sort((a, b) =>
    countries.get(a.country ?? '')! - countries.get(b.country ?? '')!
    || Number(!a.denomination) - Number(!b.denomination)
    || compareFaceValues(a.denomination ?? '', b.denomination ?? ''))
})

// The shown coins by country, or by country and face value.
const groups = computed(() => {
  const byKey = new Map<string, { key: string; country: string; faceValue?: string; rows: Row[] }>()
  for (const row of ordered.value.slice(0, visible.value)) {
    const faceValue = byFaceValue.value ? row.denomination ?? '' : undefined
    const key = faceValue === undefined ? row.country ?? '' : `${row.country ?? ''}\u0001${faceValue}`
    const group = byKey.get(key) ?? { key, country: row.country ?? '', faceValue, rows: [] }
    group.rows.push(row)
    byKey.set(key, group)
  }
  return [...byKey.values()]
})

// Every ticked coin, shown or not.
const ticked = computed(() => rows.value.filter((row) => row.checked))

// The grades of what is ticked: a coin's, a banknote's, or both.
const gradeOptions = computed(() => {
  const kinds = new Set(ticked.value.map((row) => row.kind))
  const coins = !kinds.size || kinds.has('coin')
  const notes = kinds.has('banknote')
  const values: string[] = []
  if (coins) values.push(...COIN_GRADES, ...COIN_FINISHES)
  if (notes) for (const value of BANKNOTE_GRADES) if (!values.includes(value)) values.push(value)
  return values.map((value) => ({ value, label: coins && value !== 'P' ? coinGradeLabel(value) : banknoteGradeLabel(value) }))
})

watch(gradeOptions, (options) => {
  if (grade.value && !options.some((option) => option.value === grade.value)) grade.value = ''
})

function tick(list: Row[], checked: boolean) {
  for (const row of list) row.checked = checked
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const res = await getDataSuggestions('grade')
    rows.value = (res.data.suggestions ?? []).map((suggestion) => ({ ...suggestion, checked: false }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function apply() {
  const list = ticked.value
  applying.value = true
  try {
    const undoKey = newBulkUndoKey()
    const result = await bulkAction(list.map((row) => row.coinId), 'grade', { value: grade.value, undoKey })
    const done = new Set(list.map((row) => row.coinId))
    // Graded now: they leave the list.
    rows.value = rows.value.filter((row) => !done.has(row.coinId))
    if (country.value && !shown.value.length) country.value = ''
    // Those Numista can price now, to ask for at once.
    const toPrice = list.filter((row) => row.needsValue)
    pricing.value = toPrice.length
      ? { ids: toPrice.map((row) => row.coinId), missing: toPrice.filter((row) => row.needsValue === 'missing').length, stale: toPrice.filter((row) => row.needsValue === 'stale').length }
      : null
    pricingState.value = 'idle'
    announce(t('stats.gradeBulk.applied', { count: done.size }), result.undoable ? undoKey : undefined, reloadAfterUndo)
    emit('changed')
  } catch {
    showToast(t('stats.gradeBulk.failed'), 'error')
  } finally {
    applying.value = false
  }
}

// Undone: the coins come back ungraded, with nothing to price.
async function reloadAfterUndo() {
  pricing.value = null
  emit('changed')
  await load()
}

// Asks Numista the prices of the coins just graded, VALUE_FETCH_BATCH a
// request, within the month's quota, as the valuations' tabs do.
async function askPrices() {
  const ids = pricing.value?.ids ?? []
  pricingState.value = 'asking'
  stopPricing.value = false
  priceDone.value = 0
  let status = 'ok'
  try {
    for (let start = 0; start < ids.length && !stopPricing.value; start += VALUE_FETCH_BATCH) {
      const batch = ids.slice(start, start + VALUE_FETCH_BATCH)
      const { data } = await fetchValueSuggestions(batch)
      priceDone.value = Math.min(ids.length, start + batch.length)
      status = data.status
      if (status !== 'ok') break
    }
  } catch {
    status = 'failed'
  }
  pricingState.value = 'done'
  if (status === 'quota_limited') showToast(t('stats.valueSuggestions.quotaPaused'), 'error')
  else if (status !== 'ok') showToast(t('stats.valueSuggestions.askFailed'), 'error')
}

onMounted(load)

// loading: Saúde waits for the list before going down to it.
defineExpose({ loading })
</script>
