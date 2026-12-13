<template>
  <BaseModal open :aria-labelledby="titleId" max-width="md:max-w-[980px]" :padded="false" @close="close">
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
        @click="close"
      >
        <X :size="18" />
      </button>
    </div>

    <!-- The photos found at the left; at the right, those chosen for each side, or the user's own. -->
    <div class="grid min-h-0 items-start gap-5 overflow-y-auto px-5 py-4 md:grid-cols-[minmax(0,1fr)_280px]">
      <RealPhotoPicker v-model="choice" :initial-query="coinName" :numista-type-id="numistaTypeId" :details="details" :kind="kind" />
      <RealPhotoSelection :choice="choice" :own="own" :kind="kind" :replaces="replaces" @remove="remove" @own="useOwn" />
    </div>

    <div class="flex flex-wrap items-center justify-end gap-2 border-t border-border-subtle px-5 py-3">
      <p v-if="error" class="m-0 mr-auto text-body text-byzantine" role="alert">{{ error }}</p>
      <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">{{ t('common.cancel') }}</button>
      <button type="button" class="btn btn-primary" :disabled="saving || !hasChoice" @click="save">
        {{ saving ? t('common.saving') : t('photos.save') }}
      </button>
    </div>
  </BaseModal>
</template>

<script setup lang="ts">
// Find real photos for a coin that is already in the collection, or use the
// user's own (from the computer, or found on the net), and save the chosen
// ones as its obverse/reverse images, crediting the authors (or the link) in
// its notes; a photo chosen for a side that has one takes its place.
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { deleteImage, importCoinImage, uploadImage } from '@/api/client'
import type { CoinImage } from '@/types'
import { t } from '@/i18n'
import BaseModal from '@/components/ui/BaseModal.vue'
import RealPhotoPicker from '@/components/photos/RealPhotoPicker.vue'
import RealPhotoSelection from '@/components/photos/RealPhotoSelection.vue'
import { photoCreditLine, photoSideLabel, type CoinPhotoDetails, type PhotoSide, type RealPhotoChoice } from '@/utils/coinPhotos'
import { ownPhotoCreditLine, releaseOwnPhoto, type OwnPhoto, type OwnPhotoChoice } from '@/utils/ownPhotos'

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

const SIDES: PhotoSide[] = ['obverse', 'reverse']

const titleId = useId()
const choice = ref<RealPhotoChoice>({})
// The user's own photos; one chosen for a side takes the place of a photo found, and the other way round.
const own = ref<OwnPhotoChoice>({})
const saving = ref(false)
const error = ref('')

const hasChoice = computed(() => SIDES.some((side) => Boolean(choice.value[side] || own.value[side])))

watch(choice, (next, previous) => {
  for (const side of SIDES) {
    if (next[side] && next[side] !== previous[side]) dropOwn(side)
  }
})

function dropOwn(side: PhotoSide) {
  if (!own.value[side]) return
  releaseOwnPhoto(own.value[side])
  const next = { ...own.value }
  delete next[side]
  own.value = next
}

function useOwn(side: PhotoSide, photo: OwnPhoto) {
  dropOwn(side)
  own.value = { ...own.value, [side]: photo }
  if (choice.value[side]) {
    const next = { ...choice.value }
    delete next[side]
    choice.value = next
  }
}

function remove(side: PhotoSide) {
  dropOwn(side)
  if (choice.value[side]) {
    const next = { ...choice.value }
    delete next[side]
    choice.value = next
  }
}

function close() {
  emit('close')
}

onBeforeUnmount(() => {
  for (const side of SIDES) releaseOwnPhoto(own.value[side])
})
const replaces = computed(() => props.images.some((image) => image.imageType === 'obverse' || image.imageType === 'reverse'))

function imagesOf(side: PhotoSide): CoinImage[] {
  return props.images.filter((image) => image.imageType === side)
}

async function save() {
  saving.value = true
  error.value = ''
  const refused: string[] = []
  const notSaved: string[] = []
  const kept: string[] = []
  let saved = 0
  // Asked before the loop: a side saved is taken off the choice.
  const obverseChosen = Boolean(choice.value.obverse || own.value.obverse)
  try {
    for (const side of SIDES) {
      const photo = choice.value[side]
      const mine = own.value[side]
      if (!photo && !mine) continue
      // The new photo first, then the one it replaces: a refused photo leaves the old one.
      const replaced = imagesOf(side)
      const isPrimary = replaced.some((image) => image.isPrimary) || (!props.hasPrimaryImage && (side === 'obverse' || !obverseChosen))
      try {
        if (mine) await uploadImage(props.coinId, mine.file, side, isPrimary, false, ownPhotoCreditLine(side, mine))
        else await importCoinImage(props.coinId, { url: photo!.imageUrl, imageType: side, isPrimary, credit: photoCreditLine(side, photo!) })
        saved += 1
        // Saved: not to be saved again if another side's photo is refused.
        remove(side)
      } catch {
        ;(mine ? notSaved : refused).push(photoSideLabel(side, props.kind))
        continue
      }
      for (const image of replaced) {
        try {
          await deleteImage(props.coinId, image.id)
        } catch {
          // The new photo is saved; the old one can still be removed on the item's page.
          kept.push(photoSideLabel(side, props.kind))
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
      notSaved.length ? t('photos.own.saveFailed', { sides: notSaved.join(', ') }) : '',
      kept.length ? t('photos.oldNotRemoved', { sides: kept.join(', ') }) : '',
    ].filter(Boolean).join(' ')
    return
  }
  emit('close')
}
</script>
