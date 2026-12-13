<template>
  <!-- A filter in use, as a chip in a field, taken off with its cross. -->
  <div class="flex min-h-11 min-w-0 items-center gap-2 rounded-md border border-border-subtle bg-input py-1.5 pl-2 pr-1.5">
    <span class="flex min-w-0 items-center gap-1.5 rounded-md bg-gold-dim px-3 py-1 text-body text-text-primary">
      <CountryFlag v-if="country" :country="country" class="shrink-0" />
      <span class="min-w-0 truncate">{{ label }}</span>
    </span>
    <button
      type="button"
      class="ml-auto inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-text-secondary transition-colors hover:bg-card-hover hover:text-text-primary focus-visible:outline-2 focus-visible:outline-gold"
      :aria-label="removeLabel"
      :title="removeLabel"
      @click="$emit('remove')"
    >
      <X :size="16" aria-hidden="true" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { X } from 'lucide-vue-next'
import CountryFlag from '@/components/CountryFlag.vue'

defineProps<{
  label: string
  removeLabel: string
  /** A country whose flag goes before the label (a chosen country's chip). */
  country?: string
}>()
defineEmits<{ remove: [] }>()
</script>
