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
