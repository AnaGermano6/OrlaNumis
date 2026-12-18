<template>
  <!-- Shortcuts to each part of a long tab, in their order (a phone's above all). -->
  <nav v-if="parts.length > 2" class="flex flex-wrap gap-2" :aria-label="t('stats.jump.label')" data-testid="stats-jumps">
    <button
      v-for="part in parts"
      :key="part"
      type="button"
      class="chip"
      :data-testid="`jump-${part}`"
      @click="emit('jump', part)"
    >
      {{ t(`stats.jump.${part}`) }}
    </button>
  </nav>
</template>

<script setup lang="ts">
// The shortcuts at the top of a statistics' tab: one for each part shown
// ("countries", "decades"…, as the parts mark themselves with data-jump).
import { t } from '@/i18n'
import type { JumpPart } from '@/utils/statsJumps'

defineProps<{ parts: JumpPart[] }>()
const emit = defineEmits<{ jump: [part: JumpPart] }>()
</script>
