<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t('stats.coherence.intro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="coherence-failed">
      <span class="text-body text-text-secondary">{{ t('stats.coherence.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState v-else-if="!items.length" :title="t('stats.coherence.emptyTitle')" :message="t('stats.coherence.emptyBody', { count: checked })" data-testid="coherence-empty" />

    <ul v-else class="m-0 flex list-none flex-col gap-1 p-0">
      <li v-for="item in items" :key="item.coinId" class="rounded-sm px-2 py-2 transition-colors hover:bg-card-hover" data-testid="coherence-item">
        <div class="flex items-start gap-3">
          <span class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border-subtle bg-input">
            <AuthenticatedImage v-if="item.imagePath" :media-path="item.imagePath" :alt="item.name" class="h-full w-full object-cover" loading="lazy">
              <template #fallback><Coins :size="20" :stroke-width="1" class="text-text-primary/30" /></template>
            </AuthenticatedImage>
            <Coins v-else :size="20" :stroke-width="1" class="text-text-primary/30" aria-hidden="true" />
          </span>
          <div class="min-w-0 flex-1">
            <RouterLink :to="`/coin/${item.coinId}`" class="block truncate text-base text-text-primary hover:text-gold" :title="item.name">{{ item.name }}</RouterLink>
            <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
              <CountryFlag v-if="item.country" :country="item.country" class="shrink-0" />
              <span v-if="item.country">{{ item.country }}</span>
              <span v-if="item.year != null">· {{ formatNumistaYear(item.year) }}</span>
              <span v-if="item.denomination">· {{ item.denomination }}</span>
            </span>
            <ul class="m-0 mt-1.5 flex list-none flex-col gap-1 p-0 text-body text-text-secondary">
              <li v-for="(issue, index) in item.issues" :key="index" class="flex items-start gap-1.5" data-testid="coherence-issue">
                <TriangleAlert :size="14" class="mt-1 shrink-0 text-status-warning-fg" aria-hidden="true" />
                <span class="min-w-0">
                  {{ message(issue) }}
                  <SafeExternalLink v-if="issue.numistaTypeId" :href="`https://en.numista.com/catalogue/pieces${issue.numistaTypeId}.html`" class="text-gold">Numista</SafeExternalLink>
                  <RouterLink v-if="issue.otherCoinId" :to="`/coin/${issue.otherCoinId}`" class="text-gold underline-offset-2 hover:underline">{{ t('stats.coherence.open') }}</RouterLink>
                </span>
              </li>
            </ul>
          </div>
          <RouterLink :to="`/edit/${item.coinId}`" class="btn btn-secondary btn-sm shrink-0" :data-testid="`coherence-fix-${item.coinId}`">{{ t('stats.coherence.fix') }}</RouterLink>
        </div>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
// The collection's coins and banknotes in which something surely does not
// agree, from the server: their year, purchase date, name and face value
// against each other, against their Numista type's years and against the
// other items of their type. Each tells what and is corrected on its own
// page; nothing is changed here.
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { Coins, TriangleAlert } from 'lucide-vue-next'
import { getCoherenceChecks, type CoherenceIssue, type CoherenceItem } from '@/api/client'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import CountryFlag from '@/components/CountryFlag.vue'
import SafeExternalLink from '@/components/SafeExternalLink.vue'
import { BaseEmptyState } from '@/components/ui'
import { intlLocale, t } from '@/i18n'
import { formatNumistaYear } from '@/utils/numistaCatalog'

const items = ref<CoherenceItem[]>([])
const checked = ref(0)
const loading = ref(true)
const failed = ref(false)

// A day as the app writes dates ("2026-11-20" as 20/11/2026).
function day(date: string): string {
  const parsed = new Date(`${date}T00:00:00`)
  return Number.isNaN(parsed.getTime()) ? date : parsed.toLocaleDateString(intlLocale())
}

function message(issue: CoherenceIssue): string {
  const found = issue.code === 'boughtBeforeMade' || issue.code === 'boughtInFuture' ? day(issue.found) : issue.found
  const params = { found, expected: issue.expected ?? '', other: issue.otherName ?? '', title: issue.typeTitle ?? '' }
  if (issue.code === 'typeYears' && issue.typeTitle) return t('stats.coherence.typeYearsTitled', params)
  return t(`stats.coherence.${issue.code}`, params)
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const { data } = await getCoherenceChecks()
    items.value = data.items ?? []
    checked.value = data.checked ?? 0
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)

// loading: Saúde waits for the list before going down to it.
defineExpose({ loading })
</script>
