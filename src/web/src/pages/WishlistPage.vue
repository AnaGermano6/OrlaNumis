<template>
  <div class="container">
    <DesktopPageContext :title="t('nav.wishlist')">
      <template #actions>
        <AppIconButton :title="t('wishlist.share')" data-testid="wishlist-share" @click="openShare('wishlist')">
          <Share2 :size="20" />
        </AppIconButton>
      </template>
      <div class="page-header">
        <h1>{{ t('nav.wishlist') }}</h1>
        <div v-if="isMobile" class="pwa-actions">
          <button
            type="button"
            class="pwa-icon-btn focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--accent-gold)]"
            :title="t('wishlist.share')"
            :aria-label="t('wishlist.share')"
            @click="openShare('wishlist')"
          >
            <Share2 :size="22" />
          </button>
        </div>
        <div v-else class="header-actions flex-wrap gap-3">
          <button type="button" class="btn btn-secondary" @click="openShare('wishlist')">
            <Share2 :size="16" /> {{ t('wishlist.share') }}
          </button>
        </div>
      </div>
    </DesktopPageContext>

    <!-- The wished coins, or the wished banknotes, one at a time. -->
    <AppTabs v-model="tab" class="mb-4" :tabs="tabItems" id-prefix="wishlist" :label="t('wishlist.tabs.label')" />

    <div :id="`wishlist-panel-${tab}`" role="tabpanel" :aria-labelledby="`wishlist-tab-${tab}`">
      <!-- Once the wishlist grows, its coins of one country and / or one year. -->
      <div v-if="showFilters" class="mb-4 flex flex-wrap items-center gap-3" data-testid="wishlist-filters">
        <select v-model="country" class="form-select !w-auto max-w-full" :aria-label="t('wishlist.filters.country')" data-testid="wishlist-filter-country">
          <option value="">{{ t('wishlist.filters.allCountries') }}</option>
          <option v-for="option in filterOptions.countries" :key="option.country" :value="option.country">{{ withCountryFlag(option.country) }} ({{ formatNumber(option.count) }})</option>
        </select>
        <select v-model="year" class="form-select !w-auto max-w-full" :aria-label="t('wishlist.filters.year')" data-testid="wishlist-filter-year">
          <option value="">{{ t('wishlist.filters.allYears') }}</option>
          <option v-for="option in filterOptions.years" :key="option.year" :value="String(option.year)">{{ formatNumistaYear(option.year) }} ({{ formatNumber(option.count) }})</option>
        </select>
        <ClearFiltersButton v-if="filtered" data-testid="wishlist-filters-clear" @clear="clearFilters" />
      </div>

      <div v-if="store.loading" class="loading-overlay">
        <div class="spinner"></div>
      </div>

      <!-- Each wished coin side by side with its photo, two in a row on a wide screen. -->
      <div v-else-if="store.coins.length" class="grid gap-4 xl:grid-cols-2" data-testid="wishlist-cards">
        <WishlistCard
          v-for="coin in store.coins"
          :key="coin.id"
          :coin="coin"
          @purchase="openPurchaseModal"
          @remove="handleRemove"
          @dismiss-status="handleDismissStatus"
        />
      </div>

      <div v-else-if="filtered" class="empty-state" data-testid="wishlist-no-match">
        <h3>{{ t('wishlist.filters.noMatch') }}</h3>
        <button type="button" class="btn btn-secondary mt-3" @click="clearFilters">{{ t('common.clearFilters') }}</button>
      </div>

      <div v-else-if="tab === 'banknotes'" class="empty-state" data-testid="wishlist-no-banknotes">
        <h3>{{ t('wishlist.empty.banknotesTitle') }}</h3>
        <p>{{ t('wishlist.empty.banknotesBody') }}</p>
      </div>

      <div v-else class="empty-state">
        <h3>{{ t('wishlist.empty.title') }}</h3>
        <p>{{ t('wishlist.empty.body') }}</p>
        <div class="mt-3 flex flex-wrap justify-center gap-3">
          <button v-if="aiAvailable" class="btn btn-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--accent-gold)]" @click="showChat = true">
            <Bot :size="16" /> {{ t('wishlist.empty.searchAi') }}
          </button>
        </div>
      </div>

      <div v-if="store.coins.length && store.total > pageSize" class="mt-6 flex flex-wrap items-center justify-center gap-4 py-4">
        <button class="btn btn-secondary btn-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--accent-gold)]" :disabled="page <= 1" @click="page--">← {{ t('common.previous') }}</button>
        <span class="text-body text-text-secondary">{{ t('common.pageOf', { page, total: Math.ceil(store.total / pageSize) }) }}</span>
        <button class="btn btn-secondary btn-sm focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--accent-gold)]" :disabled="page * pageSize >= store.total" @click="page++">{{ t('common.next') }} →</button>
      </div>
    </div>

    <PurchaseModal
      v-if="purchaseTarget"
      :coin="purchaseTarget"
      @close="purchaseTarget = null"
      @confirm="handlePurchaseConfirm"
    />

    <BaseModal :open="showAddDialog" aria-labelledby="wishlist-add-title" max-width="md:max-w-2xl" @close="closeAddDialog">
      <div class="mb-4 flex items-center justify-between gap-3">
        <h2 id="wishlist-add-title" class="m-0 text-heading">{{ t('wishlist.addTo') }}</h2>
        <button
          type="button"
          class="pwa-icon-btn"
          :title="t('common.close')"
          :aria-label="t('common.close')"
          @click="closeAddDialog"
        >
          <X :size="18" />
        </button>
      </div>

      <div v-if="addMethod === null" class="grid gap-3 sm:grid-cols-2">
        <button type="button" class="add-method" @click="addMethod = 'url'">
          <Link :size="24" />
          <span>
            <strong>{{ t('wishlist.add.fromUrl') }}</strong>
            <small>{{ t('wishlist.add.fromUrlHint') }}</small>
          </span>
        </button>
        <router-link v-if="aiAvailable" to="/lookup" class="add-method" @click="closeAddDialog">
          <ScanLine :size="24" />
          <span>
            <strong>{{ t('wishlist.add.fromImage') }}</strong>
            <small>{{ t('wishlist.add.fromImageHint') }}</small>
          </span>
        </router-link>
      </div>

      <div v-else>
        <button type="button" class="btn btn-ghost btn-xs mb-4" @click="addMethod = null">
          <ChevronLeft :size="15" /> {{ t('wishlist.add.another') }}
        </button>
        <WishlistURLIntake embedded @created="handleURLCreated" />
      </div>
    </BaseModal>

    <CoinSearchChat v-if="showChat && aiAvailable" @close="showChat = false" @added="loadCoins" />
    <ShareListDialog :open="showShareList" :initial-list="shareList" @close="showShareList = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCoinsStore } from '@/stores/coins'
import AppTabs from '@/components/AppTabs.vue'
import WishlistCard from '@/components/wishlist/WishlistCard.vue'
import CoinSearchChat from '@/components/CoinSearchChat.vue'
import { useAiAvailability } from '@/composables/useAiAvailability'
import { useFloatingAdd } from '@/composables/useFloatingButtons'
import PurchaseModal from '@/components/PurchaseModal.vue'
import WishlistURLIntake from '@/components/wishlist/WishlistURLIntake.vue'
import ShareListDialog from '@/components/collection/ShareListDialog.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import ClearFiltersButton from '@/components/ui/ClearFiltersButton.vue'
import { purchaseCoin, getWishlistFilters, updateListingStatus, type WishlistFilters } from '@/api/client'
import type { Coin } from '@/types'
import { Bot, ChevronLeft, Link, ScanLine, Share2, X } from 'lucide-vue-next'
import { useDialog } from '@/composables/useDialog'
import { useLayout } from '@/composables/useLayout'
import { useToast } from '@/composables/useToast'
import { rememberBrowseSequence } from '@/utils/browseSequence'
import { withCountryFlag } from '@/utils/countryFlags'
import { formatNumber } from '@/utils/numberFormat'
import { formatNumistaYear } from '@/utils/numistaCatalog'
import { t } from '@/i18n'
import BaseModal from '@/components/ui/BaseModal.vue'

const store = useCoinsStore()
// A wished coin's page goes to the previous and the next one in this order.
watch(() => store.coins, (coins) => {
  rememberBrowseSequence('wishlist', coins.filter((coin) => coin.isWishlist).map((coin) => coin.id))
}, { immediate: true })
const { isMobile } = useLayout()
const { showConfirm } = useDialog()
const { showToast } = useToast()
const showChat = ref(false)
// The agent, and identifying a coin from a photo: only with the AI the admin set up.
const { aiAvailable } = useAiAvailability()
const showAddDialog = ref(false)
// The app's floating "+" offers adding a coin to the wishlist here: its dialog.
useFloatingAdd({ action: () => { showAddDialog.value = true }, label: () => t('wishlist.addTo') })
const showShareList = ref(false)
/** The list the share dialog starts on (the trade list has a page of its own). */
const shareList = ref<'wishlist' | 'trades'>('wishlist')

function openShare(list: 'wishlist' | 'trades') {
  shareList.value = list
  showShareList.value = true
}

const addMethod = ref<'url' | null>(null)
const purchaseTarget = ref<Coin | null>(null)
const page = ref(1)
const pageSize = 50

// Once the wishlist has more than six items, it can be filtered by country and / or year.
const FILTERS_FROM = 7
const filterOptions = ref<WishlistFilters>({ total: 0, countries: [], years: [] })
const country = ref('')
const year = ref('')
const filtered = computed(() => Boolean(country.value || year.value))
const showFilters = computed(() => filtered.value || filterOptions.value.total >= FILTERS_FROM)

// The wished coins' tab or the wished banknotes', kept in the address ("?tab=banknotes").
type WishlistTab = 'coins' | 'banknotes'
const route = useRoute()
const router = useRouter()
const tab = ref<WishlistTab>(route.query.tab === 'banknotes' ? 'banknotes' : 'coins')
const kind = computed(() => (tab.value === 'banknotes' ? 'banknote' : 'coin'))
const tabItems = computed(() => [
  { id: 'coins' as const, label: t('wishlist.tabs.coins', { count: filterOptions.value.coins ?? 0 }) },
  { id: 'banknotes' as const, label: t('wishlist.tabs.banknotes', { count: filterOptions.value.banknotes ?? 0 }) },
])

// The tab's countries and years, and how many coins and banknotes there are; without them, no filters.
async function loadFilterOptions() {
  try {
    filterOptions.value = (await getWishlistFilters(kind.value)).data
  } catch {
    // The list still shows, unfiltered.
  }
}

function loadCoins() {
  store.fetchCoins({
    wishlist: 'true', kind: kind.value, sort: 'updated_at', order: 'desc', page: page.value,
    ...(country.value ? { country: country.value } : {}),
    ...(year.value ? { year: Number(year.value) } : {}),
  })
  void loadFilterOptions()
}

function clearFilters() {
  country.value = ''
  year.value = ''
}

// Another filter starts again from the first page.
watch([country, year], () => {
  if (page.value !== 1) page.value = 1
  else loadCoins()
})

// Another tab: its own countries and years, from its first page.
watch(tab, (next) => {
  const query = { ...route.query }
  if (next === 'banknotes') query.tab = 'banknotes'
  else delete query.tab
  void router.replace({ query })
  if (country.value || year.value) {
    // The filters' watcher reloads.
    country.value = ''
    year.value = ''
  } else if (page.value !== 1) page.value = 1
  else loadCoins()
})

function closeAddDialog() {
  showAddDialog.value = false
  addMethod.value = null
}

function handleURLCreated() {
  loadCoins()
  closeAddDialog()
}

watch(page, loadCoins)

function openPurchaseModal(coin: Coin) {
  purchaseTarget.value = coin
}

async function handleDismissStatus(coinId: number) {
  try {
    await updateListingStatus(coinId, '')
    loadCoins()
  } catch {
    // silently fail
  }
}

// Takes a coin off the wishlist (it is deleted), once confirmed.
async function handleRemove(coin: Coin) {
  const confirmed = await showConfirm(t('wishlist.card.confirmRemove', { name: coin.name }), {
    title: t('wishlist.card.remove'),
    confirmLabel: t('wishlist.card.confirmRemoveButton'),
    variant: 'danger',
  })
  if (!confirmed) return
  try {
    await store.removeCoin(coin.id)
    loadCoins()
  } catch {
    showToast(t('wishlist.card.removeFailed'), 'error')
  }
}

async function handlePurchaseConfirm(data: { purchasePrice?: number; purchaseDate?: string; purchaseLocation?: string }) {
  if (!purchaseTarget.value) return
  try {
    await purchaseCoin(purchaseTarget.value.id, data)
    purchaseTarget.value = null
    loadCoins()
  } catch {
    purchaseTarget.value = null
  }
}

loadCoins()
</script>

<style scoped>
.add-method {
  display: flex;
  min-height: 96px;
  align-items: flex-start;
  gap: 0.75rem;
  padding: 1rem;
  text-align: left;
  color: var(--text-primary);
  background: var(--bg-input);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-sm);
  transition: var(--transition-fast);
}

.add-method:hover {
  background: var(--bg-card-hover);
  border-color: var(--border-accent);
}

.add-method svg {
  flex-shrink: 0;
  color: var(--accent-gold);
}

.add-method span {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.add-method strong {
  font-size: 0.9rem;
}

.add-method small {
  color: var(--text-secondary);
  font-size: 0.8rem;
  line-height: 1.5;
}
</style>
