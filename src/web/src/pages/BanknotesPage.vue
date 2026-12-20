<template>
  <!-- Wider on a computer: the filters' column beside the banknotes takes room. -->
  <div class="container" :class="{ '!max-w-[1440px]': !isMobile }">
    <DesktopPageContext :title="t('banknotes.title')">
      <template #actions>
        <AppIconButton :title="selectLabel" :active="selectMode" @click="toggleSelectMode">
          <CheckSquare :size="20" />
        </AppIconButton>
        <AppIconButton :title="t('collection.export.button')" data-testid="banknotes-export" @click="showExport = true">
          <FileSpreadsheet :size="20" />
        </AppIconButton>
      </template>
      <header v-if="!isMobile" class="page-header">
        <h1>{{ t('banknotes.title') }}</h1>
        <span class="ml-auto flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" :aria-pressed="selectMode" data-testid="banknotes-select" @click="toggleSelectMode">{{ selectLabel }}</button>
          <button type="button" class="btn btn-secondary btn-sm" @click="showExport = true">
            <FileSpreadsheet :size="14" aria-hidden="true" /> {{ t('collection.export.button') }}
          </button>
        </span>
      </header>
    </DesktopPageContext>

    <!-- On a phone, as the coin gallery: a floating button opening the
         search with the filters in a sheet (the app's floating "+" adds a
         banknote). -->
    <MobileFilterBar
      v-if="isMobile"
      v-model:search="search"
      v-model:menu-open="menuOpen"
      :placeholder="t('banknotes.searchPlaceholder')"
      :active-filters="activeFilterCount"
      :done-label="t('banknotes.showResults', { count: total })"
      @clear="clearFilters"
    >
      <div class="flex flex-col gap-[0.4rem]">
        <span class="section-label mb-0">{{ t('collection.menu.selection') }}</span>
        <button
          type="button"
          class="h-10 w-full rounded-sm border border-border-subtle bg-card px-[0.7rem] text-left text-body font-medium text-text-secondary transition-all hover:border-gold"
          :class="selectMode ? 'border-gold bg-[var(--accent-gold-dim)] text-gold' : ''"
          :aria-pressed="selectMode"
          data-testid="banknotes-select"
          @click="toggleSelectMode"
        >
          {{ selectMode ? t('collection.menu.exitSelection') : t('collection.menu.enableSelection') }}
        </button>
      </div>
      <BanknoteFilters
        v-model:sort-key="sortKey"
        v-model:group-by="groupBy"
        v-model:country="country"
        v-model:classification="classification"
        v-model:denomination="denomination"
        :denomination-options="denominationOptions"
        :era="era"
        @update:era="chooseEra"
        :theme="theme"
        @update:theme="chooseTheme"
        :trade="trade"
        @update:trade="chooseTrade"
        v-model:layout="layout"
        :country-choices="countryChoices"
        :classifications="classifications"
        :era-options="eraOptions"
        :theme-options="themeOptions"
        stacked
      />
      <button type="button" class="btn btn-secondary btn-sm w-full justify-center" @click="showExport = true">
        <FileSpreadsheet :size="14" aria-hidden="true" /> {{ t('collection.export.button') }}
      </button>
    </MobileFilterBar>

    <!-- On a wider screen, as the coin gallery's: the search, grid or list and
         the filters in a column beside the banknotes, kept in sight while they scroll. -->
    <div :class="isMobile ? '' : 'grid grid-cols-[15rem_minmax(0,1fr)] items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]'" data-testid="banknotes-layout-columns">
      <aside
        v-if="!isMobile"
        class="sticky top-[76px] flex max-h-[calc(100dvh-92px)] min-w-0 flex-col gap-4 overflow-y-auto rounded-md border border-border-subtle bg-card p-4 shadow-card"
        :aria-label="t('collection.menu.filters')"
        data-testid="banknotes-search-card"
      >
        <SearchBar v-model="search" class="!max-w-none w-full" box :placeholder="t('banknotes.searchPlaceholder')" />
        <ViewToggle
          :model-value="layout"
          :options="layoutOptions"
          :label="t('collection.view.layout')"
          test-id-prefix="banknotes-layout"
          @update:model-value="layout = $event ?? 'grid'"
        />
        <ClearFiltersButton v-if="activeFilterCount" class="self-start" @clear="clearFilters" />
        <BanknoteFilters
          v-model:sort-key="sortKey"
          v-model:group-by="groupBy"
          v-model:country="country"
          v-model:classification="classification"
          v-model:denomination="denomination"
          :denomination-options="denominationOptions"
          :era="era"
          @update:era="chooseEra"
          :theme="theme"
          @update:theme="chooseTheme"
          :trade="trade"
          @update:trade="chooseTrade"
          v-model:layout="layout"
          :country-choices="countryChoices"
          :classifications="classifications"
          :era-options="eraOptions"
          :theme-options="themeOptions"
          :show-layout="false"
          stacked
        />
      </aside>

      <div class="min-w-0">
        <!-- Opened from the Collection page's duplicates to trade, its banknotes by
         circulation, or the statistics' banknotes without a grade. -->
        <div v-if="repeated || trade || circulation || ungraded || shownPeriod" class="mb-3 flex flex-wrap items-center gap-2">
          <button
            v-if="shownPeriod"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: shownPeriod })"
            data-testid="banknotes-filter-period"
            @click="clearPeriod"
          >
            {{ shownPeriod }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="circulation"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: circulationLabel })"
            data-testid="banknotes-filter-circulation"
            @click="clearCirculation"
          >
            {{ circulationLabel }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="repeated"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('banknotes.repeatedOnly') })"
            data-testid="banknotes-filter-repeated"
            @click="clearRepeated"
          >
            {{ t('banknotes.repeatedOnly') }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="trade"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('collection.view.tradeOnly') })"
            data-testid="banknotes-filter-trade"
            @click="chooseTrade(false)"
          >
            {{ t('collection.view.tradeOnly') }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="ungraded"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('collection.activeFilters.ungraded') })"
            data-testid="banknotes-filter-ungraded"
            @click="clearUngraded"
          >
            {{ t('collection.activeFilters.ungraded') }} <X :size="12" aria-hidden="true" />
          </button>
        </div>

        <div v-if="loading" class="loading-overlay">
          <div class="spinner"></div>
          <p>{{ t('collection.loading') }}</p>
        </div>
        <p v-else-if="failed" class="text-body text-text-secondary" role="alert">{{ t('banknotes.failed') }}</p>
        <template v-else-if="banknotes.length">
          <!-- Select mode: every banknote shown (or, past the 2000 loaded, every one the search finds), or none, at once. -->
          <div v-if="selectMode" class="mb-3 flex flex-wrap items-center gap-2" data-testid="banknotes-select-bar">
            <button type="button" class="btn btn-sm btn-secondary" @click="selectAll">{{ total > banknotes.length ? t('collection.selectPage') : t('collection.selectAll') }}</button>
            <button v-if="total > banknotes.length" type="button" class="btn btn-sm btn-secondary" :disabled="selectingSearch" data-testid="banknotes-select-search" @click="selectSearch">{{ t('banknotes.selectSearch', { count: total }) }}</button>
            <button type="button" class="btn btn-sm btn-secondary" @click="deselectAll">{{ t('collection.deselectAll') }}</button>
            <span class="ml-2 text-body text-text-secondary" data-testid="banknotes-selected-count">{{ t('collection.selectedCount', { count: selectedIds.size }) }}</span>
          </div>
          <!-- All in one list, or by country, monetary system, year or rarity, as the coin gallery. -->
          <section v-for="group in groups" :key="group.key" class="mb-8 last:mb-0" :aria-label="groupBy === 'none' ? t('banknotes.groupNone') : group.label" data-testid="banknotes-group">
            <h2 v-if="groupBy !== 'none'" class="mb-3 flex items-baseline gap-2 border-b border-border-subtle pb-1 font-display text-lg font-medium text-heading">
              <span v-if="groupBy === 'country' && hasCountryFlag(group.label)" class="font-sans" aria-hidden="true" data-testid="group-flag"><CountryFlag :country="group.label" /></span>
              {{ group.label }}
              <span class="font-sans text-chip font-normal text-text-muted">{{ t('banknotes.groupCount', { count: group.coins.length }) }}</span>
            </h2>
            <CoinListTable
              v-if="layout === 'list'"
              :coins="group.coins"
              :show-presentation="false"
              :selectable="selectMode"
              :selected-ids="selectedIds"
              @toggle-select="toggleSelect"
            />
            <div v-else class="coins-grid" data-testid="banknotes-grid">
              <CoinCard
                v-for="banknote in group.coins"
                :key="banknote.id"
                :coin="banknote"
                :selectable="selectMode"
                :selected="selectedIds.has(banknote.id)"
                @toggle-select="toggleSelect"
              />
            </div>
          </section>
          <p v-if="banknotes.length < total" class="mt-4 text-body text-text-secondary" role="status">{{ t('collection.groups.truncated', { shown: banknotes.length, total }) }}</p>
        </template>
        <div v-else class="empty-state" data-testid="banknotes-empty">
          <h3>{{ filtered ? t('banknotes.empty.noMatchTitle') : t('banknotes.empty.title') }}</h3>
          <p>{{ filtered ? t('banknotes.empty.noMatchBody') : t('banknotes.empty.body') }}</p>
        </div>

        <!-- Room at the end: on a phone, above the floating buttons. -->
        <div :class="isMobile ? 'h-32' : 'h-16'" aria-hidden="true"></div>
      </div>
    </div>

    <BulkActionBar kind="banknote" :visible="selectMode && selectedIds.size > 0" :selected-count="selectedIds.size" @set="showSetPicker = true" @grade="bulkPicking = 'grade'" @theme="bulkPicking = 'theme'" @rarity="bulkPicking = 'rarity'" @trade="bulkPicking = 'trade'" @delete="deleteSelected" />
    <BulkValuePickerModal
      :open="bulkPicking !== null"
      :title="bulkPickerTitle"
      :hint="bulkPickerHint"
      :options="bulkPickerOptions"
      :unset-label="bulkPickerUnset"
      @select="setSelectedValue"
      @close="bulkPicking = null"
    />
    <BulkSetPickerModal :open="showSetPicker" :sets="standardSets" @select="addSelectedToSet" @close="showSetPicker = false" />
    <ExportDialog :open="showExport" kind="banknote" :params="listParams()" :count="total" :filtered="filtered" @close="showExport = false" />
  </div>
</template>

<script setup lang="ts">
// The banknotes of the collection, apart from its coins, country by country:
// a search, a country filter, an order and a grid or list (their numbers are
// on the Collection page). Their own filters, so the coin gallery's never
// leak in. On a phone it is laid out as the coin gallery: a floating button
// opening the search with the filters in a sheet. The app's floating "+"
// adds a banknote.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { bulkAction, newBulkUndoKey, getCoinCountries, getCoinDenominations, getCoinIds, getCoinEras, getCoinThemes, getCoins, getCollectionSummary, getSets, type CoinCountryCount, type CoinDenominationCount, type CoinEraCount, type CoinThemeCount, type CollectionClassification } from '@/api/client'
import { normalizeCoinSetType, type Coin, type CollectionSetOption } from '@/types'
import { CheckSquare, FileSpreadsheet, LayoutGrid, List, X } from 'lucide-vue-next'
import BulkActionBar from '@/components/BulkActionBar.vue'
import BulkSetPickerModal from '@/components/BulkSetPickerModal.vue'
import BulkValuePickerModal from '@/components/BulkValuePickerModal.vue'
import { bulkChangeQuestion, bulkTradeToast, useBulkValuePicker } from '@/composables/useBulkValuePicker'
import CoinCard from '@/components/CoinCard.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import ClearFiltersButton from '@/components/ui/ClearFiltersButton.vue'
import BanknoteFilters, { type BanknoteLayout } from '@/components/collection/BanknoteFilters.vue'
import CoinListTable from '@/components/collection/CoinListTable.vue'
import MobileFilterBar from '@/components/collection/MobileFilterBar.vue'
import SearchBar from '@/components/SearchBar.vue'
import ViewToggle from '@/components/collection/ViewToggle.vue'
import { t } from '@/i18n'
import { useBulkSelect } from '@/composables/useBulkSelect'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { useBulkUndo } from '@/composables/useBulkUndo'
import { useLayout } from '@/composables/useLayout'
import { BANKNOTE_GROUPINGS, groupCoins, groupsFollowSort, type BanknoteGrouping } from '@/utils/coinAttributes'
import CountryFlag from '@/components/CountryFlag.vue'
import type { CountrySelectOption } from '@/components/CountrySelect.vue'
import ExportDialog from '@/components/collection/ExportDialog.vue'
import { rememberBrowseSequence } from '@/utils/browseSequence'
import { hasCountryFlag } from '@/utils/countryFlags'
import { byCountryName, countryMenuChoices, extinctCountryFilter, extinctQuery, isExtinctFilter } from '@/utils/countryFilter'

// Every banknote is loaded, to show each country's together: pages of 100, up to 2000.
const PAGE_SIZE = 100
const MAX_BANKNOTES = 2000
const LAYOUT_KEY = 'banknotes:layout'
const GROUP_BY_KEY = 'banknotes:groupBy'

const banknotes = ref<Coin[]>([])
const total = ref(0)
const loading = ref(true)
const failed = ref(false)
const countries = ref<CoinCountryCount[]>([])

const route = useRoute()
const router = useRouter()
const { isMobile } = useLayout()
// The phone's filters sheet.
const menuOpen = ref(false)

// A search, from the statistics' rulers: "?search=Carmona".
const search = ref(typeof route.query.search === 'string' ? route.query.search : '')
// A country, from the collection's map ("?country=Portugal"), or one that no
// longer exists, from the extinct countries' page ("?extinct=ussr").
const country = ref(typeof route.query.extinct === 'string' && route.query.extinct
  ? extinctCountryFilter(route.query.extinct)
  : typeof route.query.country === 'string' ? route.query.country : '')
// One period of the country, from the statistics' periods: "?country=Portugal&period=…".
const period = ref(typeof route.query.period === 'string' ? route.query.period : '')
// Only the banknotes held more than once: "?repeated=true".
const repeated = ref(route.query.repeated === 'true')
// Only those on the trade list (held more than once, or offered to trade): "?trade=true".
const trade = ref(route.query.trade === 'true')
// Only those still legal tender, or no longer: "?circulation=current" or "demonetized".
const circulation = ref<'' | 'current' | 'demonetized'>(route.query.circulation === 'current' || route.query.circulation === 'demonetized' ? route.query.circulation : '')
// Only those without a grade, to grade them: "?ungraded=true".
const ungraded = ref(route.query.ungraded === 'true')
const circulationLabel = computed(() => (circulation.value === 'demonetized' ? t('banknotes.demonetizedOnly') : t('banknotes.currentOnly')))
const classification = ref('')
// One era, from the filters or the statistics' eras: "?era=modern".
const era = ref(typeof route.query.era === 'string' ? route.query.era : '')
// One theme, from the filters or the statistics' themes: "?theme=People".
const theme = ref(typeof route.query.theme === 'string' ? route.query.theme : '')
// One face value, as written: "?denomination=1000 Escudos".
const denomination = ref(typeof route.query.denomination === 'string' ? route.query.denomination : '')
const denominationOptions = ref<CoinDenominationCount[]>([])
const eraOptions = ref<CoinEraCount[]>([])
const themeOptions = ref<CoinThemeCount[]>([])
const classifications = ref<CollectionClassification[]>([])
// How many of the banknotes' countries no longer exist (USSR, Yugoslavia…).
const extinctCountries = ref(0)
const groupBy = ref<BanknoteGrouping>(readGroupBy())
const sortKey = ref('updated_at_desc')
const layout = ref<BanknoteLayout>(readLayout())
const layoutOptions = computed(() => [
  { value: 'grid' as const, label: t('collection.view.grid'), icon: LayoutGrid },
  { value: 'list' as const, label: t('collection.view.list'), icon: List },
])

// "All countries", the country that no longer exists chosen on its page,
// then each country with its flag and count and, in its alphabetical place
// among them, "Extinct countries" when the banknotes have any.
const countryChoices = computed((): CountrySelectOption[] => countryMenuChoices(countries.value, extinctCountries.value, country.value))
const filtered = computed(() => Boolean(search.value.trim() || country.value || repeated.value || trade.value || circulation.value || ungraded.value || classification.value || denomination.value || era.value || theme.value))
// How many filters are on (not the search), shown on the phone's filter button.
const activeFilterCount = computed(() => [country.value, repeated.value, trade.value, circulation.value, ungraded.value, classification.value, denomination.value, era.value, theme.value].filter(Boolean).length)
// The spreadsheet of the banknotes shown, or of the whole collection.
const showExport = ref(false)
// By country (by name), year (oldest first) or rarity, as the coin gallery; those without one last.
// The groups follow the order chosen, but in the gallery's own (see groupsFollowSort).
const groups = computed(() => groupCoins(banknotes.value, groupBy.value, groupsFollowSort(sortKey.value)))
// A banknote's page goes to the previous and the next one in this order.
watch(groups, (value) => {
  rememberBrowseSequence('banknotes', value.flatMap((group) => group.coins.map((item) => item.id)))
}, { immediate: true })

// Select mode, as in the coin gallery: banknotes to add to a set or delete
// together. The app's flag keeps the floating assistant out of the way.
const { bulkSelectActive } = useBulkSelect()
const { showAlert, showConfirm } = useDialog()
const { showToast } = useToast()
const { announce: announceBulk } = useBulkUndo()
const selectMode = ref(false)
const selectedIds = ref(new Set<number>())
const showSetPicker = ref(false)
const standardSets = ref<CollectionSetOption[]>([])
const selectLabel = computed(() => (selectMode.value ? t('app.header.cancelSelection') : t('banknotes.select')))

function toggleSelectMode() {
  selectMode.value = !selectMode.value
  bulkSelectActive.value = selectMode.value
  selectedIds.value = new Set()
  if (selectMode.value && !standardSets.value.length) void loadSets()
}

function toggleSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

function selectAll() {
  selectedIds.value = new Set(banknotes.value.map((banknote) => banknote.id))
}

// Every banknote the search and the filters find, past those loaded (at most 5000).
const selectingSearch = ref(false)
async function selectSearch() {
  selectingSearch.value = true
  try {
    const { data } = await getCoinIds(listParams())
    selectedIds.value = new Set(data.ids)
    if (data.total > data.ids.length) showToast(t('collection.selectSearchCapped', { count: data.ids.length }), 'info')
  } catch {
    showToast(t('collection.selectSearchFailed'), 'error')
  } finally {
    selectingSearch.value = false
  }
}

function deselectAll() {
  selectedIds.value = new Set()
}

// Another search or filter shows other banknotes: those selected for the one
// before go, so an action never reaches banknotes out of sight.
watch([search, country, period, repeated, trade, circulation, ungraded, classification, denomination, era, theme], () => {
  if (selectedIds.value.size) selectedIds.value = new Set()
})

function leaveSelectMode() {
  selectMode.value = false
  bulkSelectActive.value = false
  selectedIds.value = new Set()
}

async function loadSets() {
  try {
    standardSets.value = ((await getSets()).data?.sets ?? [])
      .filter((set) => normalizeCoinSetType(set.setType) === 'standard')
      .map((set) => ({ id: set.id, name: set.name, color: set.color }))
  } catch {
    standardSets.value = []
  }
}

async function deleteSelected() {
  const count = selectedIds.value.size
  if (!await showConfirm(t('banknotes.bulk.confirmDelete', { count }), { title: t('common.delete'), variant: 'danger' })) return
  try {
    await bulkAction([...selectedIds.value], 'delete')
    leaveSelectMode()
    void load()
    void loadCountries()
    void loadSummary()
    void loadEras()
  } catch {
    await showAlert(t('banknotes.bulk.deleteFailed'), { title: t('common.error') })
  }
}

async function addSelectedToSet(setId: number) {
  showSetPicker.value = false
  const name = standardSets.value.find((set) => set.id === setId)?.name ?? ''
  const change = t('collection.bulk.changeSet', { name })
  if (!await confirmMany(change)) return
  try {
    const undoKey = newBulkUndoKey()
    const { affected, undoable } = await bulkAction([...selectedIds.value], 'set', { setId, undoKey })
    leaveSelectMode()
    announceBulk(t('banknotes.bulk.changed', { count: affected, change }), undoable ? undoKey : undefined, load)
  } catch {
    await showAlert(t('collection.bulk.applySetFailed'), { title: t('common.error') })
  }
}

// One grade or theme for every banknote selected.
const {
  picking: bulkPicking,
  options: bulkPickerOptions,
  title: bulkPickerTitle,
  hint: bulkPickerHint,
  unsetLabel: bulkPickerUnset,
  describe: describeBulkValue,
} = useBulkValuePicker('banknote', () => selectedIds.value.size)

// Many banknotes changed at once are asked about first (it can be undone only
// from the toast that follows): true to go on.
async function confirmMany(change: string): Promise<boolean> {
  const question = bulkChangeQuestion('banknote', selectedIds.value.size, change)
  return !question || showConfirm(question, { confirmLabel: t('collection.bulk.confirmApply') })
}

async function setSelectedValue(value: string) {
  const action = bulkPicking.value
  if (!action) return
  const change = describeBulkValue(value)
  bulkPicking.value = null
  if (!await confirmMany(change)) return
  try {
    const count = selectedIds.value.size
    const undoKey = newBulkUndoKey()
    const { affected, undoable } = await bulkAction([...selectedIds.value], action, { value, undoKey })
    leaveSelectMode()
    const reload = () => {
      void load()
      if (action === 'theme') void loadEras()
    }
    reload()
    // Said in a toast, with «Anular» for a while.
    const message = action === 'trade' ? bulkTradeToast('banknote', value === 'true', count) : t('banknotes.bulk.changed', { count: affected, change })
    announceBulk(message, undoable ? undoKey : undefined, reload)
  } catch {
    await showAlert(t('collection.bulk.updateFailed'), { title: t('common.error') })
  }
}

function clearCirculation() {
  circulation.value = ''
  const query = { ...route.query }
  delete query.circulation
  void router.replace({ query })
}

// The period is one of the country chosen: without it, or with another, it goes.
const shownPeriod = computed(() => (country.value && period.value ? period.value : ''))

function clearPeriod() {
  period.value = ''
  if (route.query.period === undefined) return
  const query = { ...route.query }
  delete query.period
  void router.replace({ query })
}

function clearUngraded() {
  ungraded.value = false
  const query = { ...route.query }
  delete query.ungraded
  void router.replace({ query })
}

// Only those on the trade list, or every one: the address no longer keeps the trade list's link.
function chooseTrade(value: boolean) {
  trade.value = value
  if (route.query.trade === undefined) return
  const query = { ...route.query }
  delete query.trade
  void router.replace({ query })
}

function clearRepeated() {
  repeated.value = false
  const query = { ...route.query }
  delete query.repeated
  void router.replace({ query })
}

// Another era chosen: the address no longer keeps the one the statistics opened it with.
function chooseEra(value: string) {
  era.value = value
  if (route.query.era === undefined) return
  const query = { ...route.query }
  delete query.era
  void router.replace({ query })
}

// Another theme chosen: the address no longer keeps the one the statistics opened it with.
function chooseTheme(value: string) {
  theme.value = value
  if (route.query.theme === undefined) return
  const query = { ...route.query }
  delete query.theme
  void router.replace({ query })
}

/** Every filter off, those the address brought too; the search and the order stay. */
function clearFilters() {
  country.value = ''
  classification.value = ''
  denomination.value = ''
  era.value = ''
  theme.value = ''
  period.value = ''
  repeated.value = false
  trade.value = false
  circulation.value = ''
  ungraded.value = false
  const query = { ...route.query }
  delete query.repeated
  delete query.trade
  delete query.circulation
  delete query.ungraded
  delete query.extinct
  delete query.country
  delete query.era
  delete query.theme
  delete query.period
  delete query.denomination
  void router.replace({ query })
}

function readLayout(): BanknoteLayout {
  try {
    return localStorage.getItem(LAYOUT_KEY) === 'list' ? 'list' : 'grid'
  } catch {
    return 'grid'
  }
}

watch(layout, (value) => {
  try {
    localStorage.setItem(LAYOUT_KEY, value)
  } catch {
    // The choice still applies for this visit.
  }
})

function readGroupBy(): BanknoteGrouping {
  try {
    const saved = localStorage.getItem(GROUP_BY_KEY)
    return BANKNOTE_GROUPINGS.find((option) => option === saved) ?? 'country'
  } catch {
    return 'country'
  }
}

watch(groupBy, (value) => {
  try {
    localStorage.setItem(GROUP_BY_KEY, value)
  } catch {
    // The choice still applies for this visit.
  }
})

// The list's filters and order, as the server takes them (without the page).
function listParams() {
  const [sort, order] = [sortKey.value.slice(0, sortKey.value.lastIndexOf('_')), sortKey.value.slice(sortKey.value.lastIndexOf('_') + 1)]
  return {
    kind: 'banknote' as const,
    wishlist: 'false',
    search: search.value.trim() || undefined,
    country: country.value && !isExtinctFilter(country.value) ? country.value : undefined,
    period: country.value && period.value ? period.value : undefined,
    extinct: extinctQuery(country.value),
    repeated: repeated.value ? 'true' : undefined,
    trade: trade.value ? 'true' : undefined,
    circulation: circulation.value || undefined,
    ungraded: ungraded.value ? 'true' : undefined,
    classification: classification.value || undefined,
    denomination: denomination.value || undefined,
    era: era.value || undefined,
    theme: theme.value || undefined,
    sort,
    order,
  }
}

// Only the latest request's answer is shown.
let request = 0
async function load() {
  const current = ++request
  loading.value = true
  failed.value = false
  const params = listParams()
  try {
    const all: Coin[] = []
    let reported = 0
    for (let page = 1; all.length < MAX_BANKNOTES; page += 1) {
      const res = await getCoins({ ...params, page, limit: PAGE_SIZE })
      if (current !== request) return
      const coins = res.data.coins ?? []
      reported = res.data.total
      all.push(...coins)
      if (!coins.length || all.length >= reported) break
    }
    banknotes.value = all
    total.value = reported
  } catch {
    if (current !== request) return
    banknotes.value = []
    total.value = 0
    failed.value = true
  } finally {
    if (current === request) loading.value = false
  }
}

async function loadCountries() {
  try {
    countries.value = byCountryName((await getCoinCountries('banknote')).data ?? [])
  } catch {
    // Without them the list is still shown, unfiltered.
  }
}

// The banknotes' face values, eras and themes, for their filters.
async function loadEras() {
  try {
    denominationOptions.value = (await getCoinDenominations('banknote')).data ?? []
  } catch {
    denominationOptions.value = []
  }
  try {
    eraOptions.value = (await getCoinEras('banknote')).data ?? []
  } catch {
    eraOptions.value = []
  }
  try {
    themeOptions.value = (await getCoinThemes('banknote')).data ?? []
  } catch {
    themeOptions.value = []
  }
}

// From the banknotes' summary: Numista's kinds of banknote in the
// collection (from its cached types), and how many of their countries no
// longer exist.
async function loadSummary() {
  try {
    const { data } = await getCollectionSummary('banknote')
    classifications.value = data.classifications ?? []
    extinctCountries.value = data.extinctCountries ?? 0
  } catch {
    classifications.value = []
    extinctCountries.value = 0
  }
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
})
watch([country, period, sortKey, repeated, trade, circulation, ungraded, classification, denomination, era, theme], () => void load())

// Another country chosen: the address no longer keeps the one it opened with, nor its period.
watch(country, (value) => {
  if (period.value) clearPeriod()
  const staleExtinct = Boolean(route.query.extinct) && !isExtinctFilter(value)
  const staleCountry = typeof route.query.country === 'string' && route.query.country !== value
  if (staleExtinct || staleCountry) {
    const query = { ...route.query }
    if (staleExtinct) delete query.extinct
    if (staleCountry) delete query.country
    void router.replace({ query })
  }
})

onMounted(() => {
  void load()
  void loadCountries()
  void loadSummary()
  void loadEras()
})
onBeforeUnmount(() => {
  clearTimeout(searchTimer)
  if (selectMode.value) bulkSelectActive.value = false
})
</script>
