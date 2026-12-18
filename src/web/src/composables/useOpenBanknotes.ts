import { useRouter } from 'vue-router'

/** The banknote gallery's filters a statistic can open it with (see BanknotesPage). */
export interface BanknotesFilter {
  country?: string
  /** One period of the country (with country). */
  period?: string
  era?: string
  theme?: string
  /** The gallery's search ("Carmona"). */
  search?: string
}

/** Opens the banknote gallery with only the given filters on ("?country=Portugal&theme=People"). */
export function useOpenBanknotes() {
  const router = useRouter()
  return (filter: BanknotesFilter = {}) => {
    const query = Object.fromEntries(Object.entries(filter).filter(([, value]) => value))
    void router.push({ path: '/banknotes', query })
  }
}
