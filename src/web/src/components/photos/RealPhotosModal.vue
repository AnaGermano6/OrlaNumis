<template>
  <BaseModal open :aria-labelledby="titleId" max-width="md:max-w-[760px]" :padded="false" @close="$emit('close')">
    <div class="flex items-center justify-between gap-3 border-b border-border-subtle px-5 py-4">
      <div class="min-w-0">
        <h3 :id="titleId" class="m-0 font-display text-lg font-medium text-heading">{{ kind === 'banknote' ? t('photos.banknote.title') : t('photos.title') }}</h3>
        <p class="m-0 truncate text-body text-gold">{{ coinName }}</p>
      </div>
      <button
        type="button"
        class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-text-muted transition-colors hover:bg-white/5 hover:text-text-primary"
        :title="t('common.close')"
        :aria-label="t('common.close')"
        @click="$emit('close')"
      >
        <X :size="18" />
      </button>
    </div>

    <div class="min-h-0 overflow-y-auto px-5 py-4">
      <p class="mb-3 mt-0 text-chip text-text-muted">{{ kind === 'banknote' ? t('photos.banknote.chooseHint') : t('photos.chooseHint') }}</p>
      <p v-if="replaces" class="mb-3 mt-0 text-chip text-text-muted" data-testid="real-photos-replace-hint">{{ t('photos.replaceHint') }}</p>
      <RealPhotoPicker v-model="choice" :initial-query="coinName" :numista-type-id="numistaTypeId" :details="details" :kind="kind" />
    </div>

    <div class="flex flex-wrap items-center justify-end gap-2 border-t border-border-subtle px-5 py-3">
      <p v-if="error" class="m-0 mr-auto text-body text-byzantine" role="alert">{{ error }}</p>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="$emit('close')">{{ t('common.cancel') }}</button>
      <button type="button" class="btn btn-primary" :disabled="saving || !hasChoice" @click="save">
        {{ saving ? t('common.saving') : t('photos.save') }}
      </button>
    </div>
  </BaseModal>
</template>

<script setup lang="ts">
// Find real photos for a coin that is already in the collection and save the
// chosen ones as its obverse/reverse images, crediting the authors in its notes;
// a photo chosen for a side that has one takes its place.
import { computed, ref, useId } from 'vue'
import { X } from 'lucide-vue-next'
import { deleteImage, importCoinImage } from '@/api/client'
import type { CoinImage } from '@/types'
import { t } from '@/i18n'
import BaseModal from '@/components/ui/BaseModal.vue'
import RealPhotoPicker from '@/components/photos/RealPhotoPicker.vue'
import { photoCreditLine, type CoinPhotoDetails, type PhotoSide, type RealPhotoChoice } from '@/utils/coinPhotos'

const props = withDefaults(defineProps<{
  coinId: number
  coinName: string
  numistaTypeId: number | null
  /** Year, country… for the ECB image of a €2 commemorative. */
  details?: CoinPhotoDetails
  /** Whether the coin already has a primary image (kept as primary if so). */
  hasPrimaryImage: boolean
  /** A banknote's photos are spoken of as a banknote's. */
  kind?: 'coin' | 'banknote'
  /** The coin's photos: those of a side a new photo is chosen for are replaced. */
  images?: CoinImage[]
}>(), { details: undefined, kind: 'coin', images: () => [] })

const emit = defineEmits<{
  close: []
  /** At least one photo was saved; the coin should be reloaded. */
  saved: []
}>()

const titleId = useId()
const choice = ref<RealPhotoChoice>({})
const saving = ref(false)
const error = ref('')

const hasChoice = computed(() => Boolean(choice.value.obverse || choice.value.reverse))
const replaces = computed(() => props.images.some((image) => image.imageType === 'obverse' || image.imageType === 'reverse'))

function imagesOf(side: PhotoSide): CoinImage[] {
  return props.images.filter((image) => image.imageType === side)
}

async function save() {
  saving.value = true
  error.value = ''
  const refused: string[] = []
  const kept: string[] = []
  let saved = 0
  try {
    for (const side of ['obverse', 'reverse'] as PhotoSide[]) {
      const photo = choice.value[side]
      if (!photo) continue
      // The new photo first, then the one it replaces: a refused photo leaves the old one.
      const replaced = imagesOf(side)
      const isPrimary = replaced.some((image) => image.isPrimary) || (!props.hasPrimaryImage && (side === 'obverse' || !choice.value.obverse))
      try {
        await importCoinImage(props.coinId, { url: photo.imageUrl, imageType: side, isPrimary, credit: photoCreditLine(side, photo) })
        saved += 1
      } catch {
        refused.push(side === 'obverse' ? t('common.obverse') : t('common.reverse'))
        continue
      }
      for (const image of replaced) {
        try {
          await deleteImage(props.coinId, image.id)
        } catch {
          // The new photo is saved; the old one can still be removed on the item's page.
          kept.push(side === 'obverse' ? t('common.obverse') : t('common.reverse'))
        }
      }
    }
  } finally {
    saving.value = false
  }
  if (saved) emit('saved')
  if (refused.length || kept.length) {
    // Stay open so the user can pick another photo for the refused side.
    error.value = [
      refused.length ? t('photos.importFailed', { sides: refused.join(', ') }) : '',
      kept.length ? t('photos.oldNotRemoved', { sides: kept.join(', ') }) : '',
    ].filter(Boolean).join(' ')
    return
  }
  emit('close')
}
</script>
