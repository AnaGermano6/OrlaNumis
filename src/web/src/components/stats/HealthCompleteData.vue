<template>
  <section id="completar-dados" class="card scroll-mt-20" aria-labelledby="health-complete-title" data-testid="health-complete-data">
    <h2 id="health-complete-title" class="m-0 text-lg">{{ t('stats.completeData.title') }}</h2>
    <p class="m-0 mt-1 text-body text-text-secondary">{{ t('stats.completeData.intro') }}</p>
    <!-- On a narrow screen, one menu of every tab, by part of the score. -->
    <label class="mt-3 mb-4 block md:hidden">
      <span class="sr-only">{{ t('stats.completeData.tabs') }}</span>
      <select v-model="tab" class="form-select" data-testid="complete-menu">
        <optgroup v-for="part in parts" :key="part.id" :label="part.label">
          <option v-for="item in part.tabs" :key="item.id" :value="item.id">{{ item.label }}</option>
        </optgroup>
      </select>
    </label>
    <!-- Wider, the parts, then the tabs of the one shown. -->
    <div class="hidden md:block">
      <div v-if="parts.length > 1" class="mt-3 flex flex-wrap gap-2" role="group" :aria-label="t('stats.completeData.parts')">
        <BaseChip v-for="part in parts" :key="part.id" :active="part.id === shownPart" :data-testid="`complete-part-${part.id}`" @click="openPart(part.id)">
          {{ part.label }}
        </BaseChip>
      </div>
      <AppTabs v-model="tab" class="mt-3 mb-4" :tabs="partTabs" id-prefix="complete" :label="t('stats.completeData.tabs')" />
    </div>
    <div :id="`complete-panel-${tab}`" role="tabpanel" :aria-labelledby="`complete-tab-${tab}`">
      <ThemeSuggestionsPanel v-if="tab === 'themes'" ref="panel" @changed="changed" />
      <MonetarySystemSuggestionsPanel v-else-if="tab === 'monetarySystems'" ref="panel" @changed="changed" />
      <MintSuggestionsPanel v-else-if="tab === 'mints'" ref="panel" @changed="changed" />
      <FieldSuggestionsPanel v-else-if="field" :key="field" ref="panel" :field="field" @changed="changed" />
      <GradeBulkPanel v-else-if="tab === 'grades'" ref="panel" @changed="changed" @open-tab="tab = $event" />
      <CoherencePanel v-else-if="tab === 'coherence'" ref="panel" />
      <PhotoSuggestionsPanel v-else-if="tab === 'photos' || tab === 'photoSides'" :key="tab" ref="panel" :kind="tab === 'photos' ? 'none' : 'oneSide'" @changed="changed" />
      <ValueSuggestionsPanel v-else :key="tab" ref="panel" :kind="tab === 'values' ? 'missing' : 'stale'" @open-tab="tab = $event" @changed="changed" />
    </div>
  </section>
</template>

<script setup lang="ts">
// Saúde's section below the diagnosis: help with what many coins and
// banknotes lack, one tab per thing the health check finds missing (but the
// AI's analysis): themes,
// monetary systems and mints proposed, face values, countries, materials and
// places on the map from the cached Numista types, a grade for many at once,
// photos from official sources and Numista, values from Numista's prices;
// and what does not agree in the items, to correct (Coerência).
// The first three tabs are always there; another only while some item lacks
// what it completes, or has something to correct (or when asked for). Each
// tab tells how many lack it. A
// tab's list is asked for when it is shown; a change made in one counts
// them again, and Saúde's score with them. The tabs go by part of the score
// (metadata, images, valuation): on a wider screen the parts, then the tabs
// of the one shown; on a narrow one, a menu of them all.
import { computed, onMounted, ref } from 'vue'
import { getCoherenceChecks, getCoinHealthList } from '@/api/client'
import AppTabs from '@/components/AppTabs.vue'
import BaseChip from '@/components/ui/BaseChip.vue'
import CoherencePanel from '@/components/stats/CoherencePanel.vue'
import FieldSuggestionsPanel, { type SuggestedField } from '@/components/stats/FieldSuggestionsPanel.vue'
import GradeBulkPanel from '@/components/stats/GradeBulkPanel.vue'
import MintSuggestionsPanel from '@/components/stats/MintSuggestionsPanel.vue'
import MonetarySystemSuggestionsPanel from '@/components/stats/MonetarySystemSuggestionsPanel.vue'
import PhotoSuggestionsPanel from '@/components/stats/PhotoSuggestionsPanel.vue'
import ThemeSuggestionsPanel from '@/components/stats/ThemeSuggestionsPanel.vue'
import ValueSuggestionsPanel from '@/components/stats/ValueSuggestionsPanel.vue'
import { t, type MessageKey } from '@/i18n'
import {
  COMPLETE_DATA_PARTS, COMPLETE_DATA_TABS, COMPLETE_DATA_TABS_OF_PART, COMPLETE_DATA_TAB_OF, UNSCORED_TABS,
  completeDataPartOf, type CompleteDataPart, type CompleteDataTab,
} from '@/utils/completeData'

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
  coherence: 'stats.completeData.coherence',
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
  const [health, coherence] = await Promise.allSettled([
    getCoinHealthList({ scope: 'priority', page: 1, limit: 1 }),
    getCoherenceChecks(),
  ])
  // Without the health check, the counts as they were; every tab, the first time.
  if (health.status === 'rejected') return
  const counts = new Map<CompleteDataTab, number>()
  for (const facet of health.value.data.facets?.missing ?? []) {
    const lackingTab = COMPLETE_DATA_TAB_OF[facet.value]
    if (lackingTab && facet.count > 0) counts.set(lackingTab, facet.count)
  }
  // The items with something to correct (kept as it was when not known).
  const toCorrect = coherence.status === 'fulfilled' ? coherence.value.data.items?.length ?? 0 : lacking.value?.get('coherence') ?? 0
  if (toCorrect > 0) counts.set('coherence', toCorrect)
  lacking.value = counts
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

/**
 * Where to complete a part of the score: its first tab with items lacking
 * what lowers the score, else lacking anything (a theme), else its first
 * that counts. None for the AI's analyses.
 */
function firstLacking(part: string): CompleteDataTab | null {
  if (!(COMPLETE_DATA_PARTS as readonly string[]).includes(part)) return null
  const ofPart = COMPLETE_DATA_TABS_OF_PART[part as CompleteDataPart]
  const lacks = (id: CompleteDataTab) => (lacking.value?.get(id) ?? 0) > 0
  const scored = (id: CompleteDataTab) => !UNSCORED_TABS.includes(id)
  return ofPart.find((id) => lacks(id) && scored(id)) ?? ofPart.find(lacks) ?? ofPart.find(scored)!
}

// The tabs by part of the score, the parts with none shown left out.
const PART_LABELS: Record<CompleteDataPart, MessageKey> = {
  metadata: 'health.dimensions.metadata',
  images: 'health.dimensions.images',
  valuation: 'health.dimensions.valuation',
}
const parts = computed(() => COMPLETE_DATA_PARTS
  .map((id) => ({ id, label: t(PART_LABELS[id]), tabs: tabs.value.filter((item) => completeDataPartOf(item.id) === id) }))
  .filter((part) => part.tabs.length))
const shownPart = computed(() => completeDataPartOf(tab.value))
const partTabs = computed(() => parts.value.find((part) => part.id === shownPart.value)?.tabs ?? [])

function openPart(part: CompleteDataPart) {
  if (part !== shownPart.value) tab.value = firstLacking(part)!
}

defineExpose({ loaded, firstLacking, count })
</script>
