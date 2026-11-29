<template>
  <PullToRefresh :on-refresh="load">
    <div class="container flex flex-col gap-6">
      <DesktopPageContext :title="t('extinct.title')">
        <header class="page-header mb-0">
          <div>
            <p class="section-label">{{ t('stats.insights') }}</p>
            <h1>{{ t('extinct.title') }}</h1>
            <p class="mt-[0.35rem] text-base text-text-secondary">{{ t('extinct.intro') }}</p>
          </div>
        </header>
        <template #desktop>
          <p class="text-base text-text-secondary">{{ t('extinct.intro') }}</p>
        </template>
      </DesktopPageContext>

      <!-- The coins' countries, or the banknotes'. -->
      <AppTabs :model-value="kind" :tabs="tabItems" id-prefix="extinct" :label="t('extinct.kinds')" @update:model-value="choose" />

      <div :id="`extinct-panel-${kind}`" class="flex flex-col gap-6" role="tabpanel" :aria-labelledby="`extinct-tab-${kind}`">
        <div v-if="loading && !report" class="loading-overlay">
          <div class="spinner"></div>
        </div>

        <div v-else-if="failed && !report" class="card flex flex-wrap items-center justify-between gap-3" role="alert" data-testid="extinct-failed">
          <span class="text-body text-text-secondary">{{ t('extinct.failed') }}</span>
          <button type="button" class="btn-secondary" @click="load">{{ t('common.retry') }}</button>
        </div>

        <template v-else-if="report">
          <!-- How many the collection has, of all and of each group: a group's card shows only its countries, the total's every one. -->
          <section class="grid grid-cols-2 gap-3 lg:grid-cols-4" :aria-label="t('extinct.summaryLabel')">
            <button
              type="button"
              class="col-span-2 flex flex-col gap-2 rounded-md border bg-card p-4 text-left shadow-card transition-colors focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2 lg:col-span-1"
              :class="groupFilter === '' ? 'border-gold' : 'border-border-subtle hover:border-border-accent'"
              :aria-pressed="groupFilter === ''"
              :title="t('extinct.allGroups')"
              data-testid="extinct-total"
              @click="groupFilter = ''"
            >
              <span class="text-label font-semibold uppercase tracking-[0.08em] text-text-muted">{{ t('extinct.summaryLabel') }}</span>
              <span class="flex flex-wrap items-baseline justify-between gap-2">
                <span class="text-base text-text-primary"><strong class="text-2xl font-bold">{{ formatNumber(report.owned) }}</strong> / {{ formatNumber(report.total) }}</span>
                <span class="text-2xl font-bold text-gold" data-testid="extinct-percent">{{ formatShare(share(report.owned, report.total)) }}</span>
              </span>
              <ProgressBar :owned="report.owned" :total="report.total" :label="t('extinct.summaryLabel')" />
              <span class="text-chip text-text-muted">{{ t('extinct.missing', { count: report.total - report.owned }) }}</span>
            </button>
            <button
              v-for="group in report.groups"
              :key="group.group"
              type="button"
              class="flex flex-col gap-2 rounded-md border bg-card p-4 text-left shadow-card transition-colors focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
              :class="groupFilter === group.group ? 'border-gold' : 'border-border-subtle hover:border-border-accent'"
              :aria-pressed="groupFilter === group.group"
              :title="t('extinct.groupFilter', { group: t(`extinct.groups.${group.group}`) })"
              :data-testid="`extinct-group-${group.group}`"
              @click="groupFilter = groupFilter === group.group ? '' : group.group"
            >
              <span class="text-label font-semibold uppercase tracking-[0.08em] text-text-muted">{{ t(`extinct.groups.${group.group}`) }}</span>
              <span class="flex flex-wrap items-baseline justify-between gap-2">
                <span class="text-base text-text-primary"><strong class="text-xl font-bold">{{ formatNumber(group.owned) }}</strong> / {{ formatNumber(group.total) }}</span>
                <span class="text-lg font-bold text-gold">{{ formatShare(share(group.owned, group.total)) }}</span>
              </span>
              <ProgressBar :owned="group.owned" :total="group.total" :label="t(`extinct.groups.${group.group}`)" />
            </button>
          </section>

          <div class="flex flex-wrap items-center gap-2">
            <button
              v-for="option in SHOW"
              :key="option"
              type="button"
              class="chip border"
              :class="option === show ? '!border-gold !bg-gold !font-semibold !text-surface' : '!text-text-primary'"
              :aria-pressed="option === show"
              :data-testid="`extinct-show-${option}`"
              @click="show = option"
            >
              {{ t(`extinct.show.${option}`) }} · {{ formatNumber(countOf(option)) }}
            </button>
            <input
              v-model="search"
              type="search"
              class="form-input !w-full sm:!w-64 sm:ml-auto"
              :placeholder="t('extinct.search')"
              :aria-label="t('extinct.search')"
              data-testid="extinct-search"
            />
          </div>

          <p v-if="!sections.length" class="text-body text-text-secondary" data-testid="extinct-nothing">{{ t('extinct.nothing') }}</p>
          <section v-for="section in sections" :key="section.group" :aria-labelledby="`extinct-section-${section.group}`" data-testid="extinct-section">
            <h2 :id="`extinct-section-${section.group}`" class="mb-2 mt-0 text-base font-medium text-text-secondary">
              {{ t(`extinct.groups.${section.group}`) }}
              <span class="text-chip text-text-muted">· {{ t('sets.catalogue.progress', { owned: section.owned, total: section.total }) }}</span>
            </h2>
            <ul class="m-0 grid list-none gap-2 p-0 sm:grid-cols-2 xl:grid-cols-3">
              <li
                v-for="country in section.countries"
                :key="country.key"
                class="flex min-w-0 items-center gap-3 rounded-md p-3"
                :class="country.coins ? 'border border-border-subtle bg-card' : 'border-2 border-dashed border-border-subtle'"
                data-testid="extinct-country"
                :data-owned="country.coins > 0"
              >
                <span class="flex h-8 w-10 shrink-0 items-center justify-center text-2xl" aria-hidden="true" data-testid="extinct-flag">
                  <CountryFlag v-if="country.flag && hasCountryFlag(country.flag)" :country="country.flag" />
                  <Landmark v-else :size="20" class="text-text-muted" />
                </span>
                <span class="flex min-w-0 flex-1 flex-col">
                  <span class="truncate text-body font-medium" :class="country.coins ? 'text-text-primary' : 'text-text-secondary'" :title="countryName(country)" data-testid="extinct-name">{{ countryName(country) }}</span>
                  <span class="truncate text-chip text-text-muted" :title="todayNames(country)">
                    <span class="text-gold">{{ extinctYears(country.from, country.to) }}</span>
                    <span v-if="country.today.length"> · <span data-testid="extinct-today">{{ t('extinct.today', { countries: todayFlags(country) }) }}</span></span>
                  </span>
                </span>
                <button
                  v-if="country.coins"
                  type="button"
                  class="shrink-0 rounded-full bg-gain px-2 py-[0.1rem] text-chip font-semibold text-surface focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
                  :title="t(kind === 'banknote' ? 'extinct.openBanknotes' : 'extinct.openCoins', { country: countryName(country) })"
                  data-testid="extinct-coins"
                  @click="openItems(country)"
                >
                  {{ t(kind === 'banknote' ? 'extinct.banknotes' : 'extinct.coins', { count: country.coins }) }}
                </button>
                <span v-else-if="country.wishlist" class="shrink-0 rounded-full border border-border-subtle bg-card px-2 py-[0.1rem] text-chip font-semibold text-text-secondary" data-testid="extinct-wishlist">{{ t('extinct.onWishlist') }}</span>
                <span v-else class="shrink-0 text-chip text-text-muted" data-testid="extinct-missing">{{ t('extinct.notOwned') }}</span>
              </li>
            </ul>
          </section>
        </template>
      </div>
    </div>
  </PullToRefresh>
</template>

<script setup lang="ts">
// The countries that no longer exist: how many of them the collection has, in
// all and in each group (the 20th century's, the empires and older states,
// the colonies), and each country with the years it existed, the countries
// it is part of today, and its coins (which open in the gallery), or whether
// one is on the wishlist. Of the coins, or in a tab of their own of the
// banknotes ("?kind=banknote", which open in the banknotes' gallery). A
// colony with today's country's name counts by its coins' years, as the
// server decides.
import { computed, defineComponent, h, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Landmark } from 'lucide-vue-next'
import { getExtinctCountries, type ExtinctCountriesReport, type ExtinctCountryCount } from '@/api/client'
import AppTabs from '@/components/AppTabs.vue'
import CountryFlag from '@/components/CountryFlag.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import PullToRefresh from '@/components/PullToRefresh.vue'
import { useBackFallback } from '@/composables/useBackNavigation'
import { useOpenGallery } from '@/composables/useOpenGallery'
import { intlLocale, t } from '@/i18n'
import type { CoinKind, ExtinctGroup } from '@/types'
import { releaseCountryName } from '@/utils/coinReleases'
import { flagOfCode, hasCountryFlag } from '@/utils/countryFlags'
import { extinctCountryFilter } from '@/utils/countryFilter'
import { formatNumber, formatShare } from '@/utils/numberFormat'
import { foldCountryName } from '@/utils/worldCountries'
import { extinctCountryName, extinctYears } from '@/utils/setAlbum'

const SHOW = ['all', 'owned', 'missing'] as const

// A thin bar of how much of a total is had.
const ProgressBar = defineComponent({
  props: { owned: { type: Number, required: true }, total: { type: Number, required: true }, label: { type: String, required: true } },
  setup(props) {
    return () => {
      const percent = props.total ? Math.round((props.owned / props.total) * 100) : 0
      return h('div', { class: 'h-2 overflow-hidden rounded-full bg-input', role: 'progressbar', 'aria-valuenow': percent, 'aria-valuemin': 0, 'aria-valuemax': 100, 'aria-label': props.label }, [
        h('div', { class: 'h-full rounded-full bg-gold transition-[width] duration-300', style: { width: `${percent}%` } }),
      ])
    }
  },
})

// The top bar's arrow: back to the statistics when opened otherwise than from a page.
useBackFallback('/stats', () => t('stats.backToStats'))
const openGallery = useOpenGallery()
const route = useRoute()
const router = useRouter()

// The coins' countries, or the banknotes': kept in the address.
const kind = ref<CoinKind>(route.query.kind === 'banknote' ? 'banknote' : 'coin')
const tabItems = computed(() => [
  { id: 'coin' as const, label: t('collectionOverview.coins.title') },
  { id: 'banknote' as const, label: t('collectionOverview.banknotes.title') },
])
// Each tab's countries, read once.
const reports = ref<Partial<Record<CoinKind, ExtinctCountriesReport>>>({})
const report = computed(() => reports.value[kind.value] ?? null)
const loading = ref(false)
const failed = ref(false)
const show = ref<(typeof SHOW)[number]>('all')
const groupFilter = ref<ExtinctGroup | ''>('')
const search = ref('')

async function load() {
  const wanted = kind.value
  loading.value = true
  failed.value = false
  try {
    const answer = (await getExtinctCountries(wanted)).data
    reports.value = { ...reports.value, [wanted]: answer }
  } catch {
    if (wanted === kind.value) failed.value = true
  } finally {
    if (wanted === kind.value) loading.value = false
  }
}

function choose(next: CoinKind) {
  if (next === kind.value) return
  kind.value = next
  failed.value = false
  void router.replace({ query: { ...route.query, kind: next === 'banknote' ? 'banknote' : undefined } })
  if (!reports.value[next]) void load()
}

// A country's coins open in the coin gallery; its banknotes in theirs.
function openItems(country: ExtinctCountryCount) {
  if (kind.value === 'banknote') void router.push({ name: 'banknotes', query: { extinct: country.key } })
  else openGallery({ country: extinctCountryFilter(country.key) })
}

function share(owned: number, total: number): number {
  return total ? owned / total : 0
}

function countryName(country: ExtinctCountryCount): string {
  return extinctCountryName(country.key)
}

function todayFlags(country: ExtinctCountryCount): string {
  return country.today.map((code) => flagOfCode(code) || code).join(' ')
}

function todayNames(country: ExtinctCountryCount): string {
  return country.today.length ? t('extinct.today', { countries: country.today.map(releaseCountryName).join(', ') }) : ''
}

// What the group, the search and "had or not" leave of the countries.
const matching = computed(() => {
  const wanted = foldCountryName(search.value)
  return (report.value?.countries ?? []).filter((country) => (!groupFilter.value || country.group === groupFilter.value)
    && (!wanted || foldCountryName(countryName(country)).includes(wanted)))
})

function countOf(option: (typeof SHOW)[number]): number {
  return matching.value.filter((country) => option === 'all' || (option === 'owned') === country.coins > 0).length
}

// The groups in the server's order, each with its countries by name.
const sections = computed(() => {
  const collator = new Intl.Collator(intlLocale())
  const shown = matching.value.filter((country) => show.value === 'all' || (show.value === 'owned') === country.coins > 0)
  return (report.value?.groups ?? []).flatMap((group) => {
    const countries = shown.filter((country) => country.group === group.group)
      .sort((a, b) => collator.compare(countryName(a), countryName(b)))
    return countries.length ? [{ group: group.group, owned: group.owned, total: group.total, countries }] : []
  })
})

onMounted(load)
</script>
