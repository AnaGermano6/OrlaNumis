<template>
  <AppOverflowMenu :backdrop-aria-label="t('coinDetail.menu.closeBackdrop')">
    <template #trigger="{ open, toggle }">
      <AppIconButton :title="t('coinDetail.menu.more')" :aria-label="t('coinDetail.menu.open')" :active="open" @click="toggle">
        <Menu :size="24" />
      </AppIconButton>
    </template>
    <template #default="{ close }">
      <button
        v-if="showShare"
        class="inline-flex w-full items-center gap-2 whitespace-nowrap rounded-sm px-3 py-2 text-left text-body text-text-secondary transition-all hover:bg-card-hover hover:text-text-primary disabled:cursor-not-allowed disabled:opacity-55"
        :disabled="sharing"
        :aria-label="sharing ? t('common.sharing') : t('common.share')"
        @click="handleShare(close)"
      >
        <Share2 :size="16" />
        {{ sharing ? t('common.sharing') : t('common.share') }}
      </button>
      <div v-if="showShare && sections.length" class="my-1 border-t border-border-subtle"></div>
      <router-link
        v-for="section in sections"
        :key="section.id"
        :to="section.route(coinId)"
        class="inline-flex w-full items-center rounded-sm px-3 py-2 text-body text-text-secondary no-underline transition-all hover:bg-card-hover hover:text-text-primary"
        @click="close"
      >
        {{ section.title }}
      </router-link>
    </template>
  </AppOverflowMenu>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Menu, Share2 } from 'lucide-vue-next'
import { shownSections } from '@/constants/coinDetailSections'
import { useAiAvailability } from '@/composables/useAiAvailability'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import AppOverflowMenu from '@/components/ui/AppOverflowMenu.vue'
import { t } from '@/i18n'

const props = withDefaults(defineProps<{
  coinId: number
  showShare?: boolean
  sharing?: boolean
  /** The page it is shown on: a section does not list itself. */
  exceptPath?: string
}>(), {
  showShare: false,
  sharing: false,
  exceptPath: undefined,
})

const emit = defineEmits<{
  share: []
}>()

// The AI analysis only when the AI the admin set up can be used, as the agent.
const { aiAvailable } = useAiAvailability()
const sections = computed(() => shownSections(aiAvailable.value).filter((section) => section.route(props.coinId) !== props.exceptPath))

function handleShare(close: () => void) {
  if (props.sharing) return
  close()
  emit('share')
}
</script>
