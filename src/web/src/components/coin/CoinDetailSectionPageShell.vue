<template>
  <div ref="containerRef" class="container">
    <div v-if="loading" class="loading-overlay">
      <div class="spinner"></div>
    </div>

    <div v-else-if="coin" class="mx-auto max-w-[900px]">
      <!-- The coin in a line: its two sides small, its name, the section's
           name above it, and the menu of its sections. -->
      <header class="mb-5 flex items-center gap-3 rounded-md border border-border-subtle bg-card p-3 sm:gap-4 sm:p-4" data-testid="section-coin-header">
        <!-- A banknote's two sides, wide, one over the other on a phone. -->
        <div class="flex shrink-0 gap-2" :class="isBanknote ? 'flex-col sm:flex-row' : ''">
          <div
            v-for="side in SIDES"
            :key="side"
            class="flex items-center justify-center overflow-hidden rounded-sm border border-border-subtle bg-input"
            :class="isBanknote ? 'h-10 w-20 sm:h-16 sm:w-32' : 'h-12 w-12 sm:h-20 sm:w-20'"
            :data-testid="`section-coin-${side}`"
          >
            <AuthenticatedImage
              v-if="sideImage(side)"
              :media-path="sideImage(side)!.filePath"
              :alt="sideLabel(side)"
              class="h-full w-full object-contain"
            />
            <span v-else class="px-1 text-center text-2xs leading-tight text-text-muted">{{ sideLabel(side) }}</span>
          </div>
        </div>
        <div class="min-w-0 flex-1">
          <p class="section-label mb-0.5">{{ sectionTitle }}</p>
          <h1 class="m-0 text-lg font-medium leading-snug text-heading [overflow-wrap:anywhere] sm:text-xl">{{ coin.name }}</h1>
          <p v-if="coin.ruler" class="m-0 text-body text-text-secondary">{{ coin.ruler }}</p>
        </div>
        <!-- The coin's other sections; none, no menu (it would only name this one). -->
        <CoinDetailOverflowMenu v-if="otherSections.length" :coin-id="coin.id" :except-path="route.path" class="shrink-0 self-start" />
      </header>

      <!-- Content slot -->
      <div>
        <slot :coin="coin" :refresh="refreshCoin"></slot>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useCoinDetailSwipeNav } from '@/composables/useCoinDetailSwipeNav'
import { useAiAvailability } from '@/composables/useAiAvailability'
import { shownSections } from '@/constants/coinDetailSections'
import { useBackFallback } from '@/composables/useBackNavigation'
import { useCoinDetailContext } from '@/composables/useCoinDetailContext'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import CoinDetailOverflowMenu from '@/components/coin/CoinDetailOverflowMenu.vue'
import { t } from '@/i18n'

defineProps<{
  sectionTitle: string
}>()

const { coin, coinId, loading, refreshCoin } = useCoinDetailContext()
const route = useRoute()
const { aiAvailable } = useAiAvailability()
// The sections the menu offers: every other one of the coin's.
const otherSections = computed(() => (coin.value
  ? shownSections(aiAvailable.value).filter((section) => section.route(coin.value!.id) !== route.path)
  : []))
// The top bar's arrow, when the section was opened otherwise than from a page: back to the coin's overview.
useBackFallback(() => `/coin/${coinId.value}`, () => t('coinDetail.backToOverview'))
const SIDES = ['obverse', 'reverse'] as const
function sideImage(side: 'obverse' | 'reverse') {
  return coin.value?.images?.find((image) => image.imageType === side) ?? null
}
// A banknote has a front and a back, a coin an obverse and a reverse.
const isBanknote = computed(() => coin.value?.kind === 'banknote')
function sideLabel(side: 'obverse' | 'reverse'): string {
  if (isBanknote.value) return side === 'obverse' ? t('banknoteForm.front') : t('banknoteForm.back')
  return side === 'obverse' ? t('common.obverse') : t('common.reverse')
}
const containerRef = ref<HTMLElement | null>(null)

useCoinDetailSwipeNav(containerRef)
</script>
