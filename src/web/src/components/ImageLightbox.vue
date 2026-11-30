<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-(--z-overlay) flex items-center justify-center bg-black/85 p-4 backdrop-blur-sm max-md:p-0" @click.self="close">
      <div class="flex max-h-[90vh] w-full max-w-[900px] flex-col overflow-hidden rounded-md border border-border-accent bg-card shadow-glow max-md:h-dvh max-md:max-h-dvh max-md:max-w-full max-md:rounded-none max-md:border-0" role="dialog" :aria-label="t('lightbox.viewer', { type: formatImageType(imageType) })">
        <div class="flex items-center justify-between border-b border-border-subtle bg-card px-5 py-4">
          <h2 class="m-0 font-display text-lg text-heading">{{ formatImageType(imageType) }}</h2>
          <button class="flex items-center justify-center rounded-sm p-1 text-text-muted transition-colors hover:bg-white/5 hover:text-text-primary" @click="close" :title="t('lightbox.closeEsc')" :aria-label="t('common.close')">
            <X :size="20" />
          </button>
        </div>

        <div class="flex flex-1 min-h-0 items-center justify-center overflow-auto bg-input p-6 max-md:p-4">
          <div class="relative flex h-full w-full items-center justify-center">
            <img
              v-if="processedImageUrl"
              :src="processedImageUrl"
              :alt="formatImageType(imageType)"
              class="max-h-full max-w-full rounded-sm object-contain shadow-[0_4px_12px_var(--overlay-30)]"
              :class="{ 'opacity-30 blur-[2px]': processing }"
            />
            <AuthenticatedImage
              v-else
              :media-path="imagePath"
              :alt="formatImageType(imageType)"
              class="max-h-full max-w-full rounded-sm object-contain shadow-[0_4px_12px_var(--overlay-30)]"
              :class="{ 'opacity-30 blur-[2px]': processing }"
            />

            <div v-if="processing" class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center gap-4 text-center text-gold">
              <div class="h-10 w-10 animate-spin rounded-full border-[3px] border-border-subtle border-t-gold"></div>
              <p class="m-0 text-base">{{ t('imageTools.removingBackground') }}</p>
              <p class="m-0 text-chip text-text-muted">{{ t('imageTools.mayTakeSeconds') }}</p>
            </div>
          </div>
        </div>

        <div class="flex justify-end gap-2 border-t border-border-subtle bg-card px-5 py-4 max-md:flex-wrap">
          <!-- A wrong photo is removed from the item, once the page asks. -->
          <button
            v-if="removable && !processedImageUrl"
            type="button"
            class="btn btn-ghost btn-sm mr-auto inline-flex items-center gap-1.5 hover:border-loss hover:text-loss max-md:mr-0 max-md:min-w-0 max-md:flex-1"
            :disabled="processing"
            data-testid="lightbox-remove"
            @click="emit('remove')"
          >
            <Trash2 :size="16" />
            {{ t('photos.remove') }}
          </button>
          <button
            v-if="!processedImageUrl"
            class="btn btn-primary btn-sm inline-flex items-center gap-1.5 max-md:min-w-0 max-md:flex-1"
            :disabled="processing"
            @click="handleRemoveBackground"
          >
            <Eraser :size="16" />
            {{ t('imageTools.removeBackground') }}
          </button>

          <template v-else>
            <button
              class="btn btn-secondary btn-sm inline-flex items-center gap-1.5 max-md:min-w-0 max-md:flex-1"
              @click="resetToOriginal"
            >
              <RotateCcw :size="16" />
              {{ t('common.reset') }}
            </button>
            <button
              class="btn btn-primary btn-sm inline-flex items-center gap-1.5 max-md:min-w-0 max-md:flex-1"
              :disabled="saving"
              @click="saveProcessedImage"
            >
              <Save :size="16" />
              {{ saving ? t('common.saving') : t('common.save') }}
            </button>
          </template>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { X, Eraser, RotateCcw, Save, Trash2 } from 'lucide-vue-next'
import { uploadImage, deleteImage } from '@/api/client'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import { removeCoinBackground } from '@/utils/backgroundRemoval'
import { fetchPrivateMediaBlob } from '@/utils/media'
import { imageTypeLabel } from '@/utils/format'
import { t } from '@/i18n'
import { useOverlayLayer } from '@/composables/useOverlayLayer'

const props = defineProps<{
  coinId: number
  imageId: number
  imagePath: string
  imageType: string
  /** Offers to remove the photo; the page removes it (see the remove event). */
  removable?: boolean
}>()

const emit = defineEmits<{
  close: []
  saved: []
  /** The user wants the photo removed. */
  remove: []
}>()

const processing = ref(false)
const processedImageUrl = ref<string | null>(null)
const saving = ref(false)

function formatImageType(type: string) {
  if (!type) return t('common.image')
  return imageTypeLabel(type)
}

async function handleRemoveBackground() {
  processing.value = true

  try {
    const srcBlob = await fetchPrivateMediaBlob(props.imagePath)
    const result = await removeCoinBackground(srcBlob)
    processedImageUrl.value = URL.createObjectURL(result)
  } catch (err) {
    console.error('Background removal failed:', err)
    alert(t('imageTools.bgRemovalFailed'))
  } finally {
    processing.value = false
  }
}

function resetToOriginal() {
  if (processedImageUrl.value) {
    URL.revokeObjectURL(processedImageUrl.value)
  }
  processedImageUrl.value = null
}

async function saveProcessedImage() {
  if (!processedImageUrl.value) return

  saving.value = true

  try {
    const response = await fetch(processedImageUrl.value)
    const blob = await response.blob()
    const file = new File([blob], `${props.imageType}.png`, { type: 'image/png' })
    const isPrimary = props.imageType === 'obverse'
    await uploadImage(props.coinId, file, props.imageType, isPrimary)
    // Replace semantics: the upload appends a new record, so remove the
    // original image of this type to avoid duplicate obverse/reverse entries.
    const deletion = await deleteImage(props.coinId, props.imageId)
    if (deletion.data.cleanupPending) {
      alert(t('lightbox.cleanupPending'))
    }
    emit('saved')
    close()
  } catch (err) {
    console.error('Save failed:', err)
    alert(t('lightbox.saveFailed'))
  } finally {
    saving.value = false
  }
}

function close() {
  emit('close')
}

// Open while it is shown: the page behind stops scrolling, Escape closes it.
useOverlayLayer(ref(true), close)

onUnmounted(() => {
  if (processedImageUrl.value) {
    URL.revokeObjectURL(processedImageUrl.value)
  }
})
</script>
