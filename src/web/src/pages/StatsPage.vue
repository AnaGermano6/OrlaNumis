<template>
  <PullToRefresh :on-refresh="handleRefresh">
    <div class="container flex flex-col gap-6">
      <DesktopPageContext :title="t('nav.stats')">
        <header class="page-header mb-0">
          <h1>{{ t('nav.stats') }}</h1>
        </header>
      </DesktopPageContext>

      <!-- The whole collection, its coins and its banknotes, each in a tab. -->
      <CollectionOverviewTabs ref="overviewRef" />
    </div>
  </PullToRefresh>
</template>

<script setup lang="ts">
// Statistics: the whole collection, its coins and its banknotes, each in a
// tab — their numbers, condition, highlights and what they are made of; the
// coins' tab also their gold, silver and other materials and how much of the
// euro coins the collection has.
import { ref } from 'vue'
import PullToRefresh from '@/components/PullToRefresh.vue'
import CollectionOverviewTabs from '@/components/collection/CollectionOverviewTabs.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import { t } from '@/i18n'

const overviewRef = ref<InstanceType<typeof CollectionOverviewTabs>>()
async function handleRefresh() {
  await overviewRef.value?.load()
}
</script>
