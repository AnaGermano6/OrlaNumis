<template>
  <!-- A country's coins of one series as one card: the picture of its latest
       (of the next, when one does not load), how many and when; pressed, the
       list shows them all in its place. -->
  <li class="flex min-w-0 flex-col overflow-hidden rounded-md border border-border-subtle bg-card" data-testid="release-series">
    <button
      type="button"
      class="flex flex-1 flex-col text-left focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
      :aria-label="t('collectionOverview.releases.series.open', { name })"
      aria-expanded="false"
      data-testid="release-series-open"
      @click="emit('open')"
    >
      <span class="relative block w-full bg-input" :class="image ? 'aspect-square' : 'aspect-[2/1]'">
        <img v-if="image" :src="image" alt="" loading="lazy" class="h-full w-full object-contain p-2" data-testid="release-series-image" @error="failed.add(image)" />
        <span v-else class="flex h-full w-full items-center justify-center text-text-primary/30">
          <Layers :size="40" :stroke-width="1" />
        </span>
        <span class="absolute left-2 top-2 flex flex-col items-start gap-1">
          <span v-if="upcoming" class="rounded-full bg-gold px-2 py-[0.1rem] text-chip font-semibold text-surface">{{ t('collectionOverview.releases.upcoming') }}</span>
          <span v-if="owned" class="inline-flex items-center gap-1 rounded-full bg-gain px-2 py-[0.1rem] text-chip font-semibold text-surface" data-testid="release-series-owned">
            <Check :size="12" /> {{ t('collectionOverview.releases.series.owned', { count: owned }) }}
          </span>
        </span>
      </span>
      <span class="flex w-full min-w-0 flex-1 flex-col gap-1 p-3">
        <span class="text-label font-semibold uppercase tracking-[0.08em] text-text-muted">
          <span v-if="flag" class="mr-1" aria-hidden="true">{{ flag }}</span>{{ releaseCountryName(country) }} · {{ faceValues }}
        </span>
        <span class="line-clamp-3 text-body font-medium leading-snug text-text-primary" :title="name">{{ name }}</span>
        <span class="text-chip text-gold">{{ releaseSeriesPeriod(releases) }}</span>
        <span class="mt-auto pt-2">
          <span class="btn btn-secondary btn-sm w-full justify-center" data-testid="release-series-count">
            <Layers :size="14" /> {{ t('collectionOverview.releases.series.coins', { count: releases.length }) }}
          </span>
        </span>
      </span>
    </button>
  </li>
</template>

<script setup lang="ts">
// A series of the new releases (the zodiac's twelve signs, a country's coins
// of one design in several values): one card in the list, that opens to show
// its coins.
import { computed, reactive } from 'vue'
import { Check, Layers } from 'lucide-vue-next'
import type { CoinRelease } from '@/api/client'
import { t } from '@/i18n'
import { formatFaceValue, JOINT_ISSUE, releaseCountryName, releaseSeriesPeriod } from '@/utils/coinReleases'
import { flagOfCode } from '@/utils/countryFlags'

const props = defineProps<{
  name: string
  country: string
  /** Its coins, the latest first. */
  releases: CoinRelease[]
}>()
const emit = defineEmits<{ open: [] }>()

// The pictures that did not load (Numista's, which some browsers block).
const failed = reactive(new Set<string>())
const image = computed(() => props.releases.find((release) => release.imageUrl && !failed.has(release.imageUrl))?.imageUrl ?? '')
const flag = computed(() => flagOfCode(props.country || JOINT_ISSUE))
const upcoming = computed(() => props.releases.some((release) => release.upcoming))
const owned = computed(() => props.releases.filter((release) => release.owned).length)

// Its face values; from the lowest to the highest when there are many.
const faceValues = computed(() => {
  const currency = props.releases[0]?.currency
  const values = [...new Set(props.releases.flatMap((release) => release.faceValues ?? [release.faceValue]))].sort((a, b) => a - b)
  const shown = values.length > 3 ? [values[0]!, values.at(-1)!] : values
  return shown.map((value) => formatFaceValue(value, currency)).join(values.length > 3 ? ' – ' : ' · ')
})
</script>
