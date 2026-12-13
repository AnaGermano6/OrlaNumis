<template>
  <section class="card p-6">
    <div class="mb-3 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
      <div>
        <p class="section-label">{{ t('admin.properties.eyebrow') }}</p>
        <h2 class="m-0 text-xl font-medium text-heading">{{ t('admin.tabs.properties') }}</h2>
      </div>
      <button
        type="submit"
        form="coin-properties-form"
        class="btn btn-primary btn-sm focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
        :disabled="saving"
      >
        {{ saving ? t('common.saving') : t('admin.properties.save') }}
      </button>
    </div>

    <p class="mb-6 text-base text-text-secondary">
      {{ t('admin.properties.intro') }}
    </p>

    <form id="coin-properties-form" class="grid gap-4" @submit.prevent="submit">
      <div class="rounded-md border border-border-subtle bg-card-hover p-4" data-testid="theme-options-card">
        <div class="mb-3 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
          <div>
            <label class="form-label text-heading" for="theme-options">{{ t('admin.properties.themeOptions') }}</label>
            <p class="mt-1 text-body text-text-secondary">{{ t('admin.properties.themeHint') }}</p>
          </div>
          <span class="chip-sm">{{ t('admin.properties.optionCount', { count: themePreview.length }) }}</span>
        </div>
        <textarea
          id="theme-options"
          v-model="localThemeOptions"
          class="form-textarea min-h-44 resize-y bg-input text-body leading-6"
          rows="7"
          placeholder="Sport&#10;Fauna&#10;People"
        />
        <div class="mt-3 flex flex-wrap gap-[0.35rem]" :aria-label="t('admin.properties.themePreview')">
          <span class="chip-sm">{{ chipText('', usage.themes, t('coinFields.noTheme')) }}</span>
          <span v-for="option in themePreview" :key="option" class="chip-sm">{{ chipText(option, usage.themes) }}</span>
        </div>
        <CoinOptionMoves v-model="themeTargets" :stranded="strandedThemes" :options="themePreview" allow-unset :unset-label="t('coinFields.noTheme')" id-prefix="theme" />
        <CoinOptionNamesEditor
          :options="themePreview"
          :model-value="themeLabelsPt"
          :built-in="builtInThemeLabel"
          heading-id="theme-pt-names"
          @update:model-value="$emit('update:themeLabelsPt', $event)"
        />
      </div>

      <div class="rounded-md border border-border-subtle bg-card-hover p-4">
        <div class="mb-3 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
          <div>
            <label class="form-label text-heading" for="era-options">{{ t('admin.properties.eraOptions') }}</label>
            <p class="mt-1 text-body text-text-secondary">{{ t('admin.properties.eraHint') }}</p>
          </div>
          <span class="chip-sm">{{ t('admin.properties.optionCount', { count: eraPreview.length }) }}</span>
        </div>
        <!-- How the app shows the era: the period in its place (a modern collection has one era), as it is, or not at all. -->
        <fieldset class="mb-4 min-w-0 border-0 p-0" data-testid="era-display">
          <legend class="form-label text-heading">{{ t('admin.properties.eraDisplay') }}</legend>
          <div class="mt-2 grid gap-2 md:grid-cols-3">
            <label
              v-for="choice in ERA_DISPLAYS"
              :key="choice"
              class="flex cursor-pointer items-start gap-2 rounded-sm border bg-input p-3 transition-colors"
              :class="eraDisplay === choice ? 'border-gold-dim' : 'border-border-subtle hover:border-gold-dim'"
            >
              <input
                type="radio"
                name="era-display"
                class="mt-1 h-4 w-4 shrink-0 accent-[var(--accent-gold)]"
                :value="choice"
                :checked="eraDisplay === choice"
                :data-testid="`era-display-${choice}`"
                @change="emit('update:eraDisplay', choice)"
              />
              <span class="min-w-0">
                <span class="block text-body text-text-primary">{{ t(`admin.properties.eraDisplays.${choice}`) }}</span>
                <span class="block text-sm text-text-secondary">{{ t(`admin.properties.eraDisplayHints.${choice}`) }}</span>
              </span>
            </label>
          </div>
        </fieldset>
        <textarea
          id="era-options"
          v-model="localEraOptions"
          class="form-textarea min-h-44 resize-y bg-input text-body leading-6"
          rows="7"
          placeholder="ancient&#10;medieval&#10;modern"
        />
        <div class="mt-3 flex flex-wrap gap-[0.35rem]" :aria-label="t('admin.properties.eraPreview')">
          <span class="chip-sm">{{ chipText('', usage.eras, t('coinForm.eraUnspecified')) }}</span>
          <span v-for="option in eraPreview" :key="option" class="chip-sm">{{ chipText(option, usage.eras) }}</span>
        </div>
        <CoinOptionMoves v-model="eraTargets" :stranded="strandedEras" :options="eraPreview" allow-unset id-prefix="era" />
        <CoinOptionNamesEditor
          :options="eraPreview"
          :model-value="eraLabelsPt"
          heading-id="era-pt-names"
          @update:model-value="$emit('update:eraLabelsPt', $event)"
        />
      </div>

      <p v-if="msg" class="mt-2 text-body text-gold" :class="{ 'text-byzantine': error }">{{ msg }}</p>
      <p v-if="moveMsg" class="m-0 text-body text-gold" :class="{ 'text-byzantine': moveError }" data-testid="coin-properties-moved">{{ moveMsg }}</p>
    </form>

    <section class="mt-4 rounded-md border border-border-subtle bg-card-hover p-4" aria-labelledby="custom-locations-heading">
      <div class="mb-3 flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div>
          <h3 id="custom-locations-heading" class="m-0 text-lg font-medium text-heading">{{ t('admin.properties.customLocations') }}</h3>
          <p class="mt-1 text-body text-text-secondary">{{ t('admin.properties.customLocationsHint') }}</p>
        </div>
        <span class="chip-sm">{{ t('settings.data.locationCount', { count: mintLocations.length }) }}</span>
      </div>

      <p v-if="mintLocationError" class="mb-2 text-body text-byzantine">{{ mintLocationError }}</p>
      <p v-if="mintLocationsLoading" class="text-body text-text-secondary">{{ t('admin.properties.loadingMints') }}</p>

      <div v-else class="grid gap-4 md:grid-cols-[minmax(0,1.1fr)_minmax(260px,0.9fr)] md:items-start">
        <div class="flex max-h-[28rem] min-w-0 flex-col gap-2 overflow-y-auto pr-1 [scrollbar-gutter:stable] md:max-h-[min(34rem,70vh)]" :aria-label="t('admin.properties.mintList')">
          <div v-if="!mintLocations.length" class="rounded-sm border border-border-subtle bg-input p-3 text-left text-body text-text-secondary">
            {{ t('admin.properties.noMints') }}
          </div>
          <div
            v-for="location in sortedMintLocations"
            :key="location.id"
            class="rounded-sm border border-border-subtle bg-input p-3 text-left"
          >
            <div class="flex min-w-0 flex-1 flex-col items-stretch gap-1 text-left">
              <div class="grid w-full grid-cols-[minmax(0,1fr)_auto] items-start gap-3 text-left">
                <strong class="min-w-0 text-text-primary [overflow-wrap:anywhere]">{{ location.displayName }}</strong>
                <div class="flex shrink-0 flex-wrap justify-end gap-[0.35rem]">
                  <button
                    type="button"
                    class="btn btn-secondary btn-sm focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
                    :disabled="mintLocationSaving"
                    @click="startEditMintLocation(location)"
                  >
                    {{ t('common.edit') }}
                  </button>
                  <button
                    type="button"
                    class="btn btn-danger btn-sm focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
                    :disabled="deletingMintLocationId === location.id"
                    @click="deleteMintLocation(location)"
                  >
                    {{ deletingMintLocationId === location.id ? t('common.deleting') : t('common.delete') }}
                  </button>
                </div>
              </div>
              <span class="block text-body text-text-secondary [overflow-wrap:anywhere]">{{ location.region || t('settings.data.noRegion') }} · {{ location.lat }}, {{ location.lng }}</span>
              <span v-if="location.aliases.length" class="block text-body text-text-secondary [overflow-wrap:anywhere]">{{ location.aliases.join(', ') }}</span>
            </div>
          </div>
        </div>

        <form class="flex min-w-0 flex-col gap-3 self-start rounded-sm border border-border-subtle bg-input p-3" @submit.prevent="saveMintLocation">
          <h4 class="m-0 text-lg font-medium text-heading">{{ editingMintLocation ? t('settings.data.editLocation') : t('settings.data.addLocation') }}</h4>
          <div class="grid gap-3 md:grid-cols-2">
            <label class="flex flex-col gap-[0.35rem]">
              <span class="form-label">{{ t('admin.catalogs.displayName') }}</span>
              <input v-model="mintLocationForm.displayName" class="form-input" type="text" maxlength="120" required />
            </label>
            <label class="flex flex-col gap-[0.35rem]">
              <span class="form-label">{{ t('settings.data.region') }}</span>
              <input v-model="mintLocationForm.region" class="form-input" type="text" maxlength="120" />
            </label>
            <label class="flex flex-col gap-[0.35rem]">
              <span class="form-label">{{ t('admin.properties.latitude') }}</span>
              <input v-model="mintLocationForm.lat" class="form-input" type="number" min="-90" max="90" step="0.000001" required />
            </label>
            <label class="flex flex-col gap-[0.35rem]">
              <span class="form-label">{{ t('admin.properties.longitude') }}</span>
              <input v-model="mintLocationForm.lng" class="form-input" type="number" min="-180" max="180" step="0.000001" required />
            </label>
          </div>
          <label class="flex flex-col gap-[0.35rem]">
            <span class="form-label">{{ t('settings.data.aliases') }}</span>
            <textarea
              v-model="mintLocationForm.aliases"
              class="form-textarea min-h-24 resize-y bg-card text-body"
              rows="4"
              :placeholder="t('settings.data.aliasesPlaceholder')"
            />
          </label>
          <div class="flex flex-wrap justify-start gap-[0.35rem] md:justify-end">
            <button type="submit" class="btn btn-primary btn-sm focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2" :disabled="mintLocationSaving">
              {{ mintLocationSaving ? t('common.saving') : editingMintLocation ? t('settings.data.saveLocation') : t('settings.data.addLocation') }}
            </button>
            <button
              v-if="editingMintLocation"
              type="button"
              class="btn btn-secondary btn-sm focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
              :disabled="mintLocationSaving"
              @click="resetMintLocationForm"
            >
              {{ t('common.cancel') }}
            </button>
          </div>
        </form>
      </div>
    </section>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  adminCreateMintLocation,
  adminDeleteMintLocation,
  adminUpdateMintLocation,
  getCoinPropertyUsage,
  getMintLocations,
  moveCoinProperty,
  type CoinPropertyCount,
  type CoinPropertyMove,
  type EraDisplay,
  type MintLocationInput,
  type MintLocationsResponse,
} from '@/api/client'
import { useDialog } from '@/composables/useDialog'
import { parseOptionList } from '@/utils/options'
import { COIN_ERAS, COIN_THEMES } from '@/types'
import { builtInThemeLabel } from '@/i18n/coinVocabulary'
import type { MintLocation } from '@/types'
import CoinOptionNamesEditor from '@/components/admin/CoinOptionNamesEditor.vue'
import CoinOptionMoves from '@/components/admin/CoinOptionMoves.vue'
import { t } from '@/i18n'

const props = defineProps<{
  themeOptions: string
  eraOptions: string
  /** "Value=Name" lines with Portuguese display names (see CoinOptionNamesEditor). */
  themeLabelsPt: string
  eraLabelsPt: string
  /** How the app shows the era: the period in its place, as it is, or hidden. */
  eraDisplay: EraDisplay
  saving: boolean
  msg: string
  error: boolean
}>()

const emit = defineEmits<{
  save: []
  'update:themeOptions': [value: string]
  'update:eraOptions': [value: string]
  'update:themeLabelsPt': [value: string]
  'update:eraLabelsPt': [value: string]
  'update:eraDisplay': [value: EraDisplay]
}>()

/** The ways to show the era, the default first. */
const ERA_DISPLAYS: EraDisplay[] = ['period', 'era', 'hidden']

const localThemeOptions = ref(props.themeOptions)
const localEraOptions = ref(props.eraOptions)
const mintLocations = ref<MintLocation[]>([])
const mintLocationsLoading = ref(false)
const mintLocationSaving = ref(false)
const deletingMintLocationId = ref<number | null>(null)
const mintLocationError = ref('')
const editingMintLocation = ref<MintLocation | null>(null)
const mintLocationForm = reactive({
  displayName: '',
  region: '',
  lat: '',
  lng: '',
  aliases: '',
})
const { showConfirm } = useDialog()


// A value from outside (the saved settings loading) is the saved list.
watch(() => props.themeOptions, (v) => {
  if (v !== localThemeOptions.value) savedThemes.value = parseOptionList(v, COIN_THEMES)
  localThemeOptions.value = v
})
watch(() => props.eraOptions, (v) => {
  if (v !== localEraOptions.value) savedEras.value = parseOptionList(v, COIN_ERAS)
  localEraOptions.value = v
})

watch(localThemeOptions, (v) => emit('update:themeOptions', v))
watch(localEraOptions, (v) => emit('update:eraOptions', v))

const themePreview = computed(() => parseOptionList(localThemeOptions.value, COIN_THEMES))
const eraPreview = computed(() => parseOptionList(localEraOptions.value, COIN_ERAS))

// How many coins hold each theme and era, and where those of a value
// taken out of the list go when the list is saved (renamed: to the new name).
const usage = ref<{ themes: CoinPropertyCount[]; eras: CoinPropertyCount[] }>({ themes: [], eras: [] })
const savedThemes = ref(parseOptionList(props.themeOptions, COIN_THEMES))
const savedEras = ref(parseOptionList(props.eraOptions, COIN_ERAS))
const themeTargets = ref<Record<string, string | null>>({})
const eraTargets = ref<Record<string, string | null>>({})
const moveMsg = ref('')
const moveError = ref(false)
let pendingMoves: CoinPropertyMove[] = []

function stranded(counts: CoinPropertyCount[], options: string[]): CoinPropertyCount[] {
  return counts.filter((item) => item.value !== '' && item.count > 0 && !options.includes(item.value))
}

const strandedThemes = computed(() => stranded(usage.value.themes, themePreview.value))
const strandedEras = computed(() => stranded(usage.value.eras, eraPreview.value))

// A single value out and a single new one in reads as a rename.
function defaultTargets(
  out: CoinPropertyCount[],
  options: string[],
  saved: string[],
  targets: Record<string, string | null>,
): Record<string, string | null> {
  const added = options.filter((option) => !saved.includes(option))
  const guess = out.length === 1 && added.length === 1 ? added[0]! : null
  const next: Record<string, string | null> = {}
  for (const item of out) next[item.value] = item.value in targets ? targets[item.value]! : guess
  return next
}

watch([strandedThemes, themePreview], () => {
  themeTargets.value = defaultTargets(strandedThemes.value, themePreview.value, savedThemes.value, themeTargets.value)
})
watch([strandedEras, eraPreview], () => {
  eraTargets.value = defaultTargets(strandedEras.value, eraPreview.value, savedEras.value, eraTargets.value)
})

function chipText(option: string, counts: CoinPropertyCount[], label = option): string {
  const count = counts.find((item) => item.value === option)?.count ?? 0
  return count > 0 ? t('admin.properties.optionWithCoins', { value: label, count }) : label
}

async function loadUsage() {
  try {
    const { data } = await getCoinPropertyUsage()
    usage.value = { themes: data.themes ?? [], eras: data.eras ?? [] }
  } catch { /* the counts are only a help */ }
}

function chosenMoves(property: CoinPropertyMove['property'], targets: Record<string, string | null>, out: CoinPropertyCount[]): CoinPropertyMove[] {
  return out
    .filter((item) => targets[item.value] != null)
    .map((item) => ({ property, from: item.value, to: targets[item.value]! }))
}

function submit() {
  moveMsg.value = ''
  moveError.value = false
  pendingMoves = [
    ...chosenMoves('theme', themeTargets.value, strandedThemes.value),
    ...chosenMoves('era', eraTargets.value, strandedEras.value),
  ]
  emit('save')
}

// Once the list is saved the coins can move to the new options.
watch(() => props.saving, async (now, before) => {
  if (!before || now) return
  const moves = pendingMoves
  pendingMoves = []
  if (props.error) return
  savedThemes.value = themePreview.value
  savedEras.value = eraPreview.value
  let moved = 0
  try {
    for (const move of moves) moved += (await moveCoinProperty(move)).data.moved
    if (moves.length > 0) moveMsg.value = t('admin.properties.moved', { count: moved })
  } catch {
    moveMsg.value = t('admin.properties.moveFailed')
    moveError.value = true
  }
  await loadUsage()
})
const sortedMintLocations = computed(() =>
  [...mintLocations.value].sort((a, b) => a.displayName.localeCompare(b.displayName)),
)

function unwrapMintLocations(data: MintLocationsResponse): MintLocation[] {
  return Array.isArray(data) ? data : data.mintLocations ?? []
}

function apiErrorText(error: unknown, fallback: string): string {
  if (typeof error === 'object' && error !== null && 'response' in error) {
    const axiosErr = error as { response?: { data?: { error?: string; message?: string } } }
    return axiosErr.response?.data?.message ?? axiosErr.response?.data?.error ?? fallback
  }
  return fallback
}

function parseAliases(value: string): string[] {
  return value
    .split(/[\n,]+/)
    .map((item) => item.trim())
    .filter((item, index, items) => item.length > 0 && items.indexOf(item) === index)
}

function buildMintLocationPayload(): MintLocationInput | null {
  const displayName = mintLocationForm.displayName.trim()
  const lat = Number(mintLocationForm.lat)
  const lng = Number(mintLocationForm.lng)
  if (!displayName) {
    mintLocationError.value = t('settings.data.displayNameRequired')
    return null
  }
  if (!Number.isFinite(lat) || lat < -90 || lat > 90) {
    mintLocationError.value = t('settings.data.latitudeRange')
    return null
  }
  if (!Number.isFinite(lng) || lng < -180 || lng > 180) {
    mintLocationError.value = t('settings.data.longitudeRange')
    return null
  }
  return {
    displayName,
    lat,
    lng,
    region: mintLocationForm.region.trim(),
    aliases: parseAliases(mintLocationForm.aliases),
  }
}

function resetMintLocationForm() {
  editingMintLocation.value = null
  mintLocationForm.displayName = ''
  mintLocationForm.region = ''
  mintLocationForm.lat = ''
  mintLocationForm.lng = ''
  mintLocationForm.aliases = ''
  mintLocationError.value = ''
}

async function loadMintLocations() {
  mintLocationsLoading.value = true
  mintLocationError.value = ''
  try {
    const res = await getMintLocations()
    mintLocations.value = unwrapMintLocations(res.data)
  } catch (error: unknown) {
    mintLocations.value = []
    mintLocationError.value = apiErrorText(error, t('settings.data.loadMintsFailed'))
  } finally {
    mintLocationsLoading.value = false
  }
}

function startEditMintLocation(location: MintLocation) {
  editingMintLocation.value = location
  mintLocationForm.displayName = location.displayName
  mintLocationForm.region = location.region ?? ''
  mintLocationForm.lat = String(location.lat)
  mintLocationForm.lng = String(location.lng)
  mintLocationForm.aliases = location.aliases.join('\n')
  mintLocationError.value = ''
}

async function saveMintLocation() {
  mintLocationError.value = ''
  const payload = buildMintLocationPayload()
  if (!payload) return
  mintLocationSaving.value = true
  try {
    if (editingMintLocation.value) {
      await adminUpdateMintLocation(editingMintLocation.value.id, payload)
    } else {
      await adminCreateMintLocation(payload)
    }
    resetMintLocationForm()
    await loadMintLocations()
  } catch (error: unknown) {
    mintLocationError.value = apiErrorText(error, t('settings.data.saveMintFailed'))
  } finally {
    mintLocationSaving.value = false
  }
}

async function deleteMintLocation(location: MintLocation) {
  mintLocationError.value = ''
  const confirmed = await showConfirm(t('admin.properties.confirmDeleteMint', { name: location.displayName }), {
    title: t('settings.data.deleteMintTitle'),
    variant: 'danger',
  })
  if (!confirmed) return
  deletingMintLocationId.value = location.id
  try {
    await adminDeleteMintLocation(location.id)
    if (editingMintLocation.value?.id === location.id) {
      resetMintLocationForm()
    }
    await loadMintLocations()
  } catch (error: unknown) {
    mintLocationError.value = apiErrorText(error, t('settings.data.deleteMintFailed'))
  } finally {
    deletingMintLocationId.value = null
  }
}

onMounted(() => {
  loadMintLocations()
  void loadUsage()
})

</script>
