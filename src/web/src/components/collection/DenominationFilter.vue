<template>
  <CountrySelect
    :model-value="modelValue"
    :options="options"
    :label="t('collection.menu.denomination')"
    data-testid="denomination-filter"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup lang="ts">
// The gallery's face value filter: the collection's face values by unit,
// alphabetically, and amount, the smallest first (1, 2, 2½, 5, 10 Euro
// together; the server orders them), with how many coins have each. A typed
// letter finds a unit ("e" the first Escudo, "eu" the first Euro), a number
// an amount.
import { computed } from 'vue'
import type { CoinDenominationCount } from '@/api/client'
import CountrySelect, { type CountrySelectOption } from '@/components/CountrySelect.vue'
import { t } from '@/i18n'

const props = defineProps<{ modelValue: string; denominations: CoinDenominationCount[] }>()
defineEmits<{ 'update:modelValue': [value: string] }>()

/** A face value without its amount: "Euro" of "2½ Euro", "Penny" of "1/2 Penny". */
function unitOf(denomination: string): string {
  return denomination.replace(/^[\d\s.,/½¼¾]+/u, '')
}

const options = computed<CountrySelectOption[]>(() => [
  { value: '', label: t('collection.allDenominations') },
  ...props.denominations.map((option) => ({
    value: option.denomination,
    label: `${option.denomination} (${option.count})`,
    match: unitOf(option.denomination),
  })),
])
</script>
