<template>
  <div ref="root" class="relative min-w-0">
    <button
      ref="button"
      type="button"
      class="form-select flex h-10 w-full items-center gap-2 bg-card !py-0 text-left text-body"
      aria-haspopup="listbox"
      :aria-label="label"
      :aria-expanded="open"
      :disabled="disabled"
      data-testid="mint-select"
      @click="toggle"
      @keydown="onButtonKeydown"
    >
      <CountryFlag v-if="selected" :country="countryOf(selected)" class="shrink-0" />
      <span class="min-w-0 flex-1 truncate">{{ selected?.displayName ?? t('coinForm.mintUnknown') }}</span>
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        ref="panel"
        class="fixed z-(--z-dialog) flex flex-col overflow-hidden rounded-sm border border-border-subtle bg-card shadow-[0_8px_30px_var(--overlay-40)]"
        :style="position"
        data-testid="mint-select-panel"
        @keydown="onPanelKeydown"
      >
        <div class="border-b border-border-subtle p-2">
          <input
            ref="search"
            v-model="query"
            type="search"
            class="form-input h-9"
            role="combobox"
            autocomplete="off"
            aria-autocomplete="list"
            :aria-label="t('coinForm.mintSearch')"
            :aria-controls="listId"
            :aria-expanded="true"
            :aria-activedescendant="active >= 0 ? optionId(active) : undefined"
            :placeholder="t('coinForm.mintSearch')"
            data-testid="mint-select-search"
          />
        </div>
        <ul :id="listId" ref="list" role="listbox" :aria-label="t('coinForm.mints')" class="m-0 max-h-72 list-none overflow-y-auto p-1">
          <template v-for="row in rows" :key="row.key">
            <li
              v-if="row.kind === 'group'"
              role="presentation"
              class="flex min-w-0 items-center gap-2 px-2.5 pb-1 pt-2.5 text-label font-semibold tracking-[0.08em] uppercase text-text-muted"
              data-testid="mint-select-group"
            >
              <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
              <span class="min-w-0 truncate">{{ row.label }}</span>
            </li>
            <li
              v-else
              :id="optionId(row.index)"
              role="option"
              :aria-selected="row.value === modelValue"
              class="flex min-w-0 cursor-pointer items-center gap-2 rounded-[6px] px-2.5 py-1.5 text-body"
              :class="row.index === active ? 'bg-gold-glow text-gold' : 'text-text-primary'"
              :data-index="row.index"
              data-testid="mint-select-option"
              @mousedown.prevent
              @mousemove="active = row.index"
              @click="choose(row.index)"
            >
              <span class="min-w-0 flex-1 truncate">{{ row.label }}</span>
              <span v-if="row.hint" class="shrink-0 text-chip text-text-muted">{{ row.hint }}</span>
              <Check v-if="row.value === modelValue" :size="14" class="shrink-0 text-gold" aria-hidden="true" />
            </li>
          </template>
          <li v-if="!found" role="presentation" class="px-2.5 py-2 text-body text-text-muted" data-testid="mint-select-empty">
            {{ t('coinForm.mintNoMatches') }}
          </li>
        </ul>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
// The coin's mint, picked from the mint locations: the user's own first,
// then the ones everyone has grouped by country (each with its flag), with a
// box that finds one by its name, another name it goes by, its city or its
// country ("Lisboa", "Royal Mint", "Áustria"). "Unknown" leaves it empty;
// the last option creates a new one ("__create__").
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { Check } from 'lucide-vue-next'
import CountryFlag from '@/components/CountryFlag.vue'
import { t } from '@/i18n'
import type { MintLocation } from '@/types'
import { normalizeMintName } from '@/utils/mintMap'

const props = defineProps<{
  /** '' for unknown, a location's id, or '__create__'. */
  modelValue: string
  locations: MintLocation[]
  /** The field's name, for screen readers. */
  label: string
  disabled?: boolean
}>()

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const CREATE = '__create__'

const listId = `mint-select-${useId()}`
const root = ref<HTMLElement | null>(null)
const button = ref<HTMLElement | null>(null)
const panel = ref<HTMLElement | null>(null)
const search = ref<HTMLInputElement | null>(null)
const list = ref<HTMLElement | null>(null)
const open = ref(false)
const query = ref('')
const active = ref(-1)
const position = ref<Record<string, string>>({})

const selected = computed(() => props.locations.find((location) => String(location.id) === props.modelValue))

/** "Lisboa, Portugal" is in Portugal; a region with no comma is its own country. */
function countryOf(location: MintLocation): string {
  const region = (location.region ?? '').trim()
  return region.slice(region.lastIndexOf(',') + 1).trim()
}

/** The city, when the name does not already say it: "Lisboa" beside "Imprensa Nacional - Casa da Moeda". */
function cityOf(location: MintLocation): string {
  const region = (location.region ?? '').trim()
  const comma = region.lastIndexOf(',')
  const city = comma > 0 ? region.slice(0, comma).trim() : ''
  return city && !normalizeMintName(location.displayName).includes(normalizeMintName(city)) ? city : ''
}

function matches(location: MintLocation, words: string[]): boolean {
  const text = normalizeMintName([location.displayName, location.region ?? '', ...(location.aliases ?? [])].join(' '))
  return words.every((word) => text.includes(word))
}

const byName = (a: MintLocation, b: MintLocation) => a.displayName.localeCompare(b.displayName, 'pt')

interface Option { value: string, label: string, hint?: string }
type Row =
  | { kind: 'group', key: string, label: string, country?: string }
  | { kind: 'option', key: string, index: number, value: string, label: string, hint?: string }

const sections = computed(() => {
  const words = normalizeMintName(query.value).split(' ').filter(Boolean)
  const shown = props.locations.filter((location) => !words.length || matches(location, words))
  const option = (location: MintLocation): Option => ({ value: String(location.id), label: location.displayName, hint: cityOf(location) })
  const result: { label?: string, country?: string, options: Option[] }[] = []
  if (!words.length) result.push({ options: [{ value: '', label: t('coinForm.mintUnknown') }] })
  const own = shown.filter((location) => location.userId != null).sort(byName)
  if (own.length) result.push({ label: t('coinForm.myMints'), options: own.map(option) })
  const countries = new Map<string, MintLocation[]>()
  for (const location of shown.filter((location) => location.userId == null)) {
    const country = countryOf(location)
    countries.set(country, [...(countries.get(country) ?? []), location])
  }
  const named = [...countries.keys()].filter(Boolean).sort((a, b) => a.localeCompare(b, 'pt'))
  for (const country of named) {
    result.push({ label: country, country, options: (countries.get(country) ?? []).sort(byName).map(option) })
  }
  const unplaced = countries.get('')
  if (unplaced?.length) result.push({ label: t('coinForm.mintNoCountry'), options: unplaced.sort(byName).map(option) })
  result.push({ options: [{ value: CREATE, label: t('coinForm.createMint') }] })
  return result
})

const options = computed(() => sections.value.flatMap((section) => section.options))
const found = computed(() => !query.value.trim() || options.value.some((option) => option.value !== CREATE))

const rows = computed<Row[]>(() => {
  const out: Row[] = []
  let index = 0
  for (const section of sections.value) {
    if (section.label) out.push({ kind: 'group', key: `group:${section.label}`, label: section.label, country: section.country })
    for (const option of section.options) {
      out.push({ kind: 'option', key: `option:${option.value}`, index: index++, ...option })
    }
  }
  return out
})

function optionId(index: number): string {
  return `${listId}-${index}`
}

// Below the button, or above it when there is no room below.
function place() {
  const rect = button.value?.getBoundingClientRect()
  if (!rect) return
  const below = window.innerHeight - rect.bottom
  const width = `${Math.max(rect.width, 288)}px`
  const left = `${Math.max(8, Math.min(rect.left, window.innerWidth - Math.max(rect.width, 288) - 8))}px`
  position.value = below >= 360 || below >= rect.top
    ? { top: `${rect.bottom + 4}px`, left, width }
    : { bottom: `${window.innerHeight - rect.top + 4}px`, left, width }
}

function show(typed = '') {
  if (open.value || props.disabled) return
  query.value = typed
  place()
  open.value = true
  const current = options.value.findIndex((option) => option.value === props.modelValue)
  active.value = typed ? 0 : Math.max(0, current)
  void nextTick(() => {
    search.value?.focus()
    reveal()
  })
}

function hide(refocus = false) {
  open.value = false
  active.value = -1
  if (refocus) button.value?.focus()
}

function toggle() {
  if (open.value) hide()
  else show()
}

function choose(index: number) {
  const option = options.value[index]
  if (!option) return
  hide(true)
  if (option.value !== props.modelValue || option.value === CREATE) emit('update:modelValue', option.value)
}

function reveal() {
  list.value?.querySelector(`[data-index="${active.value}"]`)?.scrollIntoView?.({ block: 'nearest' })
}

function move(to: number) {
  active.value = Math.min(options.value.length - 1, Math.max(0, to))
  void nextTick(reveal)
}

// The first match is the one Enter picks while typing.
watch(query, () => {
  if (open.value) move(0)
})

function onButtonKeydown(event: KeyboardEvent) {
  const key = event.key
  if (key === 'ArrowDown' || key === 'ArrowUp' || key === 'Enter' || key === ' ') {
    event.preventDefault()
    show()
  } else if (key.length === 1 && /\p{L}|\p{N}/u.test(key) && !event.ctrlKey && !event.metaKey && !event.altKey) {
    event.preventDefault()
    show(key)
  }
}

function onPanelKeydown(event: KeyboardEvent) {
  switch (event.key) {
    case 'ArrowDown': event.preventDefault(); move(active.value + 1); break
    case 'ArrowUp': event.preventDefault(); move(active.value - 1); break
    case 'Enter': event.preventDefault(); choose(active.value); break
    case 'Escape': event.preventDefault(); event.stopPropagation(); hide(true); break
    case 'Tab': hide(); break
  }
}

// A click outside the button and its panel closes it; scrolling or resizing moves it along.
function onPointerDown(event: Event) {
  const target = event.target as Node
  if (!root.value?.contains(target) && !panel.value?.contains(target)) hide()
}

function onScroll(event: Event) {
  if (panel.value?.contains(event.target as Node)) return
  place()
}

watch(open, (isOpen) => {
  if (isOpen) {
    document.addEventListener('mousedown', onPointerDown)
    window.addEventListener('scroll', onScroll, true)
    window.addEventListener('resize', place)
  } else {
    document.removeEventListener('mousedown', onPointerDown)
    window.removeEventListener('scroll', onScroll, true)
    window.removeEventListener('resize', place)
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onPointerDown)
  window.removeEventListener('scroll', onScroll, true)
  window.removeEventListener('resize', place)
})
</script>
