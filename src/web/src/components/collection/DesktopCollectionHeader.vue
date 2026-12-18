<template>
  <!-- Beside the coins, kept in sight while they scroll: the search, how the
       coins show, then every filter, one under another. -->
  <aside
    class="sticky top-[76px] flex max-h-[calc(100dvh-92px)] min-w-0 flex-col gap-4 overflow-y-auto rounded-md border border-border-subtle bg-card p-4 shadow-card"
    :aria-label="t('collection.menu.filters')"
    data-testid="collection-filters-sidebar"
  >
    <SearchBar
      class="!max-w-none w-full"
      box
      :model-value="search"
      @update:model-value="$emit('update:search', $event)"
    />
    <div class="flex flex-col gap-2">
      <ViewToggle
        :model-value="layout"
        :options="layouts"
        :label="t('collection.view.layout')"
        test-id-prefix="gallery-layout"
        @update:model-value="$emit('update:layout', $event ?? 'grid')"
      />
      <ViewToggle
        :model-value="gridSide"
        :options="sides"
        :label="t('collection.menu.face')"
        clearable
        test-id-prefix="gallery-side"
        @update:model-value="$emit('update:gridSide', $event)"
      />
    </div>
    <ClearFiltersButton v-if="activeFilters" class="self-start" @clear="$emit('clear')" />

    <div class="flex flex-col gap-3" data-testid="collection-filters">
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('collection.menu.sort') }}</span>
        <SortSelect :model-value="sortKey" @update:model-value="$emit('update:sortKey', $event)" />
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('collection.menu.denomination') }}</span>
        <DenominationFilter :model-value="selectedDenomination" :denominations="denominationOptions" @update:model-value="$emit('update:selectedDenomination', $event)" />
      </label>
      <slot name="main" />
      <label v-if="userSets.length" class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('collection.menu.set') }}</span>
        <select :value="selectedSet" class="form-select h-10 w-full bg-card !py-0 text-body transition-colors hover:border-border-accent" @change="$emit('update:selectedSet', ($event.target as HTMLSelectElement).value)">
          <option value="">{{ t('collection.allSets') }}</option>
          <option v-for="set in userSets" :key="set.id" :value="String(set.id)">{{ set.name }}</option>
        </select>
      </label>
      <slot name="more" />
    </div>
  </aside>
</template>

<script setup lang="ts">
// The gallery's search and filters on a wider screen, in a column beside the
// coins: the search, how the coins show (grid or list, which side) and, while
// a filter is on, a button turning every one off; then the order and every
// filter (face value, grouping, country, set, period, kind of coin, era,
// presentation, rarity), one under another.
import { computed } from 'vue'
import { LayoutGrid, List, Square } from 'lucide-vue-next'
import type { CollectionSetOption, ImageType } from '@/types'
import type { CoinDenominationCount } from '@/api/client'
import DenominationFilter from '@/components/collection/DenominationFilter.vue'
import ViewToggle from '@/components/collection/ViewToggle.vue'
import SearchBar from '@/components/SearchBar.vue'
import ClearFiltersButton from '@/components/ui/ClearFiltersButton.vue'
import SortSelect from '@/components/SortSelect.vue'
import { t } from '@/i18n'

withDefaults(defineProps<{
  search: string
  selectedDenomination: string
  selectedSet: string
  userSets: CollectionSetOption[]
  denominationOptions: CoinDenominationCount[]
  sortKey: string
  gridSide: ImageType | null
  layout: 'grid' | 'list'
  /** How many filters are on, every one: a button turns them off. */
  activeFilters?: number
}>(), { activeFilters: 0 })

defineEmits<{
  'update:search': [value: string]
  'update:selectedDenomination': [value: string]
  'update:selectedSet': [value: string]
  'update:sortKey': [value: string]
  'update:gridSide': [value: ImageType | null]
  'update:layout': [value: 'grid' | 'list']
  /** Every filter off (the search stays). */
  clear: []
}>()

const layouts = computed(() => [
  { value: 'grid' as const, label: t('collection.view.grid'), icon: LayoutGrid },
  { value: 'list' as const, label: t('collection.view.list'), icon: List },
])
const sides = computed(() => [
  { value: 'obverse' as ImageType, label: t('common.obverse'), icon: Square },
  { value: 'reverse' as ImageType, label: t('common.reverse'), icon: Square },
])
</script>
