<template>
  <!-- One under another, each with its name, in a phone's sheet. -->
  <div v-if="stacked" class="flex flex-col gap-4" data-testid="releases-filters">
    <label class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collectionOverview.releases.country') }}</span>
      <select v-model="country" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="releases-country">
        <option value="">{{ t('collectionOverview.releases.allCountries', { count: total }) }}</option>
        <option v-for="option in countries" :key="option.key" :value="option.key">{{ withFlagOfCode(option.key, option.name) }} ({{ option.count }})</option>
      </select>
    </label>
    <label class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collectionOverview.releases.status') }}</span>
      <select v-model="status" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="releases-status">
        <option v-for="option in RELEASE_STATUSES" :key="option" :value="option">{{ t(`collectionOverview.releases.filters.${option}`) }}</option>
      </select>
    </label>
    <!-- By metal, on both lists alike; and without the special editions. -->
    <label v-if="metals.length" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collectionOverview.releases.metal') }}</span>
      <select
        :value="metal"
        class="form-select h-10 w-full bg-card !py-0 text-body"
        data-testid="releases-metal"
        @change="chooseMetal(($event.target as HTMLSelectElement).value as CoinReleaseMetal | '')"
      >
        <option value="">{{ t('collectionOverview.releases.metals.all') }}</option>
        <option v-for="option in metals" :key="option" :value="option">{{ t(`collectionOverview.releases.metals.${option}`) }}</option>
      </select>
    </label>
    <label v-if="hasSpecialEditions" class="flex min-w-0 flex-col gap-1">
      <span class="section-label mb-0">{{ t('collectionOverview.releases.editions') }}</span>
      <select
        :value="noSpecialEditions ? 'none' : ''"
        class="form-select h-10 w-full bg-card !py-0 text-body"
        :title="t('collectionOverview.releases.noSpecialEditionsHint')"
        data-testid="releases-editions"
        @change="setNoSpecialEditions(($event.target as HTMLSelectElement).value === 'none')"
      >
        <option value="">{{ t('collectionOverview.releases.filters.all') }}</option>
        <option value="none">{{ t('collectionOverview.releases.noSpecialEditions') }}</option>
      </select>
    </label>
  </div>

  <!-- On a wider screen, in a row under the lists, as the catalogue's: the
       menus saying what they filter ("Metal: Silver"), the status as buttons,
       and without the special editions as a chip. -->
  <div v-else class="contents" data-testid="releases-filters">
    <!-- Its own menu, which a typed letter finds a country in: the flag before each name keeps a browser's from it. -->
    <CountrySelect v-model="country" pill :options="countryChoices" :label="t('collectionOverview.releases.country')" data-testid="releases-country" />
    <div class="flex items-center rounded-full border border-border-subtle bg-input p-1" role="group" :aria-label="t('collectionOverview.releases.status')" data-testid="releases-status">
      <span class="px-2 text-body text-text-secondary">{{ t('collectionOverview.releases.status') }}:</span>
      <button
        v-for="option in RELEASE_STATUSES"
        :key="option"
        type="button"
        class="rounded-full px-3 py-1 text-body transition-colors"
        :class="option === status ? 'bg-gold font-semibold text-surface' : 'text-text-secondary hover:text-text-primary'"
        :aria-pressed="option === status"
        :data-testid="`releases-status-${option}`"
        @click="status = option"
      >
        {{ t(`collectionOverview.releases.filters.${option}`) }}
      </button>
    </div>
    <select
      v-if="metals.length"
      :value="metal"
      :class="PILL"
      :aria-label="t('collectionOverview.releases.metal')"
      data-testid="releases-metal"
      @change="chooseMetal(($event.target as HTMLSelectElement).value as CoinReleaseMetal | '')"
    >
      <option value="">{{ t('collectionOverview.releases.metalOption', { metal: t('collectionOverview.releases.metals.all') }) }}</option>
      <option v-for="option in metals" :key="option" :value="option">{{ t('collectionOverview.releases.metalOption', { metal: t(`collectionOverview.releases.metals.${option}`) }) }}</option>
    </select>
    <button
      v-if="hasSpecialEditions"
      type="button"
      class="chip border"
      :class="noSpecialEditions ? '!border-gold !text-gold' : ''"
      :aria-pressed="noSpecialEditions"
      :title="t('collectionOverview.releases.noSpecialEditionsHint')"
      data-testid="releases-editions"
      @click="setNoSpecialEditions(!noSpecialEditions)"
    >
      {{ t('collectionOverview.releases.noSpecialEditions') }}
    </button>
  </div>
</template>

<script setup lang="ts">
// The new releases' filters: the country, what is to come or missing, the
// metal and without the special editions. In a row under the lists on a
// wider screen, as the commemorative catalogue's; in the sheet of a phone's
// floating button, one under another with its name.
import { computed } from 'vue'
import type { CoinReleaseMetal } from '@/api/client'
import CountrySelect, { type CountrySelectOption } from '@/components/CountrySelect.vue'
import { t } from '@/i18n'
import { flagOfCode, withFlagOfCode } from '@/utils/countryFlags'

const RELEASE_STATUSES = ['all', 'upcoming', 'missing'] as const
export type ReleaseStatus = (typeof RELEASE_STATUSES)[number]

const props = withDefaults(defineProps<{
  /** The countries of the list shown, with how many coins each has. */
  countries: { key: string; name: string; count: number }[]
  /** The metals of the list shown. */
  metals: CoinReleaseMetal[]
  hasSpecialEditions: boolean
  /** How many coins the list shown has. */
  total: number
  /** One under another, as in a phone's sheet. */
  stacked?: boolean
}>(), { stacked: false })

/** An ISO code, the joint issues', or '' for every country. */
const country = defineModel<string>('country', { required: true })
const status = defineModel<ReleaseStatus>('status', { required: true })
/** One metal, or '' for every one. */
const metal = defineModel<CoinReleaseMetal | ''>('metal', { required: true })
/** Leaves out the special editions: gold coins, and coins in proof or FDC. */
const noSpecialEditions = defineModel<boolean>('noSpecialEditions', { required: true })

// The row's countries, each with its flag (the euro area's for the joint issues).
const countryChoices = computed<CountrySelectOption[]>(() => [
  { value: '', label: t('collectionOverview.releases.allCountries', { count: props.total }) },
  ...props.countries.map((option) => ({ value: option.key, label: `${option.name} (${option.count})`, flag: flagOfCode(option.key) || undefined })),
])

/** A menu of the row, as the catalogue's. */
const PILL = 'form-select !w-auto !rounded-full !py-1.5 text-body'

// Gold and "without special editions" exclude each other.
function chooseMetal(option: CoinReleaseMetal | '') {
  metal.value = option
  if (option === 'gold') noSpecialEditions.value = false
}

function setNoSpecialEditions(value: boolean) {
  noSpecialEditions.value = value
  if (value && metal.value === 'gold') metal.value = ''
}
</script>
