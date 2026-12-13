<template>
  <!-- Values that coins still have but the list above no longer offers. -->
  <div v-if="stranded.length > 0" class="mt-3 grid gap-2" data-testid="coin-option-moves">
    <div
      v-for="item in stranded"
      :key="item.value"
      class="grid gap-2 rounded-md border border-status-warning-border bg-status-warning-bg p-3 sm:grid-cols-[minmax(0,1fr)_minmax(12rem,16rem)] sm:items-center"
    >
      <label :for="`${idPrefix}-move-${item.value}`" class="text-body text-text-primary">
        {{ t('admin.properties.stranded', { value: item.value, count: item.count }) }}
      </label>
      <select
        :id="`${idPrefix}-move-${item.value}`"
        class="form-select"
        :value="targetKey(modelValue[item.value])"
        :data-testid="`${idPrefix}-move-${item.value}`"
        @change="choose(item.value, ($event.target as HTMLSelectElement).value)"
      >
        <option :value="KEEP">{{ t('admin.properties.keepValue') }}</option>
        <option v-for="option in options" :key="option" :value="`to:${option}`">{{ t('admin.properties.moveTo', { value: option }) }}</option>
        <option v-if="allowUnset" value="to:">{{ t('admin.properties.moveTo', { value: unsetLabel ?? t('coinForm.eraUnspecified') }) }}</option>
      </select>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { CoinPropertyCount } from '@/api/client'
import { t } from '@/i18n'

const props = defineProps<{
  /** Values in use that the list no longer has. */
  stranded: CoinPropertyCount[]
  /** The options in the list now. */
  options: string[]
  /** Offer leaving the value unset (the era may be unspecified). */
  allowUnset?: boolean
  /** What an unset value is called ("Unspecified" when not given). */
  unsetLabel?: string
  /** Where each value's coins go; null keeps them as they are. */
  modelValue: Record<string, string | null>
  idPrefix: string
}>()

const emit = defineEmits<{ 'update:modelValue': [value: Record<string, string | null>] }>()

const KEEP = 'keep'

function targetKey(target: string | null | undefined): string {
  return target == null ? KEEP : `to:${target}`
}

function choose(value: string, key: string) {
  emit('update:modelValue', { ...props.modelValue, [value]: key === KEEP ? null : key.slice(3) })
}
</script>
