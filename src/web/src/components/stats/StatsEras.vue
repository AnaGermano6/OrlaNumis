<template>
  <!-- The collection's eras; each opens its coins in the gallery, or its banknotes,
       and one with both asks which. -->
  <StatsBarChart
    :title="t('stats.charts.byEra')"
    :hint="t('stats.eras.hint')"
    :items="items"
    :fill-class="() => 'fill-era'"
    openable
    :open-title="(item) => t('stats.eras.open', { era: eraLabel(item.label) })"
    :expandable="(item) => hasBoth(item.label)"
    :expanded="expanded"
    data-testid="stats-eras"
    @open="open($event.label)"
  >
    <template #label="{ item }">{{ eraLabel(item.label) }}</template>
    <template #detail="{ item }">
      <div v-if="expanded === item.label" class="mb-2 flex flex-wrap gap-2 px-2 pt-1" :data-testid="`era-choice-${item.label}`">
        <button type="button" class="btn btn-secondary btn-sm" :data-testid="`era-coins-${item.label}`" @click="openCoins(item.label)">
          <Coins :size="14" aria-hidden="true" /> {{ t('stats.eras.coins', { count: split(item.label).coins }) }}
        </button>
        <button type="button" class="btn btn-secondary btn-sm" :data-testid="`era-banknotes-${item.label}`" @click="openBanknotes(item.label)">
          <Banknote :size="14" aria-hidden="true" /> {{ t('stats.eras.banknotes', { count: split(item.label).banknotes }) }}
        </button>
      </div>
    </template>
  </StatsBarChart>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Banknote, Coins } from 'lucide-vue-next'
import StatsBarChart, { type BarItem } from '@/components/stats/StatsBarChart.vue'
import { useOpenGallery } from '@/composables/useOpenGallery'
import { eraLabel } from '@/i18n/coinVocabulary'
import { t } from '@/i18n'
import type { StatsResponse } from '@/types'

const props = defineProps<{ eras: StatsResponse['byEra'] }>()

const router = useRouter()
const openGallery = useOpenGallery()
/** The era whose choice of coins or banknotes is open. */
const expanded = ref('')

const items = computed<BarItem[]>(() => props.eras.map((entry) => ({ label: entry.era, count: entry.count })))

// An era's coins and banknotes; a server that does not split them counts every item a coin.
function split(era: string): { coins: number; banknotes: number } {
  const entry = props.eras.find((candidate) => candidate.era === era)
  if (!entry) return { coins: 0, banknotes: 0 }
  const banknotes = entry.banknotes ?? 0
  return { coins: entry.coins ?? entry.count - banknotes, banknotes }
}

function hasBoth(era: string): boolean {
  const { coins, banknotes } = split(era)
  return coins > 0 && banknotes > 0
}

function open(era: string) {
  if (hasBoth(era)) {
    expanded.value = expanded.value === era ? '' : era
    return
  }
  if (split(era).banknotes > 0) openBanknotes(era)
  else openCoins(era)
}

function openCoins(era: string) {
  openGallery({ era })
}

function openBanknotes(era: string) {
  void router.push({ path: '/banknotes', query: { era } })
}
</script>
