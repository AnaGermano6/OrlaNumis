<template>
  <section v-if="bars.length" class="card flex flex-col" aria-labelledby="stats-decades-title" data-testid="stats-decades">
    <h2 id="stats-decades-title" class="mb-5 text-lg">{{ t('stats.decades.title') }}</h2>
    <!-- As wide as the card, and as tall as the card beside it lets it be (alone, a height of its own);
         on a narrow screen every decade a scroll away, the latest first in view. The bars stand on the
         bottom of their column (positioned, so they show however tall the column turns out), each with
         its count over it; the top keeps room for the tallest one's. -->
    <div ref="scroller" class="flex min-h-44 flex-1 flex-col overflow-x-auto pb-2" data-testid="decades-scroller">
      <ol class="m-0 flex min-h-32 w-max min-w-full flex-1 list-none gap-2 p-0">
        <li
          v-for="bar in bars"
          :key="bar.key"
          class="relative min-w-10 flex-1"
          :style="{ '--share': share(bar.count) }"
          :title="bar.hint"
          :data-testid="`decade-${bar.key}`"
        >
          <span class="absolute inset-x-0 bottom-[calc((100%_-_1.25rem)_*_var(--share)_+_0.25rem)] text-center text-micro font-semibold text-text-secondary">{{ bar.count }}</span>
          <span class="absolute inset-x-0 bottom-0 mx-auto block h-[calc((100%_-_1.25rem)_*_var(--share))] max-w-12 rounded-t-sm bg-gold" aria-hidden="true" />
          <span class="sr-only">{{ bar.hint }}</span>
        </li>
      </ol>
      <div class="mt-1.5 flex w-max min-w-full gap-2 border-t border-border-subtle pt-1.5 text-micro text-text-muted" aria-hidden="true">
        <span v-for="bar in bars" :key="bar.key" class="min-w-10 flex-1 text-center">{{ bar.label }}</span>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
// The collection's coins by the decade they were issued in, oldest first:
// those before 1900 together, then each decade, scrolled to the latest.
import { computed, ref } from 'vue'
import type { StatsResponse } from '@/types'
import { useScrollToEnd } from '@/composables/useScrollToEnd'
import { t } from '@/i18n'

const props = defineProps<{ byDecade?: StatsResponse['byDecade'] }>()

/** Decades before this one are counted together. */
const FROM = 1900

const bars = computed(() => {
  const decades = props.byDecade ?? []
  const before = decades.filter((entry) => entry.decade < FROM).reduce((sum, entry) => sum + entry.count, 0)
  const list = before ? [{ key: 'before', label: t('stats.decades.beforeShort', { year: FROM }), count: before, hint: t('stats.decades.beforeHint', { year: FROM, count: before }) }] : []
  return list.concat(decades.filter((entry) => entry.decade >= FROM).map((entry) => ({
    key: String(entry.decade),
    label: t('stats.decades.decade', { decade: entry.decade }),
    count: entry.count,
    hint: t('stats.decades.hint', { from: entry.decade, to: entry.decade + 9, count: entry.count }),
  })))
})

const max = computed(() => Math.max(1, ...bars.value.map((bar) => bar.count)))
/** A bar's share of its column's height, below the room kept for the tallest one's count (at least a sliver). */
function share(count: number): string {
  return Math.max(0.02, count / max.value).toFixed(4)
}

const scroller = ref<HTMLElement | null>(null)
// The latest decades first in view; the earlier ones a scroll away.
useScrollToEnd(scroller, () => bars.value.length)
</script>
