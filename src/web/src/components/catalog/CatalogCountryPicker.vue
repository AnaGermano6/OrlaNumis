<template>
  <div class="relative flex min-w-0 flex-col gap-1">
    <label class="form-label" for="catalog-country">{{ t('catalog.country') }}</label>
    <!-- The country chosen, as a chip in the field, with its cross. -->
    <CatalogFilterChip v-if="modelValue" :label="modelValue.name" :remove-label="t('catalog.clearCountry')" data-testid="catalog-country-chosen" @remove="$emit('update:modelValue', null)" />
    <template v-else>
      <input
        id="catalog-country"
        v-model="countryQuery"
        class="form-input"
        type="text"
        autocomplete="off"
        role="combobox"
        aria-autocomplete="list"
        aria-controls="catalog-country-options"
        :aria-expanded="suggestionsOpen"
        :aria-activedescendant="suggestionsOpen && activeSuggestion >= 0 ? `catalog-country-${activeSuggestion}` : undefined"
        :placeholder="t('catalog.countryPlaceholder')"
        @input="onCountryInput"
        @keydown.down.prevent="moveSuggestion(1)"
        @keydown.up.prevent="moveSuggestion(-1)"
        @keydown.enter="onCountryEnter"
        @keydown.escape="suggestionsOpen = false"
        @blur="suggestionsOpen = false"
      />
      <ul
        v-if="suggestionsOpen"
        id="catalog-country-options"
        role="listbox"
        class="absolute left-0 right-0 top-full z-20 m-0 mt-1 max-h-64 list-none overflow-y-auto rounded-sm border border-border-subtle bg-card p-1 shadow-lg"
      >
        <li
          v-for="(issuer, index) in suggestions"
          :id="`catalog-country-${index}`"
          :key="issuer.code"
          role="option"
          :aria-selected="index === activeSuggestion"
          class="cursor-pointer rounded-sm px-2 py-1.5 text-body"
          :class="index === activeSuggestion ? 'bg-gold-glow text-text-primary' : 'text-text-primary hover:bg-card-hover'"
          @mousedown.prevent="chooseCountry(issuer)"
        >
          {{ issuer.name }}<span v-if="issuer.parent" class="text-text-muted"> · {{ issuer.parent }}</span>
        </li>
      </ul>
      <p v-if="countryMessage" class="m-0 text-chip text-text-muted">{{ countryMessage }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
// The country (Numista's issuer) of a catalogue search, found as it is typed.
import { onBeforeUnmount, ref } from 'vue'
import { searchNumistaIssuers, type NumistaCatalogIssuer } from '@/api/client'
import CatalogFilterChip from '@/components/catalog/CatalogFilterChip.vue'
import { t } from '@/i18n'
import { numistaLang } from '@/utils/numistaCatalog'
import { numistaStatusMessage } from '@/utils/numistaMarketValue'

defineProps<{ modelValue: NumistaCatalogIssuer | null }>()
const emit = defineEmits<{ 'update:modelValue': [issuer: NumistaCatalogIssuer | null] }>()

const countryQuery = ref('')
const suggestions = ref<NumistaCatalogIssuer[]>([])
const suggestionsOpen = ref(false)
const activeSuggestion = ref(-1)
const countryMessage = ref('')
let countryTimer: ReturnType<typeof setTimeout> | undefined
let countrySeq = 0

function onCountryInput() {
  clearTimeout(countryTimer)
  countryMessage.value = ''
  const text = countryQuery.value.trim()
  if (text.length < 2) {
    suggestions.value = []
    suggestionsOpen.value = false
    return
  }
  countryTimer = setTimeout(() => void loadCountries(text), 250)
}

async function loadCountries(text: string) {
  const seq = ++countrySeq
  try {
    const res = await searchNumistaIssuers(text, numistaLang())
    if (seq !== countrySeq) return
    if (res.data.status !== 'ok') {
      countryMessage.value = numistaStatusMessage(res.data.status)
      suggestions.value = []
    } else {
      suggestions.value = res.data.issuers
      countryMessage.value = res.data.issuers.length ? '' : t('catalog.noCountries')
    }
  } catch {
    if (seq === countrySeq) suggestions.value = []
  }
  activeSuggestion.value = suggestions.value.length ? 0 : -1
  suggestionsOpen.value = suggestions.value.length > 0
}

function moveSuggestion(step: number) {
  if (!suggestions.value.length) return
  suggestionsOpen.value = true
  activeSuggestion.value = (activeSuggestion.value + step + suggestions.value.length) % suggestions.value.length
}

function onCountryEnter(event: KeyboardEvent) {
  const issuer = suggestions.value[activeSuggestion.value]
  if (suggestionsOpen.value && issuer) {
    event.preventDefault()
    chooseCountry(issuer)
  }
}

function chooseCountry(issuer: NumistaCatalogIssuer) {
  emit('update:modelValue', issuer)
  countryQuery.value = ''
  suggestions.value = []
  suggestionsOpen.value = false
}

onBeforeUnmount(() => clearTimeout(countryTimer))
</script>
