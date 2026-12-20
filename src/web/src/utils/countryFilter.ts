import type { CountrySelectOption } from '@/components/CountrySelect.vue'
import { intlLocale, t } from '@/i18n'
import { extinctCountryName } from '@/utils/setAlbum'

/**
 * The gallery's country filter value for "every country that no longer
 * exists" (USSR, Yugoslavia, Ottoman Empire…); the server decides which.
 */
export const EXTINCT_COUNTRIES = '@extinct'

/** The filter value for one country that no longer exists, by its key ("@extinct:ussr"). */
export function extinctCountryFilter(key: string): string {
  return `${EXTINCT_COUNTRIES}:${key}`
}

/** What the server is asked for a country filter value: "true" for every country that no longer exists, a key for one, undefined for another value. */
export function extinctQuery(value: string | null | undefined): string | undefined {
  if (value === EXTINCT_COUNTRIES) return 'true'
  return value?.startsWith(`${EXTINCT_COUNTRIES}:`) ? value.slice(EXTINCT_COUNTRIES.length + 1) || undefined : undefined
}

/** Whether a country filter value is one of the countries that no longer exist (all, or one) rather than a country's name. */
export function isExtinctFilter(value: string | null | undefined): boolean {
  return value === EXTINCT_COUNTRIES || Boolean(value?.startsWith(`${EXTINCT_COUNTRIES}:`))
}

/**
 * The collection's countries in alphabetical order in the app's language:
 * "África do Sul" and "Áustria" with the A's, "Argélia" before "Argentina".
 * The server's order compares letters by their codes, which puts accented
 * ones after "Z".
 */
export function byCountryName<T extends { country: string }>(entries: readonly T[]): T[] {
  const collator = new Intl.Collator(intlLocale(), { sensitivity: 'base' })
  return [...entries].sort((a, b) => collator.compare(a.country, b.country))
}

/**
 * A gallery's country menu: "All countries", the one country that no longer
 * exists chosen on its page (by its name), then the collection's countries
 * (in alphabetical order, see byCountryName) with their flags and counts,
 * and "Extinct countries" when it has any, in its alphabetical place among
 * them by its name: in Portuguese with the P's, after "Países Baixos".
 */
export function countryMenuChoices(countries: readonly { country: string; count: number }[], extinctCount: number, chosen: string): CountrySelectOption[] {
  const choices: CountrySelectOption[] = countries.map((option) => ({ value: option.country, label: `${option.country} (${option.count})`, country: option.country }))
  if (extinctCount > 0) {
    const extinct = { value: EXTINCT_COUNTRIES, label: t('collection.view.extinctCountries', { count: extinctCount }) }
    const collator = new Intl.Collator(intlLocale(), { sensitivity: 'base' })
    const at = choices.findIndex((option) => collator.compare(option.label, extinct.label) > 0)
    choices.splice(at < 0 ? choices.length : at, 0, extinct)
  }
  const one = chosen !== EXTINCT_COUNTRIES ? extinctQuery(chosen) : undefined
  return [
    { value: '', label: t('collection.view.allCountries') },
    ...(one ? [{ value: chosen, label: extinctCountryName(one) }] : []),
    ...choices,
  ]
}
