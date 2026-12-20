<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t(kind === 'missing' ? 'stats.valueSuggestions.missingIntro' : 'stats.valueSuggestions.staleIntro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="value-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.valueSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <template v-else>
      <!-- Off, the old values are only renewed here: an administrator can switch it on. -->
      <p v-if="!dailyUpdates" class="m-0 flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md border border-border-subtle p-3 text-body text-text-secondary" data-testid="value-suggestions-daily-off">
        {{ t('stats.valueSuggestions.dailyOff') }}
        <RouterLink v-if="isAdmin" to="/admin?tab=schedules" class="text-gold underline-offset-2 hover:underline" data-testid="value-suggestions-daily-on">{{ t('stats.valueSuggestions.dailyOn') }}</RouterLink>
        <span v-else class="text-chip text-text-muted">{{ t('stats.valueSuggestions.dailyAskAdmin') }}</span>
      </p>
      <!-- Left out: Numista prices by grade, and only the coins linked to it. -->
      <p v-if="withoutGrade" class="m-0 flex flex-wrap items-center gap-2 text-body text-text-secondary" data-testid="value-suggestions-without-grade">
        {{ t('stats.valueSuggestions.withoutGrade', { count: withoutGrade }) }}
        <button type="button" class="btn btn-secondary btn-sm" @click="emit('open-tab', 'grades')">{{ t('stats.valueSuggestions.giveGrades') }}</button>
      </p>
      <p v-if="unlinked" class="m-0 text-chip text-text-muted" data-testid="value-suggestions-unlinked">{{ t('stats.valueSuggestions.unlinked', { count: unlinked }) }}</p>

      <BaseEmptyState v-if="!rows.length" :title="t('stats.valueSuggestions.emptyTitle')" :message="t('stats.valueSuggestions.emptyBody')" data-testid="value-suggestions-empty" />

      <template v-else>
        <!-- The prices the app does not keep yet: asked for here, a few at a time, within the month's quota. -->
        <div v-if="unknown.length" class="flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle p-4" data-testid="value-suggestions-ask">
          <span class="flex flex-col gap-1 text-body text-text-secondary">
            <span>
              <template v-if="quotaPaused">{{ t('stats.valueSuggestions.quotaPaused') }}</template>
              <template v-else-if="asking">{{ t('stats.valueSuggestions.asking', { done: askedCount, count: askTotal }) }}</template>
              <template v-else>{{ t('stats.valueSuggestions.toAsk', { count: unknown.length }) }}</template>
            </span>
            <!-- What is left of the month's requests, before asking (each price takes one or two). -->
            <span v-if="requestsLeft !== null && !quotaPaused && !asking" class="text-chip text-text-muted" data-testid="value-suggestions-requests-left">
              {{ t('stats.valueSuggestions.requestsLeft', { count: requestsLeft }) }}
            </span>
          </span>
          <div class="flex gap-2">
            <button v-if="asking" type="button" class="btn btn-secondary btn-sm" data-testid="value-suggestions-stop" @click="stopAsking = true">{{ t('stats.valueSuggestions.stop') }}</button>
            <BaseButton v-else variant="secondary" size="sm" :disabled="quotaPaused" data-testid="value-suggestions-fetch" @click="ask">
              {{ t('stats.valueSuggestions.ask', { count: unknown.length }) }}
            </BaseButton>
          </div>
        </div>

        <div class="flex flex-wrap justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" data-testid="value-check-all" @click="tick(true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" data-testid="value-uncheck-all" @click="tick(false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
        </div>

        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <li
            v-for="row in rows"
            :key="row.coinId"
            class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-1 rounded-sm px-2 py-2 transition-colors hover:bg-card-hover sm:grid-cols-[auto_minmax(0,1fr)_auto]"
            data-testid="value-suggestion"
          >
            <input
              :id="`value-suggestion-${row.coinId}`"
              v-model="row.checked"
              type="checkbox"
              class="h-4 w-4 cursor-pointer accent-[var(--accent-gold)] disabled:cursor-default disabled:opacity-40"
              :disabled="row.status !== 'price'"
            />
            <label :for="`value-suggestion-${row.coinId}`" class="min-w-0" :class="row.status === 'price' ? 'cursor-pointer' : ''">
              <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
              <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
                <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
                <span v-if="row.country">{{ row.country }}</span>
                <span v-if="row.year != null">· {{ formatNumistaYear(row.year) }}</span>
                <span>· {{ row.grade }}</span>
                <span v-if="row.currentValue != null" data-testid="value-suggestion-current">
                  · {{ t('stats.valueSuggestions.current', { value: formatCurrency(row.currentValue, currency) }) }}<template v-if="row.valueDate"> ({{ shortDate(row.valueDate) }})</template>
                </span>
              </span>
            </label>
            <span class="col-start-2 flex min-w-0 flex-col sm:col-start-3 sm:items-end" data-testid="value-suggestion-price">
              <template v-if="row.status === 'price' && row.price != null">
                <span class="text-body font-medium text-gold">{{ formatCurrency(row.price, currency) }}</span>
                <span v-if="row.currentValue != null && Math.abs(row.currentValue - row.price) < 0.005" class="text-chip text-text-muted">{{ t('stats.valueSuggestions.same') }}</span>
              </template>
              <span v-else-if="row.status === 'noPrice'" class="text-chip text-text-muted">{{ t('stats.valueSuggestions.noPrice') }}</span>
              <span v-else class="text-chip text-text-muted">{{ t('stats.valueSuggestions.unknown') }}</span>
            </span>
          </li>
        </ul>

        <!-- What is ticked, applied at once; clear of the add button in the corner. -->
        <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="value-suggestions-apply-bar">
          <span class="text-body text-text-secondary">{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</span>
          <BaseButton variant="primary" :disabled="!ticked.length || asking" :loading="applying" data-testid="value-suggestions-apply" @click="apply">
            {{ t('stats.valueSuggestions.apply', { count: ticked.length }) }}
          </BaseButton>
        </div>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
// Numista's price for its grade proposed as the value of each coin or
// banknote with none (kind missing), or with one older than 180 days
// (stale). The prices the app keeps are shown at once; the others are asked
// of Numista at the user's request, a few at a time, within the month's
// quota. The ticked ones are applied at once, to undo for a while: the
// value replaced stays in each coin's value history.
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  BULK_BATCH_SIZE,
  VALUE_FETCH_BATCH,
  applyValueSuggestions,
  fetchValueSuggestions,
  getValueSuggestions,
  newBulkUndoKey,
  undoValueSuggestions,
  type ValueSuggestion,
} from '@/api/client'
import CountryFlag from '@/components/CountryFlag.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { useToast } from '@/composables/useToast'
import { intlLocale, t } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { formatCurrency } from '@/utils/format'
import { formatNumistaYear } from '@/utils/numistaCatalog'

const props = defineProps<{ kind: 'missing' | 'stale' }>()
const emit = defineEmits<{ 'open-tab': [tab: 'grades']; changed: [] }>()

interface Row extends ValueSuggestion {
  checked: boolean
}

const { showToast } = useToast()
// Applied, with «Anular» for a while: undone, the values are as they were.
const { announce } = useBulkUndo()
const auth = useAuthStore()
const isAdmin = computed(() => auth.isAdmin)
const dailyUpdates = ref(true)
const rows = ref<Row[]>([])
const currency = ref('')
const withoutGrade = ref(0)
const unlinked = ref(0)
const quotaPaused = ref(false)
/** The requests the app may still make to Numista this month; null when not known. */
const requestsLeft = ref<number | null>(null)
const loading = ref(true)
const failed = ref(false)
const applying = ref(false)
const asking = ref(false)
const stopAsking = ref(false)
const askedCount = ref(0)
const askTotal = ref(0)

const unknown = computed(() => rows.value.filter((row) => row.status === 'unknown'))
const ticked = computed(() => rows.value.filter((row) => row.checked && row.status === 'price'))

function shortDate(value: string): string {
  return new Intl.DateTimeFormat(intlLocale(), { day: '2-digit', month: '2-digit', year: 'numeric' }).format(new Date(value))
}

function tick(checked: boolean) {
  for (const row of rows.value) row.checked = checked && row.status === 'price'
}

async function load() {
  loading.value = rows.value.length === 0
  failed.value = false
  try {
    const { data } = await getValueSuggestions(props.kind)
    // What the user unticked stays unticked; a new price comes ticked.
    const before = new Map(rows.value.map((row) => [row.coinId, row]))
    rows.value = (data.suggestions ?? []).map((suggestion) => {
      const previous = before.get(suggestion.coinId)
      const checked = suggestion.status === 'price' && (previous?.status !== 'price' || previous.checked)
      return { ...suggestion, checked }
    })
    currency.value = data.currency
    withoutGrade.value = data.withoutGrade ?? 0
    unlinked.value = data.unlinked ?? 0
    quotaPaused.value = data.quotaPaused === true
    requestsLeft.value = data.requestsLeft ?? null
    dailyUpdates.value = data.dailyUpdates !== false
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

// Asks Numista the missing prices, VALUE_FETCH_BATCH coins a request, until
// they are all asked for, the user stops, or Numista cannot be asked.
async function ask() {
  const ids = unknown.value.map((row) => row.coinId)
  asking.value = true
  stopAsking.value = false
  askedCount.value = 0
  askTotal.value = ids.length
  let status = 'ok'
  try {
    for (let start = 0; start < ids.length && !stopAsking.value; start += VALUE_FETCH_BATCH) {
      const batch = ids.slice(start, start + VALUE_FETCH_BATCH)
      const { data } = await fetchValueSuggestions(batch)
      askedCount.value = Math.min(ids.length, start + batch.length)
      status = data.status
      if (status !== 'ok') break
    }
  } catch {
    status = 'failed'
  } finally {
    asking.value = false
  }
  if (status === 'quota_limited') showToast(t('stats.valueSuggestions.quotaPaused'), 'error')
  else if (status !== 'ok') showToast(t('stats.valueSuggestions.askFailed'), 'error')
  await load()
}

// The ticked prices, BULK_BATCH_SIZE a request, as one change to undo.
async function apply() {
  const ids = ticked.value.map((row) => row.coinId)
  const undoKey = newBulkUndoKey()
  applying.value = true
  let applied = 0
  let undoable = false
  try {
    for (let start = 0; start < ids.length; start += BULK_BATCH_SIZE) {
      const { data } = await applyValueSuggestions(ids.slice(start, start + BULK_BATCH_SIZE), undoKey)
      applied += data.updated + data.confirmed
      undoable = undoable || data.undoable === true
    }
  } catch {
    showToast(t('stats.valueSuggestions.failed'), 'error')
  } finally {
    applying.value = false
  }
  if (!applied) return
  announce(t('stats.valueSuggestions.applied', { count: applied }), undoable ? undoKey : undefined, reloadAfterUndo, undoValueSuggestions)
  emit('changed')
  await load()
}

async function reloadAfterUndo() {
  emit('changed')
  await load()
}

onMounted(load)

// loading: Saúde waits for the list before going down to it.
defineExpose({ loading })
</script>
