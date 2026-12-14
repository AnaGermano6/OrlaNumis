<template>
  <!-- The collection's themes; each opens its coins in the gallery, or its banknotes,
       and one with both asks which. -->
  <StatsBarChart
    :title="t('stats.charts.byTheme')"
    :hint="t('stats.themes.hint')"
    :items="items"
    :fill-class="(label: string) => label"
    openable
    :open-title="(item) => t('stats.themes.open', { theme: themeLabel(item.label) })"
    :expandable="(item) => hasBoth(item.label)"
    :expanded="expanded"
    data-testid="stats-themes"
    @open="open($event.label)"
  >
    <template #label="{ item }">
      <span
        class="badge"
        :style="{
          backgroundColor: colorForLabelBackground(item.label),
          color: colorForLabel(item.label),
          border: `1px solid ${colorForLabelBackground(item.label, 30)}`,
        }"
      >{{ themeLabel(item.label) }}</span>
    </template>
    <template #detail="{ item }">
      <div v-if="expanded === item.label" class="mb-2 flex flex-wrap gap-2 px-2 pt-1" :data-testid="`theme-choice-${item.label}`">
        <button type="button" class="btn btn-secondary btn-sm" :data-testid="`theme-coins-${item.label}`" @click="openGallery({ theme: item.label })">
          <Coins :size="14" aria-hidden="true" /> {{ t('stats.eras.coins', { count: split(item.label).coins }) }}
        </button>
        <button type="button" class="btn btn-secondary btn-sm" :data-testid="`theme-banknotes-${item.label}`" @click="openBanknotes(item.label)">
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
import { themeLabel } from '@/i18n/coinVocabulary'
import { colorForLabel, colorForLabelBackground } from '@/utils/categoryColor'
import { t } from '@/i18n'
import type { StatsResponse } from '@/types'

const props = defineProps<{ themes: NonNullable<StatsResponse['byTheme']> }>()

const router = useRouter()
const openGallery = useOpenGallery()
/** The theme whose choice of coins or banknotes is open. */
const expanded = ref('')

const items = computed<BarItem[]>(() => props.themes.map((entry) => ({ label: entry.theme, count: entry.count })))

function split(theme: string): { coins: number; banknotes: number } {
  const entry = props.themes.find((candidate) => candidate.theme === theme)
  if (!entry) return { coins: 0, banknotes: 0 }
  const banknotes = entry.banknotes ?? 0
  return { coins: entry.coins ?? entry.count - banknotes, banknotes }
}

function hasBoth(theme: string): boolean {
  const { coins, banknotes } = split(theme)
  return coins > 0 && banknotes > 0
}

function open(theme: string) {
  if (hasBoth(theme)) {
    expanded.value = expanded.value === theme ? '' : theme
    return
  }
  if (split(theme).banknotes > 0) openBanknotes(theme)
  else openGallery({ theme })
}

function openBanknotes(theme: string) {
  void router.push({ path: '/banknotes', query: { theme } })
}
</script>
