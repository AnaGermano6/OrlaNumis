<template>
  <select v-model="value" class="form-select" data-testid="coin-theme">
    <option value="">{{ t('coinFields.noTheme') }}</option>
    <option v-for="theme in options" :key="theme" :value="theme">{{ themeLabel(theme) }}</option>
  </select>
</template>

<script setup lang="ts">
// A coin's or banknote's theme: none, or one of Admin › Propriedades' themes.
// A theme the list no longer has stays a choice while the coin has it.
import { computed, onMounted } from 'vue'
import { t } from '@/i18n'
import { coinVocabulary, loadCoinVocabulary, themeLabel } from '@/i18n/coinVocabulary'

const model = defineModel<string | null | undefined>()

const value = computed({
  get: () => model.value ?? '',
  set: (theme: string) => { model.value = theme },
})

const options = computed(() => {
  const current = value.value.trim()
  const themes = coinVocabulary.themes
  return current && !themes.some(theme => theme.toLowerCase() === current.toLowerCase()) ? [current, ...themes] : themes
})

onMounted(() => {
  if (!coinVocabulary.loaded) void loadCoinVocabulary()
})
</script>
