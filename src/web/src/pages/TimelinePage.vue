<template>
  <PullToRefresh :on-refresh="loadCoins">
    <div class="container">
      <DesktopPageContext :title="t('timeline.title')">
        <!-- The menus go below the title when both do not fit beside it. -->
        <div class="page-header !flex-wrap">
          <h1 class="flex items-center gap-2 text-lg text-heading sm:text-xl">
            <Clock :size="24" />
            {{ t('timeline.title') }}
          </h1>
          <div class="flex gap-2 max-sm:w-full sm:ms-auto sm:justify-end">
            <select v-model="kind" class="form-input form-select min-w-[11rem] max-sm:min-w-0 max-sm:flex-1 sm:w-auto" data-testid="timeline-kind">
              <option value="coin">{{ t('timeline.allCoins') }}</option>
              <option value="banknote">{{ t('timeline.allBanknotes') }}</option>
            </select>
            <select v-model="year" class="form-input form-select min-w-[11rem] max-sm:min-w-0 max-sm:flex-1 sm:w-auto" :aria-label="t('timeline.year')" data-testid="timeline-year">
              <option value="">{{ t('timeline.allYears') }}</option>
              <option v-for="entry in years" :key="entry.year" :value="String(entry.year)">{{ entry.year }} ({{ entry.count }})</option>
            </select>
          </div>
        </div>
        <template #desktop>
          <div class="mb-6 flex justify-end gap-2">
            <select v-model="kind" class="form-input form-select !w-auto min-w-[11rem]" data-testid="timeline-kind">
              <option value="coin">{{ t('timeline.allCoins') }}</option>
              <option value="banknote">{{ t('timeline.allBanknotes') }}</option>
            </select>
            <select v-model="year" class="form-input form-select !w-auto min-w-[11rem]" :aria-label="t('timeline.year')" data-testid="timeline-year">
              <option value="">{{ t('timeline.allYears') }}</option>
              <option v-for="entry in years" :key="entry.year" :value="String(entry.year)">{{ entry.year }} ({{ entry.count }})</option>
            </select>
          </div>
        </template>
      </DesktopPageContext>

      <div v-if="loading" class="loading-overlay">
        <div class="spinner" />
        <p>{{ t('timeline.loading') }}</p>
      </div>

      <div v-else-if="timelineGroups.length === 0" class="empty-state">
        <Clock :size="48" />
        <h3>{{ t('timeline.empty.title') }}</h3>
        <p>{{ kind === 'banknote' ? t('timeline.empty.bodyBanknotes') : t('timeline.empty.body') }}</p>
      </div>

      <div v-else>
        <div class="mb-8 flex flex-wrap justify-around gap-4 rounded-md border border-border-subtle bg-card p-4 shadow-[var(--shadow-card)]">
          <div class="flex flex-col items-center gap-1">
            <span class="font-display text-lg font-bold text-gold">{{ totalCoins }}</span>
            <span class="section-label">{{ kind === 'banknote' ? t('timeline.banknotes') : t('timeline.coins') }}</span>
          </div>
          <div class="flex flex-col items-center gap-1">
            <span class="font-display text-lg font-bold text-gold">{{ yearSpan }}</span>
            <span class="section-label">{{ t('timeline.yearSpan') }}</span>
          </div>
          <div class="flex flex-col items-center gap-1">
            <span class="font-display text-lg font-bold text-gold">{{ formatCurrency(totalInvested) }}</span>
            <span class="section-label">{{ t('timeline.invested') }}</span>
          </div>
          <div class="flex flex-col items-center gap-1">
            <span class="font-display text-lg font-bold text-gold">{{ formatCurrency(totalValue) }}</span>
            <span class="section-label">{{ t('coinFields.currentValue') }}</span>
          </div>
        </div>

        <div class="relative max-w-full overflow-x-hidden pl-8 max-sm:pl-5">
          <div class="absolute left-[0.55rem] top-0 bottom-0 w-px bg-border-subtle" />
          <div v-for="group in timelineGroups" :key="group.label" class="relative mb-8 last:mb-0">
            <div class="relative mb-3 flex items-center gap-3">
              <div class="absolute -left-6 z-10 h-3 w-3 rounded-full border-2 border-surface bg-gold shadow-[0_0_0_2px_var(--accent-gold-dim)] max-sm:-left-[0.95rem] max-sm:h-2.5 max-sm:w-2.5" />
              <div class="font-display text-base font-semibold text-text-primary max-sm:text-base">{{ group.label }}</div>
              <div class="rounded-full bg-surface-secondary px-2 py-0.5 text-sm text-text-muted">
                {{ kind === 'banknote' ? t('timeline.banknoteCount', { count: group.coins.length }) : t('common.coinCount', { count: group.coins.length }) }}
              </div>
            </div>
            <div class="grid grid-cols-1 gap-3 sm:[grid-template-columns:repeat(auto-fill,minmax(280px,1fr))]">
              <router-link
                v-for="coin in group.coins"
                :key="coin.id"
                :to="`/coin/${coin.id}`"
                class="flex min-w-0 cursor-pointer gap-3 overflow-hidden rounded-md border border-border-subtle bg-card p-3 text-inherit no-underline transition-all hover:-translate-y-px hover:bg-card-hover hover:border-border-accent"
              >
                <AuthenticatedImage
                  v-if="getPrimaryImage(coin)"
                  :media-path="getPrimaryImage(coin)"
                  :alt="coin.name"
                  class="h-12 w-12 shrink-0 rounded-sm border border-border-subtle object-cover sm:h-16 sm:w-16"
                />
                <div v-else class="flex h-12 w-12 shrink-0 items-center justify-center rounded-sm border border-border-subtle bg-surface-secondary text-text-muted sm:h-16 sm:w-16">
                  <ImageIcon :size="24" />
                </div>
                <div class="min-w-0 flex flex-1 flex-col gap-1">
                  <span class="truncate text-base font-semibold text-text-primary">{{ coin.name }}</span>
                  <span class="flex min-w-0 gap-2 text-sm">
                    <span v-if="coin.theme" class="font-medium" :style="{ color: colorForLabel(coin.theme) }">{{ themeLabel(coin.theme) }}</span>
                    <span v-if="coin.ruler" class="truncate text-text-secondary">{{ coin.ruler }}</span>
                  </span>
                  <span v-if="coin.purchaseDate" class="text-sm text-text-muted">{{ formatDate(coin.purchaseDate) }}</span>
                  <div class="mt-0.5 flex items-center gap-2">
                    <span v-if="coin.purchasePrice" class="text-chip font-semibold text-gold">
                      {{ formatCurrency(coin.purchasePrice) }}
                    </span>
                    <span v-if="coin.grade" class="rounded-full bg-surface-secondary px-2 py-0.5 text-sm font-medium text-gold">
                      {{ coin.grade }}
                    </span>
                  </div>
                </div>
              </router-link>
            </div>
          </div>
        </div>
      </div>
    </div>
  </PullToRefresh>
</template>

<script setup lang="ts">
import { formatCurrency } from '@/utils/format'
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Clock, Image as ImageIcon } from 'lucide-vue-next'
import { t, intlLocale } from '@/i18n'
import { themeLabel } from '@/i18n/coinVocabulary'
import { colorForLabel } from '@/utils/categoryColor'
import { getCoins } from '@/api/client'
import type { Coin, CoinKind } from '@/types'
import PullToRefresh from '@/components/PullToRefresh.vue'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const allCoins = ref<Coin[]>([])
// The timeline shows the coins or the banknotes, never both at once, of
// every year or of one year of purchase ('' for all). Both are kept in the
// address (?kind=banknote&year=2025), so that coming back from an item finds
// the timeline as it was.
const kind = ref<CoinKind>(route.query.kind === 'banknote' ? 'banknote' : 'coin')
const year = ref(typeof route.query.year === 'string' && /^\d{4}$/.test(route.query.year) ? route.query.year : '')

watch([kind, year], ([kindValue, yearValue]) => {
  const query = { ...route.query }
  if (kindValue === 'banknote') query.kind = kindValue
  else delete query.kind
  if (yearValue) query.year = yearValue
  else delete query.year
  if (query.kind === route.query.kind && query.year === route.query.year) return
  void router.replace({ query })
})

function getPrimaryImage(coin: Coin): string | null {
  if (!coin.images || coin.images.length === 0) return null
  const primary = coin.images.find(i => i.isPrimary)
  const img = primary ?? coin.images[0]
  return img ? img.filePath : null
}

function formatDate(dateStr: string): string {
  const d = new Date(dateStr)
  return d.toLocaleDateString(intlLocale(), { month: 'short', day: 'numeric', year: 'numeric' })
}

function formatMonthYear(dateStr: string): string {
  const d = new Date(dateStr)
  return d.toLocaleDateString(intlLocale(), { month: 'long', year: 'numeric' })
}

function monthYearKey(dateStr: string): string {
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

function purchaseYear(coin: Coin): number {
  return new Date(coin.purchaseDate!).getFullYear()
}

// The coins or the banknotes with a purchase date, newest first.
const kindCoins = computed(() => {
  const coins = allCoins.value.filter(c => !c.isWishlist && c.purchaseDate && (c.kind ?? 'coin') === kind.value)
  return coins.sort((a, b) => {
    const da = new Date(b.purchaseDate!).getTime()
    const db = new Date(a.purchaseDate!).getTime()
    return da - db
  })
})

// The years they were bought in, newest first, with how many each.
const years = computed(() => {
  const counts = new Map<number, number>()
  for (const coin of kindCoins.value) counts.set(purchaseYear(coin), (counts.get(purchaseYear(coin)) ?? 0) + 1)
  return [...counts.entries()].sort(([a], [b]) => b - a).map(([value, count]) => ({ year: value, count }))
})

// A year none was bought in (of the other kind, or in an old address): every year.
watch([years, loading], () => {
  if (!loading.value && year.value && !years.value.some((entry) => String(entry.year) === year.value)) year.value = ''
})

const filteredCoins = computed(() => (year.value ? kindCoins.value.filter((coin) => String(purchaseYear(coin)) === year.value) : kindCoins.value))

const timelineGroups = computed(() => {
  const groups: { label: string; key: string; coins: Coin[] }[] = []
  const map = new Map<string, Coin[]>()

  for (const coin of filteredCoins.value) {
    const key = monthYearKey(coin.purchaseDate!)
    if (!map.has(key)) map.set(key, [])
    map.get(key)!.push(coin)
  }

  for (const [key, coins] of map) {
    groups.push({
      key,
      label: formatMonthYear(coins[0]?.purchaseDate ?? ''),
      coins,
    })
  }

  return groups
})

const totalCoins = computed(() => filteredCoins.value.length)

const yearSpan = computed(() => {
  if (filteredCoins.value.length === 0) return '0'
  const dates = filteredCoins.value.map(c => new Date(c.purchaseDate!).getFullYear())
  const min = Math.min(...dates)
  const max = Math.max(...dates)
  return min === max ? String(min) : `${min}–${max}`
})

const totalInvested = computed(() =>
  filteredCoins.value.reduce((sum, c) => sum + (c.purchasePrice || 0), 0)
)

const totalValue = computed(() =>
  filteredCoins.value.reduce((sum, c) => sum + (c.currentValue || c.purchasePrice || 0), 0)
)

async function loadCoins() {
  loading.value = true
  try {
    // Fetch all the coins in pages
    const allFetched = new Map<number, Coin>()
    let page = 1
    let hasMore = true
    while (hasMore) {
      const res = await getCoins({ limit: 100, page, sort: 'purchase_date', order: 'desc' })
      for (const c of res.data.coins) allFetched.set(c.id, c)
      hasMore = res.data.coins.length === 100
      page++
    }
    allCoins.value = Array.from(allFetched.values())
  } catch {
    allCoins.value = []
  } finally {
    loading.value = false
  }
}

onMounted(loadCoins)
</script>
