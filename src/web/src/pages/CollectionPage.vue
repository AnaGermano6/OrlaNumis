<template>
  <div ref="pullContainer" class="container" :class="isMobile ? 'pwa-mode' : '!max-w-[1440px]'" :style="pullDistance > 0 ? `transform: translateY(${pullDistance}px); transition: none` : ''">
    <div
      class="pointer-events-none fixed left-1/2 z-(--z-header) flex -translate-x-1/2 items-center gap-2 rounded-full border border-border-subtle bg-card px-4 py-[0.4rem] opacity-0 shadow-[0_2px_12px_var(--overlay-30)] transition-opacity"
      :class="{ 'pointer-events-auto': pullDistance > 0 || refreshing }"
      :style="`top: ${-50 + pullDistance * 0.6}px; opacity: ${Math.min(pullDistance / 60, 1)}`"
    >
      <div
        class="h-[18px] w-[18px] rounded-full border-2 border-border-subtle border-t-gold"
        :class="{ 'animate-spin': refreshing }"
        :style="refreshing ? '' : `transform: rotate(${pullDistance * 3}deg)`"
      ></div>
      <span class="whitespace-nowrap text-sm text-text-secondary">{{ refreshing ? t('common.pull.refreshing') : pullDistance >= 60 ? t('common.pull.release') : t('common.pull.pull') }}</span>
    </div>

    <!-- Its name, as the banknotes': in the title bar on a computer; a phone
         has the search and the filters button instead. -->
    <DesktopPageContext :title="t('nav.gallery')">
      <template #actions>
        <AppIconButton
          :title="selectMode ? t('app.header.cancelSelection') : t('app.header.selectCoins')"
          :active="selectMode"
          data-testid="gallery-select"
          @click="toggleSelectMode"
        >
          <CheckSquare :size="20" />
        </AppIconButton>
        <AppIconButton :title="t('collection.export.button')" data-testid="gallery-export" @click="showExport = true">
          <FileSpreadsheet :size="20" />
        </AppIconButton>
      </template>
      <header v-if="!isMobile" class="page-header" data-testid="gallery-title">
        <h1>{{ t('nav.gallery') }}</h1>
        <span class="ml-auto">
          <button type="button" class="btn btn-secondary btn-sm" @click="showExport = true">
            <FileSpreadsheet :size="14" aria-hidden="true" /> {{ t('collection.export.button') }}
          </button>
        </span>
      </header>
    </DesktopPageContext>

    <MobileCollectionHeader
      v-if="isMobile"
      v-model:search="search"
      v-model:menu-open="menuOpen"
      v-model:selected-denomination="selectedDenomination"
      v-model:selected-set="selectedSet"
      v-model:sort-key="sortKey"
      v-model:view-mode="viewMode"
      v-model:layout="layout"
      v-model:grid-side="gridSide"
      :select-mode="selectMode"
      :user-sets="userSets"
      :denomination-options="denominationOptions"
      :active-filters="activeFilterCount"
      :total="store.total"
      @toggle-select-mode="toggleSelectMode"
      @clear="clearFilters"
    >
      <template #controls>
        <CollectionViewControls
          v-model:group-by="groupBy"
          v-model:layout="layout"
          v-model:country="selectedCountry"
          v-model:period="selectedPeriod"
          v-model:classification="selectedClassification"
          v-model:era="selectedEra"
          v-model:theme="selectedTheme"
          v-model:presentation="selectedPresentation"
          v-model:rarity="selectedRarity"
          v-model:trade="selectedTrade"
          :country-options="countryOptions"
          :period-options="periodOptions"
          :era-options="eraOptions"
          :theme-options="themeOptions"
          :extinct-countries="summary?.extinctCountries ?? 0"
          :classifications="summary?.classifications ?? []"
          :show-layout="false"
          :filling-countries="fillingCountries"
          stacked
        />
        <button type="button" class="btn btn-secondary btn-sm w-full justify-center" @click="showExport = true">
          <FileSpreadsheet :size="14" aria-hidden="true" /> {{ t('collection.export.button') }}
        </button>
      </template>
    </MobileCollectionHeader>

    <!-- On a wider screen the search and filters stand in a column beside the coins. -->
    <div :class="isMobile ? '' : 'grid grid-cols-[15rem_minmax(0,1fr)] items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]'" data-testid="gallery-layout">
      <DesktopCollectionHeader
        v-if="!isMobile"
        v-model:search="search"
        v-model:selected-denomination="selectedDenomination"
        v-model:selected-set="selectedSet"
        v-model:sort-key="sortKey"
        v-model:grid-side="gridSide"
        v-model:layout="layout"
        :user-sets="userSets"
        :denomination-options="denominationOptions"
        :active-filters="activeFilterCount"
        @clear="clearFilters"
      >
        <template #main>
          <CollectionViewControls
            v-model:group-by="groupBy"
            v-model:layout="layout"
            v-model:country="selectedCountry"
            v-model:presentation="selectedPresentation"
            v-model:rarity="selectedRarity"
            :country-options="countryOptions"
            :extinct-countries="summary?.extinctCountries ?? 0"
            :filling-countries="fillingCountries"
            :show-layout="false"
            only="main"
          />
        </template>
        <template #more>
          <CollectionViewControls
            v-model:group-by="groupBy"
            v-model:layout="layout"
            v-model:country="selectedCountry"
            v-model:period="selectedPeriod"
            v-model:classification="selectedClassification"
            v-model:era="selectedEra"
            v-model:theme="selectedTheme"
            v-model:presentation="selectedPresentation"
            v-model:rarity="selectedRarity"
            v-model:trade="selectedTrade"
            :country-options="countryOptions"
            :period-options="periodOptions"
            :era-options="eraOptions"
            :theme-options="themeOptions"
            :classifications="summary?.classifications ?? []"
            :show-layout="false"
            only="more"
          />
        </template>
      </DesktopCollectionHeader>

      <div class="min-w-0">
        <!-- Needs Attention Queue (when filter is active) -->
        <div v-if="showNeedsAttention && !selectMode" class="mb-6">
          <NeedsAttentionQueue
            :coins="store.coinHealthList"
            :loading="store.healthLoading"
            :total="healthTotal"
            :page="healthPage"
            :limit="healthLimit"
            @quick-action="handleHealthQuickAction"
            @page-change="handleHealthPageChange"
          />
        </div>

        <!-- Filters the Collection page's cards (or the trade list) turn on, shown above the coins. -->
        <div v-if="selectedCirculation || selectedCommemorative || selectedRepeated || selectedTrade || selectedUngraded" class="mb-3 flex flex-wrap items-center gap-2" data-testid="gallery-active-filters">
          <button
            v-if="selectedUngraded"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('collection.activeFilters.ungraded') })"
            data-testid="gallery-filter-ungraded"
            @click="selectedUngraded = false"
          >
            {{ t('collection.activeFilters.ungraded') }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="selectedRepeated"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('collection.activeFilters.repeated') })"
            data-testid="gallery-filter-repeated"
            @click="selectedRepeated = false"
          >
            {{ t('collection.activeFilters.repeated') }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="selectedTrade"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: t('collection.view.tradeOnly') })"
            data-testid="gallery-filter-trade"
            @click="selectedTrade = false"
          >
            {{ t('collection.view.tradeOnly') }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="selectedCirculation"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: circulationFilterLabel })"
            data-testid="gallery-filter-circulation"
            @click="selectedCirculation = ''"
          >
            {{ circulationFilterLabel }} <X :size="12" aria-hidden="true" />
          </button>
          <button
            v-if="selectedCommemorative"
            type="button"
            class="chip active inline-flex items-center gap-1"
            :aria-label="t('collection.activeFilters.remove', { filter: commemorativeFilterLabel })"
            data-testid="gallery-filter-commemorative"
            @click="selectedCommemorative = ''"
          >
            {{ commemorativeFilterLabel }} <X :size="12" aria-hidden="true" />
          </button>
        </div>

        <div ref="coinsAnchor" class="scroll-mt-28" aria-hidden="true"></div>
        <CollectionContent
          :loading="store.loading"
          :coins="store.coins"
          :select-mode="selectMode"
          :selected-coin-ids="selectedCoinIds"
          :selected-count="selectedCoinIds.size"
          :is-mobile="isMobile"
          :view-mode="viewMode"
          :grid-side="gridSide"
          :has-filters="hasFilters"
          :total="store.total"
          :page="page"
          :per-page="COINS_PER_PAGE"
          :group-by="groupBy"
          :layout="layout"
          :truncated="store.truncated"
          :selecting-search="selectingSearch"
          @select-all="selectAll"
          @select-search="selectSearch"
          @deselect-all="deselectAll"
          @toggle-coin-select="toggleCoinSelect"
          @page-change="handlePageChange"
        />

        <CollectionPagination
          v-if="groupBy === 'none'"
          :page="page"
          :total="store.total"
          :per-page="COINS_PER_PAGE"
          :view-mode="viewMode"
          @prev="page--"
          @next="page++"
        />

        <!-- Room after the last coins (and the floating button in the app). -->
        <div :class="isMobile ? 'h-32' : 'h-16'" aria-hidden="true" data-testid="collection-end-space"></div>
      </div>
    </div>

    <BulkActionBar
      :visible="selectMode && selectedCoinIds.size > 0"
      :selected-count="selectedCoinIds.size"
      @set="showSetPicker = true"
      @grade="bulkPicking = 'grade'"
      @theme="bulkPicking = 'theme'"
      @rarity="bulkPicking = 'rarity'"
      @presentation="bulkPicking = 'presentation'"
      @trade="bulkPicking = 'trade'"
      @delete="bulkDelete"
    />

    <BulkValuePickerModal
      :open="bulkPicking !== null"
      :title="bulkPickerTitle"
      :hint="bulkPickerHint"
      :options="bulkPickerOptions"
      :unset-label="bulkPickerUnset"
      @select="bulkSetValue"
      @close="bulkPicking = null"
    />

    <BulkSetPickerModal
      :open="showSetPicker"
      :sets="userSets"
      @select="bulkAddToSet"
      @close="showSetPicker = false"
    />

    <ExportDialog :open="showExport" kind="coin" :params="listParams()" :count="store.total" :filtered="hasFilters" @close="showExport = false" />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useCoinsStore } from '@/stores/coins'
import type { ImageType, HealthQuickAction } from '@/types'
import { bulkAction, getCoinIds, getCollectionSummary, newBulkUndoKey, type CollectionSummary } from '@/api/client'
import { usePullToRefresh } from '@/composables/usePullToRefresh'
import { useBulkSelect } from '@/composables/useBulkSelect'
import { useLayout } from '@/composables/useLayout'
import { useCollectionFilters } from '@/composables/useCollectionFilters'
import CollectionViewControls, { type CollectionLayout } from '@/components/collection/CollectionViewControls.vue'
import MobileCollectionHeader from '@/components/collection/MobileCollectionHeader.vue'
import DesktopCollectionHeader from '@/components/collection/DesktopCollectionHeader.vue'
import CollectionContent from '@/components/collection/CollectionContent.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import CollectionPagination from '@/components/CollectionPagination.vue'
import BulkActionBar from '@/components/BulkActionBar.vue'
import BulkSetPickerModal from '@/components/BulkSetPickerModal.vue'
import BulkValuePickerModal from '@/components/BulkValuePickerModal.vue'
import { bulkChangeQuestion, bulkTradeToast, useBulkValuePicker } from '@/composables/useBulkValuePicker'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { useBulkUndo } from '@/composables/useBulkUndo'
import NeedsAttentionQueue from '@/components/collection/NeedsAttentionQueue.vue'
import ExportDialog from '@/components/collection/ExportDialog.vue'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import { t } from '@/i18n'
import { CheckSquare, FileSpreadsheet, X } from 'lucide-vue-next'

const store = useCoinsStore()
const router = useRouter()

const {
  search, page, sortKey, selectedSet, userSets,
  selectedDenomination, denominationOptions,
  selectedCountry, selectedPeriod, selectedPresentation, selectedRarity, selectedCirculation, selectedCommemorative, selectedClassification, selectedRepeated, selectedTrade, selectedUngraded, selectedEra, selectedTheme, groupBy, countryOptions, periodOptions, eraOptions, themeOptions, fillingCountries,
  fetchUserSets, loadCoins, loadCountryOptions, loadEraOptions, loadThemeOptions, fillCountriesOnce, listParams, clearFilters,
} = useCollectionFilters()

// How many filters are on (not the search), shown on the phone's filter button;
// a button beside them turns them all off.
const activeFilterCount = computed(() => [
  selectedDenomination.value, selectedSet.value, selectedCountry.value, selectedPeriod.value, selectedPresentation.value,
  selectedRarity.value, selectedCirculation.value, selectedCommemorative.value, selectedClassification.value, selectedRepeated.value, selectedTrade.value, selectedUngraded.value, selectedEra.value, selectedTheme.value,
].filter(Boolean).length)
const hasFilters = computed(() => !!(search.value || selectedDenomination.value || selectedSet.value || selectedCountry.value || selectedPeriod.value || selectedPresentation.value || selectedRarity.value || selectedCirculation.value || selectedCommemorative.value || selectedClassification.value || selectedRepeated.value || selectedTrade.value || selectedUngraded.value || selectedEra.value || selectedTheme.value))
// The spreadsheet of the coins shown, or of the whole collection.
const showExport = ref(false)

// The coins' summary feeds the filters (extinct countries, Numista kinds);
// refreshed whenever the coin list reloads, so it never goes stale.
const summary = ref<CollectionSummary | null>(null)
let summaryTimer: ReturnType<typeof setTimeout> | undefined
async function loadSummary() {
  try {
    summary.value = (await getCollectionSummary('coin')).data
  } catch {
    // Keep the last numbers; the gallery itself still works.
  }
  // Countries and eras feed their filters; they change with the collection too.
  void loadCountryOptions()
  void loadEraOptions()
  void loadThemeOptions()
}

const coinsAnchor = ref<HTMLElement | null>(null)

const circulationFilterLabel = computed(() => (selectedCirculation.value === 'demonetized' ? t('collection.activeFilters.demonetized') : t('collection.activeFilters.current')))
const commemorativeFilterLabel = computed(() => (selectedCommemorative.value === 'false' ? t('collection.activeFilters.regular') : t('collection.activeFilters.commemorative')))
watch(() => store.coins, () => {
  clearTimeout(summaryTimer)
  summaryTimer = setTimeout(() => void loadSummary(), 300)
})
onUnmounted(() => clearTimeout(summaryTimer))

const LAYOUT_KEY = 'collection:layout'
function readLayout(): CollectionLayout {
  try {
    return localStorage.getItem(LAYOUT_KEY) === 'list' ? 'list' : 'grid'
  } catch {
    return 'grid'
  }
}
const layout = ref<CollectionLayout>(readLayout())
watch(layout, (value) => {
  try {
    localStorage.setItem(LAYOUT_KEY, value)
  } catch {
    // The choice still applies for this visit.
  }
})

const menuOpen = ref(false)
const COINS_PER_PAGE = 50

onMounted(() => {
  void loadSummary()
  fetchUserSets()
  if (groupBy.value === 'country') void fillCountriesOnce()
  // Reset bulkSelectActive on mount to prevent stale state from previous navigation
  bulkSelectActive.value = false
})

// Health queue state
const showNeedsAttention = computed(() => sortKey.value === 'needs_attention')
const healthPage = ref(1)
const healthLimit = ref(25)
const healthTotal = ref(0)

watch(showNeedsAttention, (show) => {
  if (show) {
    fetchHealthQueue()
  }
})

async function fetchHealthQueue() {
  try {
    const res = await store.fetchCoinHealthList('needs_attention', healthPage.value, healthLimit.value)
    healthTotal.value = res.pagination.total
  } catch (err) {
    console.error('Failed to fetch health queue:', err)
  }
}

function handleHealthPageChange(newPage: number) {
  healthPage.value = newPage
  fetchHealthQueue()
}

function handleHealthQuickAction(coinId: number, action: HealthQuickAction) {
  switch (action) {
    case 'edit_metadata':
      router.push(`/coins/${coinId}/edit`)
      break
    case 'upload_images':
      router.push(`/coins/${coinId}/edit?tab=images`)
      break
    case 'run_valuation':
      router.push(`/coins/${coinId}?action=valuation`)
      break
    case 'run_ai_analysis':
      router.push(`/coins/${coinId}?action=analysis`)
      break
  }
}

const savedView = localStorage.getItem('defaultView') as 'grid' | 'swipe' | null
const { isMobile } = useLayout()
// The grid by default (two coins a row on a phone); swipe when chosen on a phone.
const viewMode = ref<'grid' | 'swipe'>(isMobile.value && savedView === 'swipe' ? 'swipe' : 'grid')
const gridSide = ref<ImageType | null>(null)

const pullContainer = ref<HTMLElement | null>(null)
const { pullDistance, refreshing } = usePullToRefresh(pullContainer, async () => {
  await new Promise<void>((resolve) => {
    loadCoins()
    const unwatch = watch(() => store.loading, (loading) => {
      if (!loading) { unwatch(); resolve() }
    })
    if (!store.loading) { unwatch(); resolve() }
  })
})

loadCoins()

const selectMode = ref(false)
const selectedCoinIds = ref(new Set<number>())
const showSetPicker = ref(false)
const { bulkSelectActive } = useBulkSelect()

function toggleSelectMode() {
  selectMode.value = !selectMode.value
  bulkSelectActive.value = selectMode.value
  if (!selectMode.value) {
    selectedCoinIds.value = new Set()
    showSetPicker.value = false
  }
}

// Sync with global bulkSelectActive changes (e.g., from title bar)
watch(bulkSelectActive, (active) => {
  if (selectMode.value !== active) {
    selectMode.value = active
    if (!active) {
      selectedCoinIds.value = new Set()
      showSetPicker.value = false
    }
  }
})

function toggleCoinSelect(coinId: number) {
  const next = new Set(selectedCoinIds.value)
  if (next.has(coinId)) {
    next.delete(coinId)
  } else {
    next.add(coinId)
  }
  selectedCoinIds.value = next
}

function selectAll() {
  selectedCoinIds.value = new Set(store.coins.map(c => c.id))
}

// Every coin the search and the filters find, not only this page (the server
// gives at most 5000 ids; past that, the first ones, said in a toast).
const selectingSearch = ref(false)
async function selectSearch() {
  selectingSearch.value = true
  try {
    const { data } = await getCoinIds(listParams())
    selectedCoinIds.value = new Set(data.ids)
    if (data.total > data.ids.length) showToast(t('collection.selectSearchCapped', { count: data.ids.length }), 'info')
  } catch {
    showToast(t('collection.selectSearchFailed'), 'error')
  } finally {
    selectingSearch.value = false
  }
}

function deselectAll() {
  selectedCoinIds.value = new Set()
}

// Another search or filter shows other coins: those selected for the one
// before go, so an action never reaches coins out of sight. Another page
// keeps them, to select across pages.
watch([search, selectedDenomination, selectedSet, selectedCountry, selectedPeriod, selectedPresentation, selectedRarity, selectedCirculation, selectedCommemorative, selectedClassification, selectedRepeated, selectedTrade, selectedUngraded, selectedEra, selectedTheme], () => {
  if (selectedCoinIds.value.size) selectedCoinIds.value = new Set()
})

async function bulkDelete() {
  const count = selectedCoinIds.value.size
  if (!confirm(t('collection.bulk.confirmDelete', { count }))) return
  try {
    await bulkAction([...selectedCoinIds.value], 'delete')
    selectedCoinIds.value = new Set()
    selectMode.value = false
    bulkSelectActive.value = false
    loadCoins()
  } catch {
    alert(t('collection.bulk.deleteFailed'))
  }
}

async function bulkAddToSet(setId: number) {
  const name = userSets.value.find((set) => set.id === setId)?.name ?? ''
  const change = t('collection.bulk.changeSet', { name })
  if (!await confirmMany(change)) return
  try {
    const undoKey = newBulkUndoKey()
    const { affected, undoable } = await bulkAction([...selectedCoinIds.value], 'set', { setId, undoKey })
    showSetPicker.value = false
    selectedCoinIds.value = new Set()
    selectMode.value = false
    bulkSelectActive.value = false
    loadCoins()
    announceBulk(t('collection.bulk.changed', { count: affected, change }), undoable ? undoKey : undefined, loadCoins)
  } catch {
    alert(t('collection.bulk.applySetFailed'))
  }
}

const { showToast } = useToast()
const { showConfirm } = useDialog()
// Each change said in a toast, with «Anular» for a while.
const { announce: announceBulk } = useBulkUndo()

// One grade, theme, rarity or presentation for every coin selected, or
// whether they are offered to trade.
const {
  picking: bulkPicking,
  options: bulkPickerOptions,
  title: bulkPickerTitle,
  hint: bulkPickerHint,
  unsetLabel: bulkPickerUnset,
  describe: describeBulkValue,
} = useBulkValuePicker('coin', () => selectedCoinIds.value.size)

// Many coins changed at once are asked about first (it can be undone only
// from the toast that follows): true to go on.
async function confirmMany(change: string): Promise<boolean> {
  const question = bulkChangeQuestion('coin', selectedCoinIds.value.size, change)
  return !question || showConfirm(question, { confirmLabel: t('collection.bulk.confirmApply') })
}

async function bulkSetValue(value: string) {
  const action = bulkPicking.value
  if (!action) return
  const change = describeBulkValue(value)
  bulkPicking.value = null
  if (!await confirmMany(change)) return
  try {
    const count = selectedCoinIds.value.size
    const undoKey = newBulkUndoKey()
    const { affected, undoable } = await bulkAction([...selectedCoinIds.value], action, { value, undoKey })
    selectedCoinIds.value = new Set()
    selectMode.value = false
    bulkSelectActive.value = false
    loadCoins()
    const message = action === 'trade' ? bulkTradeToast('coin', value === 'true', count) : t('collection.bulk.changed', { count: affected, change })
    announceBulk(message, undoable ? undoKey : undefined, loadCoins)
  } catch {
    alert(t('collection.bulk.updateFailed'))
  }
}

function handlePageChange(newPage: number) {
  page.value = newPage
}

onUnmounted(() => {
  // Clean up module-level state when navigating away
  if (selectMode.value) {
    bulkSelectActive.value = false
  }
})
</script>
