<template>
  <!-- A coin of the grid: its image (or its value when the ECB shows none),
       a tick when the collection has it (a heart when the wishlist has),
       faded when the filters set it aside. -->
  <button
    type="button"
    class="@container relative flex aspect-square w-full cursor-pointer items-center justify-center rounded-md border bg-card p-[6%] transition-[opacity,border-color] hover:border-gold focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
    :class="[owned ? 'border-gold' : 'border-border-subtle', faded ? 'opacity-25' : '']"
    :aria-label="label"
    :title="label"
    data-testid="euro-grid-coin"
    :data-owned="owned"
    :data-faded="faded"
  >
    <img v-if="imageUrl" :src="imageUrl" alt="" loading="lazy" decoding="async" class="h-full w-full object-contain" />
    <span
      v-else
      class="flex aspect-square w-4/5 items-center justify-center rounded-full border border-dashed border-border-accent text-center text-[clamp(0.5rem,20cqw,0.8125rem)] leading-tight text-text-secondary"
      :title="t('sets.euroGrid.noImage')"
    >{{ placeholder }}</span>
    <span
      v-if="owned"
      class="absolute -top-1 -right-1 flex h-[clamp(0.875rem,30cqw,1.25rem)] w-[clamp(0.875rem,30cqw,1.25rem)] items-center justify-center rounded-full bg-gold text-surface shadow-card"
      aria-hidden="true"
      data-testid="euro-grid-owned"
    >
      <Check :size="12" :stroke-width="3" />
    </span>
    <span
      v-else-if="wished"
      class="absolute -top-1 -right-1 flex h-[clamp(0.875rem,30cqw,1.25rem)] w-[clamp(0.875rem,30cqw,1.25rem)] items-center justify-center rounded-full border border-border-accent bg-card text-loss shadow-card"
      aria-hidden="true"
      data-testid="euro-grid-wished"
    >
      <Heart :size="11" class="fill-current" />
    </span>
  </button>
</template>

<script setup lang="ts">
// One coin of the euro grid; a tap shows it (the parent listens to the click).
import { Check, Heart } from 'lucide-vue-next'
import { t } from '@/i18n'

defineProps<{
  /** The ECB's image; none shows the placeholder. */
  imageUrl?: string
  /** What the placeholder says: the value ("1 €"). */
  placeholder: string
  /** Its name for a screen reader and the tooltip: value, country, years, whether it is had. */
  label: string
  owned: boolean
  /** On the wishlist. */
  wished?: boolean
  faded: boolean
}>()
</script>
