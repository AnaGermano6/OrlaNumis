<template>
  <section id="completar-dados" class="card scroll-mt-20" aria-labelledby="health-complete-title" data-testid="health-complete-data">
    <h2 id="health-complete-title" class="m-0 text-lg">{{ t('stats.completeData.title') }}</h2>
    <p class="m-0 mt-1 text-body text-text-secondary">{{ t('stats.completeData.intro') }}</p>
    <AppTabs v-model="tab" class="mt-3 mb-4" :tabs="tabs" id-prefix="complete" :label="t('stats.completeData.tabs')" />
    <div :id="`complete-panel-${tab}`" role="tabpanel" :aria-labelledby="`complete-tab-${tab}`">
      <ThemeSuggestionsPanel v-if="tab === 'themes'" ref="panel" @changed="changed" />
      <MonetarySystemSuggestionsPanel v-else-if="tab === 'monetarySystems'" ref="panel" @changed="changed" />
      <MintSuggestionsPanel v-else-if="tab === 'mints'" ref="panel" @changed="changed" />
      <FieldSuggestionsPanel v-else-if="field" :key="field" ref="panel" :field="field" @changed="changed" />
      <GradeBulkPanel v-else-if="tab === 'grades'" ref="panel" @changed="changed" @open-tab="tab = $event" />
      <PhotoSuggestionsPanel v-else-if="tab === 'photos' || tab === 'photoSides'" :key="tab" ref="panel" :kind="tab === 'photos' ? 'none' : 'oneSide'" @changed="changed" />
      <ValueSuggestionsPanel v-else :key="tab" ref="panel" :kind="tab === 'values' ? 'missing' : 'stale'" @open-tab="tab = $event" @changed="changed" />
    </div>
  </section>
</template>

<script setup lang="ts">
// Saúde's last section: help with what many coins and banknotes lack, one
// tab per item of the priorities' «Tudo o que falta» (but the AI's): themes,
// monetary systems and mints proposed, face values, countries, materials and
// places on the map from the cached Numista types, a grade for many at once,
// photos from official sources and Numista, values from Numista's prices.
// The first three tabs are always there; another only while some item lacks
// what it completes (or when asked for). Each tab tells how many lack it. A
// tab's list is asked for when it is shown; a change made in one counts
// them again, and Saúde's score with them.
import { computed, onMounted, ref } from 'vue'
import { getCoinHealthList } from '@/api/client'
import AppTabs from '@/components/AppTabs.vue'
import FieldSuggestionsPanel, { type SuggestedField } from '@/components/stats/FieldSuggestionsPanel.vue'
import GradeBulkPanel from '@/components/stats/GradeBulkPanel.vue'
import MintSuggestionsPanel from '@/components/stats/MintSuggestionsPanel.vue'
import MonetarySystemSuggestionsPanel from '@/components/stats/MonetarySystemSuggestionsPanel.vue'
import PhotoSuggestionsPanel from '@/components/stats/PhotoSuggestionsPanel.vue'
import ThemeSuggestionsPanel from '@/components/stats/ThemeSuggestionsPanel.vue'
import ValueSuggestionsPanel from '@/components/stats/ValueSuggestionsPanel.vue'
import { t, type MessageKey } from '@/i18n'
import { COMPLETE_DATA_TABS, COMPLETE_DATA_TAB_OF, type CompleteDataTab } from '@/utils/completeData'

export type { CompleteDataTab } from '@/utils/completeData'

const LABELS: Record<CompleteDataTab, MessageKey> = {
  themes: 'stats.completeData.themes',
  monetarySystems: 'stats.completeData.monetarySystems',
  mints: 'stats.completeData.mints',
  mintLocations: 'stats.completeData.mintLocations',
  faceValues: 'stats.completeData.faceValues',
  countries: 'stats.completeData.countries',
  materials: 'stats.completeData.materials',
  grades: 'stats.completeData.grades',
  photos: 'stats.completeData.photos',
  photoSides: 'stats.completeData.photoSides',
  values: 'stats.completeData.values',
  staleValues: 'stats.completeData.staleValues',
}
const ALWAYS: CompleteDataTab[] = ['themes', 'monetarySystems', 'mints']
const FIELDS: Partial<Record<CompleteDataTab, SuggestedField>> = {
  mintLocations: 'mintLocation',
  faceValues: 'denomination',
  countries: 'country',
  materials: 'material',
}

const tab = defineModel<CompleteDataTab>({ default: 'themes' })
const field = computed(() => FIELDS[tab.value])
const emit = defineEmits<{ changed: [] }>()

// How many items lack what each tab completes, from the health check of the
// whole collection; null while that is not known (then every tab shows).
const lacking = ref<Map<CompleteDataTab, number> | null>(null)

async function count() {
  try {
    const { data } = await getCoinHealthList({ scope: 'priority', page: 1, limit: 1 })
    const counts = new Map<CompleteDataTab, number>()
    for (const facet of data.facets?.missing ?? []) {
      const lackingTab = COMPLETE_DATA_TAB_OF[facet.value]
      if (lackingTab && facet.count > 0) counts.set(lackingTab, facet.count)
    }
    lacking.value = counts
  } catch {
    // The counts as they were; every tab, the first time.
  }
}

onMounted(count)

// A tab's change (or its undoing): counted again, and Saúde's score.
function changed() {
  void count()
  emit('changed')
}

const tabs = computed(() =>
  COMPLETE_DATA_TABS
    .filter((id) => ALWAYS.includes(id) || id === tab.value || !lacking.value || lacking.value.has(id))
    .map((id) => {
      const missing = lacking.value?.get(id) ?? 0
      return { id, label: missing ? `${t(LABELS[id])} (${missing})` : t(LABELS[id]) }
    }),
)

// The shown tab's list has come (or failed): the page waits for it before
// going down to the section, as it makes it as long as it is.
const panel = ref<{ loading: boolean } | null>(null)
const loaded = computed(() => panel.value?.loading === false)
defineExpose({ loaded })
</script>
