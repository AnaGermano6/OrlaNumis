<template>
  <div class="grid gap-2">
    <!-- Two handles on one line: the first and the last year, within those of the results. -->
    <div v-if="bounds && bounds.min < bounds.max" class="year-slider relative h-6" data-testid="catalog-year-slider">
      <span class="absolute inset-x-0 top-1/2 h-1 -translate-y-1/2 rounded-full bg-border-subtle" aria-hidden="true"></span>
      <span class="absolute top-1/2 h-1 -translate-y-1/2 rounded-full bg-gold" :style="selectedTrack" aria-hidden="true"></span>
      <input
        type="range"
        :min="bounds.min"
        :max="bounds.max"
        step="1"
        :value="sliderFrom"
        :aria-label="t('catalog.filters.yearFrom')"
        data-testid="catalog-year-slider-from"
        @input="onSlider('from', $event)"
      />
      <input
        type="range"
        :min="bounds.min"
        :max="bounds.max"
        step="1"
        :value="sliderTo"
        :aria-label="t('catalog.filters.yearTo')"
        data-testid="catalog-year-slider-to"
        @input="onSlider('to', $event)"
      />
    </div>
    <div class="grid grid-cols-[auto_minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-2">
      <label class="text-body text-text-secondary" for="catalog-year-from">{{ t('catalog.filters.from') }}</label>
      <input
        id="catalog-year-from"
        class="form-input min-w-0"
        type="number"
        inputmode="numeric"
        min="-5000"
        max="3000"
        step="1"
        :value="yearFrom ?? ''"
        @change="onInput('from', $event)"
        @keydown.enter.prevent="onEnter('from', $event)"
      />
      <label class="text-body text-text-secondary" for="catalog-year-to">{{ t('catalog.filters.to') }}</label>
      <input
        id="catalog-year-to"
        class="form-input min-w-0"
        type="number"
        inputmode="numeric"
        min="-5000"
        max="3000"
        step="1"
        :value="yearTo ?? ''"
        @change="onInput('to', $event)"
        @keydown.enter.prevent="onEnter('to', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
// The years of the catalogue search: typed, or chosen on a slider spanning
// the results' years. An empty end has no limit.
import { computed } from 'vue'
import { t } from '@/i18n'
import { parseYear } from '@/utils/catalogResults'

const props = defineProps<{
  yearFrom?: number
  yearTo?: number
  /** The results' earliest and latest years; no slider without them. */
  bounds: { min: number; max: number } | null
}>()

const emit = defineEmits<{
  'update:yearFrom': [value: number | undefined]
  'update:yearTo': [value: number | undefined]
  /** Enter in a year: search. */
  submit: []
}>()

const sliderFrom = computed(() => clamp(props.yearFrom ?? props.bounds?.min ?? 0))
const sliderTo = computed(() => clamp(props.yearTo ?? props.bounds?.max ?? 0))
const selectedTrack = computed(() => {
  const bounds = props.bounds
  if (!bounds || bounds.max <= bounds.min) return {}
  const span = bounds.max - bounds.min
  return { left: `${((sliderFrom.value - bounds.min) / span) * 100}%`, right: `${((bounds.max - sliderTo.value) / span) * 100}%` }
})

function clamp(year: number): number {
  const bounds = props.bounds
  return bounds ? Math.min(bounds.max, Math.max(bounds.min, year)) : year
}

function emitYear(end: 'from' | 'to', year: number | undefined) {
  if (end === 'from') emit('update:yearFrom', year)
  else emit('update:yearTo', year)
}

function onInput(end: 'from' | 'to', event: Event) {
  emitYear(end, parseYear((event.target as HTMLInputElement).value))
}

function onEnter(end: 'from' | 'to', event: Event) {
  onInput(end, event)
  emit('submit')
}

// A handle at the end of the line sets no limit; the two never cross.
function onSlider(end: 'from' | 'to', event: Event) {
  const bounds = props.bounds
  if (!bounds) return
  let year = Number((event.target as HTMLInputElement).value)
  if (end === 'from') {
    year = Math.min(year, sliderTo.value)
    emitYear('from', year <= bounds.min ? undefined : year)
  } else {
    year = Math.max(year, sliderFrom.value)
    emitYear('to', year >= bounds.max ? undefined : year)
  }
}
</script>

<style scoped>
.year-slider input[type='range'] {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  background: transparent;
  pointer-events: none;
  appearance: none;
  -webkit-appearance: none;
}

.year-slider input[type='range']::-webkit-slider-thumb {
  width: 1.25rem;
  height: 1.25rem;
  border: 2px solid var(--accent-gold);
  border-radius: 9999px;
  background: var(--bg-card);
  cursor: pointer;
  pointer-events: auto;
  -webkit-appearance: none;
}

.year-slider input[type='range']::-moz-range-thumb {
  width: 1.25rem;
  height: 1.25rem;
  border: 2px solid var(--accent-gold);
  border-radius: 9999px;
  background: var(--bg-card);
  cursor: pointer;
  pointer-events: auto;
}

.year-slider input[type='range']:focus-visible::-webkit-slider-thumb {
  outline: 2px solid var(--accent-gold);
  outline-offset: 2px;
}
</style>
