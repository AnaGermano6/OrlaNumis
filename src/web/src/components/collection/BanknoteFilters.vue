<template>
  <!-- Every filter the same size, as in the coin gallery; one under another in a phone's sheet. -->
  <div
    :class="stacked ? 'flex flex-col gap-4' : ['grid grid-cols-1 gap-3 sm:grid-cols-2', columns]"
    data-testid="banknotes-filters"
  >
    <label class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collection.menu.sort') }}</span>
      <select :value="sortKey" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="banknotes-sort" @change="$emit('update:sortKey', ($event.target as HTMLSelectElement).value)">
        <option value="updated_at_desc">{{ t('collection.sort.lastUpdated') }}</option>
        <option value="created_at_desc">{{ t('collection.sort.newest') }}</option>
        <option value="created_at_asc">{{ t('collection.sort.oldest') }}</option>
        <option value="current_value_desc">{{ t('collection.sort.priceHighLow') }}</option>
        <option value="current_value_asc">{{ t('collection.sort.priceLowHigh') }}</option>
      </select>
    </label>
    <label class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collection.view.groupBy') }}</span>
      <select :value="groupBy" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="banknotes-group-by" @change="$emit('update:groupBy', ($event.target as HTMLSelectElement).value as BanknoteGrouping)">
        <option v-for="option in BANKNOTE_GROUPINGS" :key="option" :value="option">{{ t(GROUPING_LABELS[option]) }}</option>
      </select>
    </label>
    <div class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('coinFields.country') }}</span>
      <CountrySelect :model-value="country" :options="countryChoices" :label="t('coinFields.country')" data-testid="banknotes-country" @update:model-value="$emit('update:country', $event)" />
    </div>
    <!-- The banknotes' face values, by unit and amount, when they have more than one. -->
    <div v-if="showDenomination" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collection.menu.denomination') }}</span>
      <DenominationFilter :model-value="denomination" :denominations="denominationOptions" @update:model-value="$emit('update:denomination', $event)" />
    </div>
    <!-- Numista's kinds of banknote in the collection, when it says any. -->
    <label v-if="showClassification" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('banknotes.classification') }}</span>
      <select :value="classification" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="banknotes-classification" @change="$emit('update:classification', ($event.target as HTMLSelectElement).value)">
        <option value="">{{ t('collection.view.allClassifications') }}</option>
        <option v-for="option in classifications" :key="option.key" :value="option.key">{{ collectionClassificationLabel(option) }} ({{ option.count }})</option>
      </select>
    </label>
    <!-- The banknotes' themes, when one has a theme (or one is chosen, from the statistics). -->
    <label v-if="showTheme" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('coinFields.theme') }}</span>
      <select :value="theme" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="banknotes-theme" @change="$emit('update:theme', ($event.target as HTMLSelectElement).value)">
        <option value="">{{ t('collection.view.allThemes') }}</option>
        <option v-for="option in themeChoices" :key="option.theme" :value="option.theme">{{ themeLabel(option.theme) }}<template v-if="option.count"> ({{ option.count }})</template></option>
      </select>
    </label>
    <!-- The banknotes' eras, when they have more than one (or one is chosen, from the statistics). -->
    <label v-if="showEra" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('coinFields.era') }}</span>
      <select :value="era" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="banknotes-era" @change="$emit('update:era', ($event.target as HTMLSelectElement).value)">
        <option value="">{{ t('collection.view.allEras') }}</option>
        <option v-for="option in eraChoices" :key="option.era" :value="option.era">{{ eraLabel(option.era) }}<template v-if="option.count"> ({{ option.count }})</template></option>
      </select>
    </label>
    <!-- Only those on the trade list: held more than once, or offered to trade. -->
    <label v-if="trade !== undefined" class="flex min-h-10 min-w-0 cursor-pointer items-center gap-2 self-end text-body text-text-primary" data-testid="banknotes-trade-filter">
      <input type="checkbox" class="h-4 w-4 accent-[var(--accent-gold)]" :checked="trade" @change="$emit('update:trade', ($event.target as HTMLInputElement).checked)" />
      {{ t('collection.view.tradeOnly') }}
    </label>
    <div v-if="props.showLayout" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collection.view.layout') }}</span>
      <div class="flex h-10 w-full rounded-sm border border-border-subtle bg-input p-[2px]" role="group" :aria-label="t('collection.view.layout')">
        <button
          v-for="option in LAYOUTS"
          :key="option.id"
          type="button"
          class="inline-flex min-w-0 flex-1 items-center justify-center gap-1 rounded-[6px] px-2 text-chip transition-all"
          :class="layout === option.id ? 'bg-gold text-surface font-semibold' : 'bg-transparent font-medium text-text-secondary hover:bg-card-hover hover:text-text-primary'"
          :aria-pressed="layout === option.id"
          @click="$emit('update:layout', option.id)"
        >
          <component :is="option.icon" v-if="stacked" :size="16" aria-hidden="true" />
          {{ t(option.label) }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// The banknote gallery's order, grouping, filters and layout: in a row above
// the banknotes on a wider screen, in the filters sheet on a phone.
import { computed } from 'vue'
import { LayoutGrid, List } from 'lucide-vue-next'
import type { CoinDenominationCount, CoinEraCount, CoinThemeCount, CollectionClassification } from '@/api/client'
import { eraLabel, showsEra, themeLabel } from '@/i18n/coinVocabulary'
import CountrySelect, { type CountrySelectOption } from '@/components/CountrySelect.vue'
import DenominationFilter from '@/components/collection/DenominationFilter.vue'
import { t, type MessageKey } from '@/i18n'
import { BANKNOTE_GROUPINGS, collectionClassificationLabel, type BanknoteGrouping } from '@/utils/coinAttributes'

export type BanknoteLayout = 'grid' | 'list'

const props = withDefaults(defineProps<{
  sortKey: string
  groupBy: BanknoteGrouping
  country: string
  classification: string
  layout: BanknoteLayout
  countryChoices: CountrySelectOption[]
  classifications: CollectionClassification[]
  /** '' or one era (modern, ancient…). */
  era?: string
  /** The banknotes' eras, with their counts. */
  eraOptions?: CoinEraCount[]
  /** '' or one face value, as written ("1000 Escudos"). */
  denomination?: string
  /** The banknotes' face values, with their counts, in the server's order. */
  denominationOptions?: CoinDenominationCount[]
  /** '' or one theme (People…). */
  theme?: string
  /** The banknotes' themes, with their counts. */
  themeOptions?: CoinThemeCount[]
  /** Only the banknotes on the trade list; no such filter when not given. */
  trade?: boolean
  /** One under another, as in a phone's sheet. */
  stacked?: boolean
  /** The grid or list choice among them (a wider screen has it beside the search). */
  showLayout?: boolean
}>(), { stacked: false, showLayout: true, era: '', eraOptions: () => [], denomination: '', denominationOptions: () => [], theme: '', themeOptions: () => [], trade: undefined })

defineEmits<{
  'update:sortKey': [value: string]
  'update:groupBy': [value: BanknoteGrouping]
  'update:country': [value: string]
  'update:classification': [value: string]
  'update:era': [value: string]
  'update:denomination': [value: string]
  'update:theme': [value: string]
  'update:trade': [value: boolean]
  'update:layout': [value: BanknoteLayout]
}>()

const GROUPING_LABELS: Record<BanknoteGrouping, MessageKey> = {
  none: 'banknotes.groupNone',
  country: 'coinFields.country',
  monetarySystem: 'coinFields.monetarySystem',
  year: 'collection.view.groupYear',
  rarity: 'coinFields.rarity',
}
const LAYOUTS: { id: BanknoteLayout, label: MessageKey, icon: typeof LayoutGrid }[] = [
  { id: 'grid', label: 'collection.view.grid', icon: LayoutGrid },
  { id: 'list', label: 'collection.view.list', icon: List },
]

const showClassification = computed(() => props.classifications.length > 0 || props.classification !== '')
const showEra = computed(() => showsEra() && (props.eraOptions.length > 1 || props.era !== ''))
const showTheme = computed(() => props.themeOptions.length > 0 || props.theme !== '')
const showDenomination = computed(() => props.denominationOptions.length > 1 || props.denomination !== '')
// The themes with their counts, and the one chosen elsewhere (the statistics') when the banknotes have none of it.
const themeChoices = computed((): CoinThemeCount[] =>
  props.theme && !props.themeOptions.some((option) => option.theme === props.theme)
    ? [...props.themeOptions, { theme: props.theme, count: 0 }]
    : props.themeOptions,
)
// The eras with their counts, and the one chosen elsewhere (the statistics') when the banknotes have none of it.
const eraChoices = computed((): CoinEraCount[] =>
  props.era && !props.eraOptions.some((option) => option.era === props.era)
    ? [...props.eraOptions, { era: props.era, count: 0 }]
    : props.eraOptions,
)
// A column per field on a wide screen.
const columns = computed(() => ['lg:grid-cols-3', 'lg:grid-cols-4', 'lg:grid-cols-5', 'lg:grid-cols-6', 'lg:grid-cols-7', 'lg:grid-cols-8'][Number(showDenomination.value) + Number(showClassification.value) + Number(showTheme.value) + Number(showEra.value) + Number(props.showLayout)])
</script>
