<template>
  <PullToRefresh :on-refresh="handleRefresh">
    <div class="container flex flex-col gap-6">
      <DesktopPageContext :title="t('nav.health')">
        <header class="page-header flex flex-nowrap items-center justify-between gap-4">
          <div>
            <p class="section-label">{{ t('stats.insights') }}</p>
            <h1>{{ t('nav.health') }}</h1>
            <p class="mt-[0.35rem] text-base text-text-secondary">{{ t('stats.healthIntro') }}</p>
          </div>
        </header>
        <template #desktop>
          <p class="text-base text-text-secondary">{{ t('stats.healthIntro') }}</p>
        </template>
      </DesktopPageContext>

      <div v-if="healthLoading" class="loading-overlay">
        <div class="spinner"></div>
      </div>

      <!-- The diagnosis, then help with what many lack, at once: one tab per thing missing. -->
      <section v-else-if="collectionHealth" class="flex flex-col gap-6">
        <HealthDiagnosis :summary="collectionHealth" @complete="completePart" />
        <HealthCompleteData ref="completeRef" v-model="completeTab" @changed="refreshAfterChange" />
      </section>

      <CollectionHealthEmptyState v-else />
    </div>
  </PullToRefresh>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useCoinsStore } from '@/stores/coins'
import PullToRefresh from '@/components/PullToRefresh.vue'
import HealthDiagnosis from '@/components/stats/HealthDiagnosis.vue'
import HealthCompleteData from '@/components/stats/HealthCompleteData.vue'
import CollectionHealthEmptyState from '@/components/stats/CollectionHealthEmptyState.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import { useBackFallback } from '@/composables/useBackNavigation'
import { t } from '@/i18n'
import { COMPLETE_DATA_TABS, type CompleteDataTab } from '@/utils/completeData'
import type { HealthChecklistDimension } from '@/types'

const store = useCoinsStore()
// The top bar's arrow: back to the statistics when Saúde was opened otherwise than from a page.
useBackFallback('/stats', () => t('stats.backToStats'))
const collectionHealth = computed(() => store.collectionHealth)
const healthLoading = computed(() => store.healthLoading)

const route = useRoute()
/** The tab ?complete= asks for (the old suggestion pages' addresses lead here with it), if one. */
function askedTab(): CompleteDataTab | null {
  const complete = route.query.complete
  return COMPLETE_DATA_TABS.find((tab) => tab === complete) ?? null
}
/** «Completar dados»'s tab. */
const completeTab = ref<CompleteDataTab>(askedTab() ?? 'themes')

function scrollToCompleteData() {
  document.getElementById('completar-dados')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
}

const completeRef = ref<InstanceType<typeof HealthCompleteData> | null>(null)

/** The section, at that tab (once its suggestions have come). */
function openCompleteData(tab: CompleteDataTab) {
  completeTab.value = tab
  scrollPending = true
  void nextTick(scrollIfAsked)
}

/** From a part of the diagnosis: its first tab with items lacking it. */
function completePart(part: HealthChecklistDimension) {
  const tab = completeRef.value?.firstLacking(part)
  if (tab) openCompleteData(tab)
}

// Opened for it: down to it once the health and the section's suggestions
// show (before, the page would be too short to bring it up). The page may
// be open already: another ?complete= changes the tab too.
let scrollPending = askedTab() !== null
const readyToScroll = () => !!collectionHealth.value && completeRef.value?.loaded === true
function scrollIfAsked() {
  if (!scrollPending || !readyToScroll()) return
  scrollPending = false
  scrollToCompleteData()
}
watch(() => route.query.complete, () => {
  const tab = askedTab()
  if (!tab) return
  completeTab.value = tab
  scrollPending = true
  void nextTick(scrollIfAsked)
})
watch(readyToScroll, scrollIfAsked, { immediate: true, flush: 'post' })

// Something was completed below: the score again, without the page's
// spinner (which would take the section away).
function refreshAfterChange() {
  store.fetchCollectionHealth({ silent: true }).catch(() => {})
}

async function handleRefresh() {
  await Promise.all([store.fetchCollectionHealth().catch(() => {}), completeRef.value?.count()])
}

onMounted(() => {
  store.fetchCollectionHealth().catch(() => {})
})
</script>
