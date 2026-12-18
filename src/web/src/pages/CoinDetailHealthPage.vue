<template>
  <CoinDetailSectionPageShell :section-title="t('coinDetail.sections.health.title')">
    <template #default="{ coin }">
      <CoinHealthChecklist
        v-if="coinHealth && !coin.isWishlist"
        :score="coinHealth.score"
        :grade="coinHealth.grade"
        :missing-items="coinHealth.missingItems"
        @quick-action="handleHealthQuickAction(coin.id, $event)"
      />
      <div v-else class="card p-6 text-center text-text-secondary text-base">
        <p v-if="coin.isWishlist">
          {{ t('coinDetail.health.activeOnly') }}
        </p>
        <p v-else>{{ t('coinDetail.health.noData') }}</p>
      </div>
    </template>
  </CoinDetailSectionPageShell>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CoinDetailSectionPageShell from '@/components/coin/CoinDetailSectionPageShell.vue'
import CoinHealthChecklist from '@/components/coin/CoinHealthChecklist.vue'
import { getCoinHealth } from '@/api/client'
import { useDialog } from '@/composables/useDialog'
import type { CoinHealthItem, HealthQuickAction } from '@/types'
import { t } from '@/i18n'
import { healthActionPath } from '@/utils/healthItems'

const route = useRoute()
const router = useRouter()
const { showAlert } = useDialog()

const coinHealth = ref<CoinHealthItem | null>(null)

onMounted(() => {
  loadCoinHealth()
})

async function loadCoinHealth() {
  const coinId = Number(route.params.id)
  try {
    const res = await getCoinHealth(coinId)
    coinHealth.value = res.data
  } catch (err) {
    console.error('Failed to load coin health:', err)
    coinHealth.value = null
  }
}

const KNOWN_ACTIONS: HealthQuickAction[] = ['edit_metadata', 'upload_images', 'run_valuation', 'run_ai_analysis']

function handleHealthQuickAction(coinId: number, action: HealthQuickAction) {
  if (!KNOWN_ACTIONS.includes(action)) {
    showAlert(t('coinDetail.health.actionUnavailable'))
    return
  }
  router.push(healthActionPath(coinId, action))
}
</script>
