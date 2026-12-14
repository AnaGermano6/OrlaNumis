<template>
  <Teleport to="body">
    <div class="fixed right-3 bottom-[calc(0.75rem+env(safe-area-inset-bottom))] z-(--z-toast) flex max-w-[calc(100vw-1.5rem)] flex-col gap-2 sm:right-4 sm:bottom-4 sm:max-w-[min(22rem,calc(100vw-2rem))]" aria-live="polite" aria-atomic="true">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="flex items-center justify-between gap-3 rounded-sm border bg-card px-4 py-3 text-body text-text-primary shadow-card"
        :class="toast.kind === 'success' ? 'border-gold' : toast.kind === 'info' ? 'border-border-accent' : 'border-loss'"
        role="status"
      >
        <span>{{ toast.message }}</span>
        <button
          v-if="toast.action"
          type="button"
          class="btn btn-secondary btn-sm ms-auto shrink-0"
          data-testid="toast-action"
          @click="runAction(toast)"
        >
          {{ toast.action.label }}
        </button>
        <button class="inline-flex shrink-0 items-center justify-center p-[0.15rem] text-text-secondary transition-colors hover:text-text-primary" type="button" :aria-label="t('toasts.dismiss')" @click="removeToast(toast.id)">
          <X :size="14" />
        </button>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { X } from 'lucide-vue-next'
import { useToast, type ToastMessage } from '@/composables/useToast'
import { t } from '@/i18n'

const { toasts, removeToast } = useToast()

function runAction(toast: ToastMessage) {
  removeToast(toast.id)
  void toast.action?.run()
}
</script>
