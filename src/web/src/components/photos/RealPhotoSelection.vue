<template>
  <aside class="flex min-w-0 flex-col gap-3 self-start rounded-lg border border-border-subtle bg-input p-4" :aria-labelledby="titleId" data-testid="real-photos-selection">
    <h4 :id="titleId" class="section-label m-0 flex items-center gap-2 !text-gold">
      <Images :size="16" aria-hidden="true" /> {{ t('photos.own.selection') }}
    </h4>

    <section
      v-for="(side, index) in SIDES"
      :key="side"
      class="flex min-w-0 flex-col gap-2 rounded-md border border-border-subtle bg-card p-3"
      :aria-label="photoSideLabel(side, kind)"
      :data-testid="`real-photos-slot-${side}`"
    >
      <p class="m-0 text-body font-medium text-text-primary">{{ index + 1 }}. {{ photoSideLabel(side, kind) }}</p>

      <!-- The photo chosen for the side: one found, or one of the user's. -->
      <div v-if="chosen(side)" class="flex min-w-0 items-center gap-3" data-testid="real-photos-chosen">
        <img v-if="own[side]?.preview" :src="own[side]!.preview" :alt="photoSideLabel(side, kind)" class="h-14 w-14 shrink-0 rounded-sm border border-border-subtle bg-card object-contain" />
        <CatalogPhoto v-else-if="choice[side]" :url="choice[side]!.thumbnail" :via="photoLoadVia(choice[side]!)" :alt="photoSideLabel(side, kind)" size="3.5rem" />
        <span v-else class="flex h-14 w-14 shrink-0 items-center justify-center rounded-sm border border-border-subtle text-text-muted"><ImageIcon :size="20" aria-hidden="true" /></span>
        <div class="min-w-0 flex-1">
          <p class="m-0 truncate text-chip font-medium text-text-primary">{{ chosenTitle(side) }}</p>
          <p v-if="chosenCaption(side)" class="m-0 truncate text-2xs text-text-muted">{{ chosenCaption(side) }}</p>
        </div>
        <button
          type="button"
          class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-text-muted transition-colors hover:bg-card-hover hover:text-text-primary"
          :title="t('photos.own.remove', { side: photoSideLabel(side, kind) })"
          :aria-label="t('photos.own.remove', { side: photoSideLabel(side, kind) })"
          :data-testid="`real-photos-remove-${side}`"
          @click="$emit('remove', side)"
        >
          <X :size="16" aria-hidden="true" />
        </button>
      </div>

      <!-- None yet: one of the results, a photo from the computer, or one found on the net. -->
      <div v-else class="flex min-w-0 flex-col gap-2 rounded-sm border border-dashed border-border-accent px-3 py-2">
        <p class="m-0 flex items-center gap-2 text-body text-text-muted"><Plus :size="16" aria-hidden="true" /> {{ t('photos.own.toChoose') }}</p>
        <div class="flex flex-wrap gap-x-4 gap-y-1">
          <button
            type="button"
            class="inline-flex items-center gap-1 text-chip text-gold underline-offset-2 hover:underline disabled:opacity-50"
            :aria-label="t('photos.own.uploadSide', { side: photoSideLabel(side, kind) })"
            :disabled="busy === side"
            :data-testid="`real-photos-upload-${side}`"
            @click="fileInputs[side]?.click()"
          >
            <Upload :size="14" aria-hidden="true" /> {{ t('photos.own.upload') }}
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1 text-chip text-gold underline-offset-2 hover:underline disabled:opacity-50"
            :aria-expanded="linkSide === side"
            :disabled="busy === side"
            :data-testid="`real-photos-link-${side}`"
            @click="toggleLink(side)"
          >
            <LinkIcon :size="14" aria-hidden="true" /> {{ t('photos.own.pasteLink') }}
          </button>
        </div>
        <input
          :ref="(element) => { fileInputs[side] = element as HTMLInputElement | null }"
          type="file"
          class="hidden"
          :accept="OWN_PHOTO_ACCEPT"
          :data-testid="`real-photos-file-${side}`"
          @change="onFile(side, $event)"
        />
        <form v-if="linkSide === side" class="grid min-w-0 gap-2" @submit.prevent="useLink(side)">
          <input
            v-model="link"
            class="form-input w-full min-w-0 !py-1.5 text-chip"
            type="url"
            inputmode="url"
            maxlength="2000"
            :aria-label="t('photos.own.linkLabel', { side: photoSideLabel(side, kind) })"
            :placeholder="t('photos.own.linkPlaceholder')"
            :data-testid="`real-photos-link-input-${side}`"
          />
          <button type="submit" class="btn btn-secondary btn-sm justify-self-end" :disabled="busy === side || !link.trim()">{{ t('photos.own.useLink') }}</button>
        </form>
        <p v-if="busy === side" class="m-0 text-2xs text-text-muted" role="status">{{ t('photos.own.fetching') }}</p>
        <p v-if="problems[side]" class="m-0 text-2xs text-byzantine" role="alert" :data-testid="`real-photos-problem-${side}`">{{ problems[side] }}</p>
      </div>
    </section>

    <p class="m-0 text-2xs italic text-text-muted">{{ t('photos.own.creditNote') }}</p>
    <p v-if="replaces" class="m-0 text-2xs text-text-muted" data-testid="real-photos-replace-hint">{{ t('photos.replaceHint') }}</p>
  </aside>
</template>

<script setup lang="ts">
// The photos chosen for a coin's two sides, as a list beside the search: each
// side's photo, or a place for one with the user's own (from the computer, or
// from a link to a photo found on the net). Nothing is saved here.
import { reactive, ref, useId } from 'vue'
import { Image as ImageIcon, Images, Link as LinkIcon, Plus, Upload, X } from 'lucide-vue-next'
import { t } from '@/i18n'
import CatalogPhoto from '@/components/catalog/CatalogPhoto.vue'
import { photoCaption, photoLoadVia, photoSideLabel, photoSourceName, type PhotoSide, type RealPhotoChoice } from '@/utils/coinPhotos'
import { OWN_PHOTO_ACCEPT, ownPhotoFromFile, ownPhotoFromLink, ownPhotoProblemMessage, type OwnPhoto, type OwnPhotoChoice } from '@/utils/ownPhotos'

const SIDES: PhotoSide[] = ['obverse', 'reverse']

const props = withDefaults(defineProps<{
  /** The photos chosen among those found. */
  choice: RealPhotoChoice
  /** The user's own photos, which come before those found. */
  own: OwnPhotoChoice
  kind?: 'coin' | 'banknote'
  /** The coin has photos of its sides, which those chosen replace. */
  replaces?: boolean
}>(), { kind: 'coin', replaces: false })

const emit = defineEmits<{
  /** The side's photo is no longer wanted. */
  remove: [side: PhotoSide]
  /** A photo of the user's for the side. */
  own: [side: PhotoSide, photo: OwnPhoto]
}>()

const titleId = useId()
const fileInputs: Partial<Record<PhotoSide, HTMLInputElement | null>> = {}
const linkSide = ref<PhotoSide | null>(null)
const link = ref('')
const busy = ref<PhotoSide | null>(null)
const problems = reactive<Partial<Record<PhotoSide, string>>>({})

function chosen(side: PhotoSide): boolean {
  return Boolean(props.own[side] || props.choice[side])
}

function chosenTitle(side: PhotoSide): string {
  const own = props.own[side]
  if (own) return own.link ? t('photos.own.fromLink', { host: new URL(own.link).hostname }) : t('photos.own.fromComputer')
  const photo = props.choice[side]
  return photo ? photo.title || photoSourceName(photo) : ''
}

function chosenCaption(side: PhotoSide): string {
  const own = props.own[side]
  if (own) return own.file.name
  const photo = props.choice[side]
  return photo ? photoCaption(photo) : ''
}

function toggleLink(side: PhotoSide) {
  linkSide.value = linkSide.value === side ? null : side
  link.value = ''
  delete problems[side]
}

function onFile(side: PhotoSide, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  delete problems[side]
  try {
    emit('own', side, ownPhotoFromFile(file))
    if (linkSide.value === side) linkSide.value = null
  } catch (error) {
    problems[side] = ownPhotoProblemMessage(error)
  }
}

async function useLink(side: PhotoSide) {
  if (!link.value.trim() || busy.value) return
  busy.value = side
  delete problems[side]
  try {
    const photo = await ownPhotoFromLink(link.value)
    emit('own', side, photo)
    linkSide.value = null
    link.value = ''
  } catch (error) {
    problems[side] = ownPhotoProblemMessage(error)
  } finally {
    busy.value = null
  }
}
</script>
