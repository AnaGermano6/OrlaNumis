<template>
  <!-- One value (a grade, a theme) for every item selected, or none. -->
  <BaseModal :open="open" :aria-label="title" max-width="md:max-w-[360px]" @close="$emit('close')">
    <h3 class="mb-3 text-base text-heading">{{ title }}</h3>
    <div class="flex max-h-[320px] flex-col gap-1.5 overflow-y-auto" data-testid="bulk-value-options">
      <button
        v-for="option in options"
        :key="option.value"
        type="button"
        class="rounded-sm border border-border-subtle bg-surface px-3 py-2 text-left text-body text-text-primary transition-colors hover:border-gold hover:text-gold"
        :data-testid="`bulk-value-${option.value}`"
        @click="$emit('select', option.value)"
      >
        {{ option.label }}
      </button>
      <button
        type="button"
        class="rounded-sm border border-dashed border-border-subtle px-3 py-2 text-left text-body text-text-secondary transition-colors hover:border-gold hover:text-gold"
        data-testid="bulk-value-none"
        @click="$emit('select', '')"
      >
        {{ unsetLabel }}
      </button>
    </div>
    <button type="button" class="btn btn-secondary btn-sm mt-3" @click="$emit('close')">{{ t('common.cancel') }}</button>
  </BaseModal>
</template>

<script setup lang="ts">
import { t } from '@/i18n'
import BaseModal from '@/components/ui/BaseModal.vue'

defineProps<{
  open: boolean
  title: string
  options: { value: string; label: string }[]
  /** The choice that takes the value away ("Sem grau"). */
  unsetLabel: string
}>()

defineEmits<{
  select: [value: string]
  close: []
}>()
</script>
