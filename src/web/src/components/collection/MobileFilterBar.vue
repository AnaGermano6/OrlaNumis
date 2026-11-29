<template>
  <!-- A search going on: said above the list, to clear it. -->
  <div v-if="search !== undefined && search" class="mb-3 flex" data-testid="gallery-search-active">
    <span class="inline-flex min-w-0 max-w-full items-center gap-1.5 rounded-full border border-gold bg-[var(--accent-gold-dim)] py-1 pr-1 pl-3 text-body text-gold">
      <Search :size="14" class="shrink-0" aria-hidden="true" />
      <span class="truncate">{{ search }}</span>
      <button
        type="button"
        class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full transition-colors hover:bg-gold-glow focus-visible:outline-2 focus-visible:outline-gold"
        :aria-label="t('collection.menu.clearSearch')"
        :title="t('collection.menu.clearSearch')"
        data-testid="gallery-search-clear"
        @click="$emit('update:search', '')"
      >
        <X :size="14" aria-hidden="true" />
      </button>
    </span>
  </div>

  <!-- Floating at the bottom right, above the agent's button (when there is
       one) and below the app's "+": the search with the filters. -->
  <Teleport to="body">
    <div
      v-if="!bulkSelectActive && !overlayOpen"
      class="fixed right-[calc(24px+env(safe-area-inset-right))] z-(--z-fab) flex flex-col items-center gap-3"
      :class="aiAvailable ? 'bottom-[calc(88px+env(safe-area-inset-bottom))]' : 'bottom-[calc(24px+env(safe-area-inset-bottom))]'"
      data-testid="gallery-fabs"
    >
      <button
        type="button"
        :class="FAB"
        :aria-label="searchLabel"
        :title="searchLabel"
        :aria-expanded="menuOpen"
        data-testid="gallery-filters-button"
        @click="$emit('update:menuOpen', true)"
      >
        <Search :size="22" aria-hidden="true" />
        <span
          v-if="activeFilters"
          class="absolute -top-1 -right-1 flex h-5 min-w-5 items-center justify-center rounded-full bg-gold px-1 text-sm font-semibold text-surface"
          aria-hidden="true"
          data-testid="gallery-filters-count"
        >{{ activeFilters }}</span>
      </button>
    </div>
  </Teleport>

  <BaseModal :open="menuOpen" :aria-labelledby="titleId" :padded="false" testid="gallery-filters" @close="$emit('update:menuOpen', false)">
    <div class="flex items-center justify-between gap-3 border-b border-border-subtle px-5 py-3">
      <h2 :id="titleId" class="m-0 text-md text-heading">{{ title ?? t('collection.menu.filters') }}</h2>
      <button
        type="button"
        class="inline-flex h-9 w-9 items-center justify-center rounded-sm text-text-muted transition-colors hover:bg-white/5 hover:text-text-primary"
        :aria-label="t('common.close')"
        @click="$emit('update:menuOpen', false)"
      >
        <X :size="20" />
      </button>
    </div>

    <div class="flex flex-col gap-4 px-5 py-4">
      <SearchBar v-if="search !== undefined" class="!max-w-none" box :model-value="search" :placeholder="placeholder" data-testid="gallery-search" @update:model-value="$emit('update:search', $event)" />
      <slot />
    </div>

    <!-- Every filter off at once (while one is on), and back to the list,
         saying how many the search and filters keep. -->
    <div class="sticky bottom-0 mt-auto flex gap-3 border-t border-border-subtle bg-card px-5 py-3">
      <button
        type="button"
        class="btn btn-secondary shrink-0 justify-center disabled:!cursor-default disabled:opacity-40"
        :disabled="!activeFilters"
        data-testid="gallery-filters-clear"
        @click="$emit('clear')"
      >
        {{ t('common.clearFilters') }}
      </button>
      <button type="button" class="btn btn-primary min-w-0 flex-1 justify-center" data-testid="gallery-filters-done" @click="$emit('update:menuOpen', false)">
        {{ doneLabel }}
      </button>
    </div>
  </BaseModal>
</template>

<script setup lang="ts">
// A page's search on a phone (the coins' and the banknotes' galleries; the
// map's options, without a search): a floating button at the bottom right,
// between the agent's and the app's "+" (see useFloatingButtons), opening
// the search with the filters and view options (the default slot) in a
// sheet, showing how many filters are on, with a button turning them all
// off; a search going on is said above the list, to clear it.
import { computed, useId } from 'vue'
import SearchBar from '@/components/SearchBar.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import { Search, X } from 'lucide-vue-next'
import { useAiAvailability } from '@/composables/useAiAvailability'
import { useBulkSelect } from '@/composables/useBulkSelect'
import { useFloatingSearch } from '@/composables/useFloatingButtons'
import { overlayOpen } from '@/composables/useOverlayLayer'
import { t } from '@/i18n'

const props = withDefaults(defineProps<{
  /** The search; none for a page without one (the map). */
  search?: string
  menuOpen: boolean
  /** The sheet's button back to the list, e.g. "Show 26 coins". */
  doneLabel: string
  placeholder?: string
  /** How many filters are on, shown on the search's button. */
  activeFilters?: number
  /** The sheet's and the button's name, for a page without a search ("Opções do mapa"). */
  title?: string
}>(), { search: undefined, placeholder: undefined, activeFilters: 0, title: undefined })

defineEmits<{
  'update:search': [value: string]
  'update:menuOpen': [value: boolean]
  /** Every filter off (the search stays). */
  clear: []
}>()

// As the agent's button, which sits below them when the AI can be used.
const FAB = 'relative flex h-[52px] w-[52px] items-center justify-center rounded-full border border-border-accent bg-card text-gold shadow-card no-underline focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2'

const { aiAvailable } = useAiAvailability()
useFloatingSearch()
// Hidden while pieces are being selected (their bar is at the bottom) and under a sheet.
const { bulkSelectActive } = useBulkSelect()

const titleId = useId()
const searchLabel = computed(() => {
  const name = props.title ?? t('collection.menu.openFilters')
  return props.activeFilters ? `${name} · ${t('collection.menu.activeFilters', { count: props.activeFilters })}` : name
})
</script>
