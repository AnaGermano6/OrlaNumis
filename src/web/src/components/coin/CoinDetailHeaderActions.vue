<template>
  <!-- The previous and next coin, then the coin's actions (the top bar's arrow goes back). -->
  <div class="flex items-center justify-between gap-3 max-md:mb-4">
    <CoinBrowseNav :coin-id="coinId" :is-banknote="isBanknote" class="min-w-0" />
    <div class="flex min-w-0 items-center justify-end gap-[0.45rem]">
      <AppIconButton
        v-if="!collapseSecondaryActions"
        :disabled="sharing"
        :title="sharing ? t('common.sharing') : t('common.share')"
        :aria-label="sharing ? t('common.sharing') : t('common.share')"
        @click="$emit('share')"
      >
        <Share2 :size="24" />
      </AppIconButton>
      <AppIconButton :title="t('common.edit')" :aria-label="t('common.edit')" @click="$emit('edit')">
        <Pencil :size="24" />
      </AppIconButton>
      <AppIconButton :title="t('common.delete')" :aria-label="t('common.delete')" @click="$emit('delete')">
        <Trash2 :size="24" />
      </AppIconButton>
      <CoinDetailOverflowMenu
        :is-banknote="isBanknote"
        :coin-id="coinId"
        :duplicating="duplicating"
        :show-share="collapseSecondaryActions"
        :sharing="sharing"
        @duplicate="emit('duplicate')"
        @share="emit('share')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Pencil, Share2, Trash2 } from 'lucide-vue-next'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import CoinDetailOverflowMenu from '@/components/coin/CoinDetailOverflowMenu.vue'
import CoinBrowseNav from '@/components/coin/CoinBrowseNav.vue'
import { useBackFallback } from '@/composables/useBackNavigation'
import { useLayout } from '@/composables/useLayout'
import { t } from '@/i18n'

const props = withDefaults(defineProps<{
  isWishlist: boolean
  /** A banknote goes back to the banknotes, not to the coin gallery. */
  isBanknote?: boolean
  coinId: number
  sharing?: boolean
  duplicating?: boolean
}>(), {
  isBanknote: false,
  sharing: false,
  duplicating: false,
})

const emit = defineEmits<{
  share: []
  duplicate: []
  edit: []
  delete: []
}>()

// The top bar's arrow, when the coin was opened otherwise than from a page:
// back to its gallery (the wishlist's, the banknotes' or the coins'), named so.
const backTarget = computed(() => props.isWishlist ? '/wishlist' : props.isBanknote ? '/banknotes' : '/')
const backLabel = computed(() => props.isWishlist ? t('coinDetail.backToWishlist') : props.isBanknote ? t('coinDetail.backToBanknotes') : t('coinDetail.backToGallery'))
useBackFallback(backTarget, backLabel)
const { isMobile } = useLayout()
// In the installed PWA the action row keeps only Edit/Delete inline; share moves into the
// overflow menu. In the browser every action stays on the row.
const collapseSecondaryActions = computed(() => isMobile.value)
</script>
