<template>
  <section class="flex flex-col" :aria-label="t('collectionOverview.tabs')" data-testid="collection-overview-tabs">
    <p v-if="failed" class="text-body text-text-secondary" role="alert">{{ t('collectionOverview.failed') }}</p>

    <!-- The whole collection, its coins or its banknotes, one at a time. -->
    <AppTabs v-model="tab" class="mb-5" :tabs="tabItems" id-prefix="overview" :label="t('collectionOverview.tabs')" />

    <!-- Each tab starts with shortcuts to its parts (each marked with data-jump). -->
    <div v-show="tab === 'all'" id="overview-panel-all" ref="allPanel" class="flex flex-col gap-4" role="tabpanel" aria-labelledby="overview-tab-all">
      <StatsJumpLinks :parts="jumps.all" @jump="(part) => jumpTo('all', part)" />
      <OverviewKpis :summary="all" kind="all" />
      <StatsConservation id="overview-all" :by-grade="all?.byGrade" :total="all?.coins ?? 0" @grade-now="gradeNow('all')" />
      <!-- What the whole collection is made of: its decades, monetary systems, themes, periods, rulers… -->
      <StatsCompositionCharts v-if="allStats?.totalCoins" ref="allCharts" :stats="allStats" />
    </div>

    <div v-show="tab === 'coins'" id="overview-panel-coins" ref="coinsPanel" class="flex flex-col gap-4" role="tabpanel" aria-labelledby="overview-tab-coins">
      <StatsJumpLinks :parts="jumps.coins" @jump="(part) => jumpTo('coins', part)" />
      <OverviewKpis :summary="coins" kind="coin" extinct-link openable :wishlist="coinWishlist" @show-extinct="router.push('/stats/extinct')" @open-items="openGallery()" />
      <CollectionDistribution :summary="coins" @open="openGallery" />
      <CollectionHighlights :summary="coins" :title="t('collectionOverview.coins.highlights')" />
      <StatsConservation id="overview-coins" :by-grade="coins?.byGrade" :total="coins?.coins ?? 0" @grade-now="gradeNow('coins')" />
      <!-- Right after their condition, the coins' gold and silver, and their other materials. -->
      <StatsPreciousMetals v-if="coinStats" class="scroll-mt-24" data-jump="metals" :metals="coinStats.preciousMetals" :by-material="coinStats.byMaterial" />
      <!-- What the coins are made of: how much of each country's catalogue they fill and, beside it, how much
           of the euro coins (the €2 commemoratives and the circulation coins); their decades, periods, rulers… -->
      <StatsCompositionCharts v-if="coinStats?.totalCoins" ref="coinCharts" :stats="coinStats" kind="coin" :catalogue="catalogue?.countries">
        <template #beside-leaders>
          <StatsProgress class="min-w-0" :catalogue="catalogue" />
        </template>
      </StatsCompositionCharts>
    </div>

    <div v-show="tab === 'banknotes'" id="overview-panel-banknotes" ref="banknotesPanel" class="flex flex-col gap-4" role="tabpanel" aria-labelledby="overview-tab-banknotes">
      <StatsJumpLinks :parts="jumps.banknotes" @jump="(part) => jumpTo('banknotes', part)" />
      <OverviewKpis :summary="banknotes" kind="banknote" extinct-link openable @show-extinct="router.push({ path: '/stats/extinct', query: { kind: 'banknote' } })" @open-items="openBanknotes({})" />
      <template v-if="banknotes && banknotes.coins > 0">
        <CollectionDistribution kind="banknote" :summary="banknotes" @open="openBanknotes" />
        <CollectionHighlights :summary="banknotes" kind="banknote" :title="t('collectionOverview.banknotes.highlights')" />
        <StatsConservation id="overview-banknotes" :by-grade="banknotes.byGrade" :total="banknotes.coins" @grade-now="gradeNow('banknotes')" />
        <!-- What the banknotes are made of: their decades (under their condition), periods, rulers… (each opens them in their gallery). -->
        <StatsCompositionCharts v-if="banknoteStats?.totalCoins" ref="banknoteCharts" :stats="banknoteStats" kind="banknote" />
      </template>
      <p v-else-if="banknotes" class="m-0 text-body text-text-secondary" data-testid="overview-no-banknotes">
        {{ t('banknotes.empty.title') }}.
        <router-link to="/banknotes/add" class="text-gold underline">{{ t('banknotes.add') }}</router-link>
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
// The collection at a glance, in three tabs: the whole collection, its coins
// and its banknotes. Each has three headline numbers (how many pieces and how
// many different ones, what they are worth against their face value, how
// many countries; the coins' and the banknotes' count opens their whole
// gallery); then the coins by kind of coin and the banknotes by
// circulation, whose parts open the coin gallery or the banknotes filtered,
// their highlights (those held more than once are on the wishlist's page)
// and their condition (in each tab, the whole collection's too); in the
// whole collection's tab, what it is made of (its decades, monetary
// systems, themes, periods, rulers…); on the coins' tab, right after their
// condition their gold, silver and other materials, then what they are made
// of (first how much of each country's catalogue they fill and, beside it,
// how much of the euro coins the collection has); on the banknotes', what
// they are made of (their decades first, under their condition). Each tab starts
// with shortcuts to the parts further down (not to those just under them). The tab
// chosen is kept for the next visit. At the top of the statistics.
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getCoinCatalogueCountries, getCoins, getCollectionSummary, getStats, type CatalogueCountry, type CatalogueYear, type CollectionSummary } from '@/api/client'
import AppTabs from '@/components/AppTabs.vue'
import CollectionDistribution, { type DistributionFilter } from '@/components/collection/CollectionDistribution.vue'
import CollectionHighlights from '@/components/collection/CollectionHighlights.vue'
import OverviewKpis from '@/components/collection/OverviewKpis.vue'
import StatsCompositionCharts from '@/components/stats/StatsCompositionCharts.vue'
import StatsConservation from '@/components/stats/StatsConservation.vue'
import StatsJumpLinks from '@/components/stats/StatsJumpLinks.vue'
import StatsPreciousMetals from '@/components/stats/StatsPreciousMetals.vue'
import StatsProgress from '@/components/stats/StatsProgress.vue'
import { useOpenGallery } from '@/composables/useOpenGallery'
import { t } from '@/i18n'
import { isJumpPart, type JumpPart } from '@/utils/statsJumps'
import type { StatsResponse } from '@/types'

const router = useRouter()

const all = ref<CollectionSummary | null>(null)
const coins = ref<CollectionSummary | null>(null)
const banknotes = ref<CollectionSummary | null>(null)
/** The coins on the wishlist (the banknotes' are not counted). */
const coinWishlist = ref<number | null>(null)
/** The statistics of the whole collection, of its coins (with their gold, silver and other materials) and of its banknotes, for what they are made of. */
const allStats = ref<StatsResponse | null>(null)
const allCharts = ref<InstanceType<typeof StatsCompositionCharts>>()
const coinStats = ref<StatsResponse | null>(null)
const coinCharts = ref<InstanceType<typeof StatsCompositionCharts>>()
const banknoteStats = ref<StatsResponse | null>(null)
const banknoteCharts = ref<InstanceType<typeof StatsCompositionCharts>>()
/** The catalogue's countries and years, for the coins' progress (without it, the progress stays out). */
const catalogue = ref<{ countries: CatalogueCountry[]; commemorativeYears?: CatalogueYear[]; circulation?: { country: string; years: CatalogueYear[] }[] } | null>(null)
const failed = ref(false)

type OverviewTab = 'all' | 'coins' | 'banknotes'
const TAB_KEY = 'overview:tab'

// The tab chosen last time, when the browser kept it.
function savedTab(): OverviewTab {
  try {
    const saved = localStorage.getItem(TAB_KEY)
    return saved === 'coins' || saved === 'banknotes' ? saved : 'all'
  } catch {
    return 'all'
  }
}

const tab = ref<OverviewTab>(savedTab())
watch(tab, (value) => {
  try {
    localStorage.setItem(TAB_KEY, value)
  } catch {
    // A private window, or storage turned off: the tab is not kept.
  }
})

const tabItems = computed(() => [
  { id: 'all' as const, label: t('collectionOverview.all.title') },
  { id: 'coins' as const, label: t('collectionOverview.coins.title') },
  { id: 'banknotes' as const, label: t('collectionOverview.banknotes.title') },
])

// A part of a coin card opens the gallery with only its filter on.
const openGallery = useOpenGallery()
// A part of the banknotes' card opens those still legal tender, or no longer.
function openBanknotes(filter: DistributionFilter) {
  void router.push({ name: 'banknotes', query: filter.circulation ? { circulation: filter.circulation } : {} })
}

// The pieces without a grade, shown to grade them: the coins in the coin
// gallery, the banknotes in theirs; of the whole collection, the coins while
// any has none, else the banknotes.
function ungradedOf(summary: CollectionSummary | null): number {
  return summary ? summary.coins - (summary.byGrade ?? []).reduce((sum, entry) => sum + entry.count, 0) : 0
}
function gradeNow(of: OverviewTab) {
  if (of === 'coins' || (of === 'all' && (ungradedOf(coins.value) > 0 || ungradedOf(banknotes.value) === 0))) {
    openGallery({ ungraded: true })
  } else {
    void router.push({ name: 'banknotes', query: { ungraded: 'true' } })
  }
}

// The parts of each tab, in their order, for its shortcuts: those shown
// mark themselves (data-jump="decades").
const TABS = ['all', 'coins', 'banknotes'] as const
const allPanel = ref<HTMLElement>()
const coinsPanel = ref<HTMLElement>()
const banknotesPanel = ref<HTMLElement>()
const panels = { all: allPanel, coins: coinsPanel, banknotes: banknotesPanel }
const jumps = ref<Record<OverviewTab, JumpPart[]>>({ all: [], coins: [], banknotes: [] })
function readJumps() {
  for (const of of TABS) {
    const parts = [...(panels[of].value?.querySelectorAll<HTMLElement>('[data-jump]') ?? [])].map((element) => element.dataset.jump)
    jumps.value[of] = [...new Set(parts.filter(isJumpPart))]
  }
}
function jumpTo(of: OverviewTab, part: JumpPart) {
  panels[of].value?.querySelector(`[data-jump="${part}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// Loads the three summaries again (the statistics' pull to refresh).
async function load() {
  const [allResult, coinResult, banknoteResult, wishlistResult, catalogueResult, allStatsResult, coinStatsResult, banknoteStatsResult] = await Promise.allSettled([
    getCollectionSummary(),
    getCollectionSummary('coin'),
    getCollectionSummary('banknote'),
    getCoins({ kind: 'coin', wishlist: 'true', page: 1, limit: 1 }),
    getCoinCatalogueCountries(),
    getStats(),
    getStats('coin'),
    getStats('banknote'),
  ])
  if (allResult.status === 'fulfilled') all.value = allResult.value.data
  if (coinResult.status === 'fulfilled') coins.value = coinResult.value.data
  if (banknoteResult.status === 'fulfilled') banknotes.value = banknoteResult.value.data
  if (wishlistResult.status === 'fulfilled') coinWishlist.value = wishlistResult.value.data.total
  if (catalogueResult.status === 'fulfilled') catalogue.value = catalogueResult.value.data
  if (allStatsResult.status === 'fulfilled') allStats.value = allStatsResult.value.data
  if (coinStatsResult.status === 'fulfilled') coinStats.value = coinStatsResult.value.data
  if (banknoteStatsResult.status === 'fulfilled') banknoteStats.value = banknoteStatsResult.value.data
  // The shortcuts to the parts now shown.
  await nextTick()
  readJumps()
  // The heat maps too, once shown (a pull to refresh).
  await Promise.all([allCharts, coinCharts, banknoteCharts].map((charts) => charts.value?.fetchDistribution()))
  failed.value = [allResult, coinResult, banknoteResult].some((result) => result.status === 'rejected')
}

onMounted(load)
defineExpose({ load })
</script>
