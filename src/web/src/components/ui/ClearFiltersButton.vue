<template>
  <button type="button" class="btn btn-ghost btn-sm shrink-0 whitespace-nowrap" data-testid="clear-filters" @click="$emit('clear')">
    <X :size="14" aria-hidden="true" /> {{ t('common.clearFilters') }}
  </button>
</template>

<script setup lang="ts">
// Clears every filter a section has on at once (not its search, its order
// or how it shows): beside the filters, shown while one of them is on.
import { X } from 'lucide-vue-next'
import { t } from '@/i18n'

defineEmits<{ clear: [] }>()
</script>
