<template>
  <div class="stats-section card">
    <h2 class="text-lg" :class="hint ? 'mb-1' : 'mb-5'">{{ title }}</h2>
    <p v-if="hint" class="mb-4 text-chip text-text-muted">{{ hint }}</p>
    <ZoomableSurface :interactive="false" :aria-label="`${title} bar chart`">
      <div class="flex flex-col p-3" :class="openable ? 'gap-1' : 'gap-3'">
        <template v-for="item in items" :key="String(item.label)">
          <!-- Openable, each bar is a button (the statistics' eras open their coins). -->
          <component
            :is="openable ? 'button' : 'div'"
            :type="openable ? 'button' : undefined"
            class="grid items-center gap-3"
            :class="[
              wide ? 'grid-cols-[150px_minmax(0,1fr)_40px]' : 'grid-cols-[100px_minmax(0,1fr)_40px]',
              openable ? 'w-full cursor-pointer rounded-sm px-2 py-1 text-left transition-colors hover:bg-card focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2' : '',
            ]"
            :title="openable ? openTitle?.(item) : undefined"
            :aria-expanded="openable && expandable?.(item) ? expanded === item.label : undefined"
            :data-testid="openable ? `bar-open-${item.label}` : undefined"
            @click="openable && $emit('open', item)"
          >
            <span class="text-body" :class="wide ? 'truncate whitespace-nowrap' : ''">
              <slot name="label" :item="item">
                {{ item.label }}
              </slot>
            </span>
            <div class="h-6 overflow-hidden rounded-sm bg-surface">
              <div
                class="h-full min-w-1 rounded-sm transition-[width] duration-300"
                :style="{
                  width: `${(item.count / maxCount) * 100}%`,
                  background: `linear-gradient(90deg, ${startColorFor(fillClass(item.label))}, var(--accent-gold))`,
                }"
              ></div>
            </div>
            <span class="text-right text-body font-semibold text-text-secondary">{{ item.count }}</span>
          </component>
          <slot name="detail" :item="item" />
        </template>
      </div>
    </ZoomableSurface>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import ZoomableSurface from '@/components/ZoomableSurface.vue'
import { colorForLabel } from '@/utils/categoryColor'

export interface BarItem {
  label: string
  count: number
}

const props = defineProps<{
  title: string
  items: BarItem[]
  /**
   * Returns either one of the fixed sentinel keys below (for a chart whose
   * bars all share one static color, e.g. material/grade/era/ruler/price)
   * or, for a per-item-colored chart (categories), the raw label itself -
   * which startColorFor then resolves via the shared color utility so
   * custom categories get their own stable color instead of a fallback.
   */
  fillClass: (label: string) => string
  wide?: boolean
  /** A line under the title (what a click on a bar does). */
  hint?: string
  /** Each bar a button, emitting open with its item. */
  openable?: boolean
  /** An openable bar's tooltip. */
  openTitle?: (item: BarItem) => string
  /** Whether a bar opens a choice under it (then its aria-expanded says if it is open). */
  expandable?: (item: BarItem) => boolean
  /** The label of the bar whose choice is open. */
  expanded?: string
}>()

defineEmits<{ open: [item: BarItem] }>()

const STATIC_CHART_COLORS: Record<string, string> = {
  'fill-material': 'var(--accent-bronze)',
  'fill-era': 'var(--accent-bronze)',
  'fill-grade': 'var(--cat-modern)',
  'fill-ruler': 'var(--text-muted)',
  'fill-price': 'var(--color-positive)',
}

function startColorFor(key: string): string {
  return STATIC_CHART_COLORS[key] ?? colorForLabel(key)
}

const maxCount = computed(() =>
  Math.max(...props.items.map((i) => i.count), 1),
)
</script>
