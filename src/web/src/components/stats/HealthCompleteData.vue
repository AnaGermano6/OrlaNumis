<template>
  <section id="completar-dados" class="card scroll-mt-20" aria-labelledby="health-complete-title" data-testid="health-complete-data">
    <h2 id="health-complete-title" class="m-0 text-lg">{{ t('stats.completeData.title') }}</h2>
    <p class="m-0 mt-1 text-body text-text-secondary">{{ t('stats.completeData.intro') }}</p>
    <AppTabs v-model="tab" class="mt-3 mb-4" :tabs="tabs" id-prefix="complete" :label="t('stats.completeData.tabs')" />
    <div :id="`complete-panel-${tab}`" role="tabpanel" :aria-labelledby="`complete-tab-${tab}`">
      <ThemeSuggestionsPanel v-if="tab === 'themes'" ref="panel" />
      <MonetarySystemSuggestionsPanel v-else-if="tab === 'monetarySystems'" ref="panel" />
      <MintSuggestionsPanel v-else ref="panel" />
    </div>
  </section>
</template>

<script setup lang="ts">
// Saúde's last section: proposals for what many coins and banknotes lack,
// one tab each (themes, monetary systems, mints), applied at once. A tab's
// suggestions are asked for when it is shown.
import { computed, ref } from 'vue'
import AppTabs from '@/components/AppTabs.vue'
import MintSuggestionsPanel from '@/components/stats/MintSuggestionsPanel.vue'
import MonetarySystemSuggestionsPanel from '@/components/stats/MonetarySystemSuggestionsPanel.vue'
import ThemeSuggestionsPanel from '@/components/stats/ThemeSuggestionsPanel.vue'
import { t } from '@/i18n'

/** «Completar dados»'s tabs. */
export type CompleteDataTab = 'themes' | 'monetarySystems' | 'mints'

const tab = defineModel<CompleteDataTab>({ default: 'themes' })

// The shown tab's suggestions have come (or failed): the page waits for them
// before going down to the section, as they make it as long as it is.
const panel = ref<{ loading: boolean } | null>(null)
const loaded = computed(() => panel.value?.loading === false)
defineExpose({ loaded })

const tabs = computed(() => [
  { id: 'themes' as const, label: t('stats.completeData.themes') },
  { id: 'monetarySystems' as const, label: t('stats.completeData.monetarySystems') },
  { id: 'mints' as const, label: t('stats.completeData.mints') },
])
</script>
