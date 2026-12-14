# Collection Statistics

> Charts, rankings and quality metrics of your collection.

## Overview

**Stats** opens a summary and expands into focused views. Wishlist coins and quick-capture drafts stay out of the collection figures.

| View | Route | Purpose |
|---|---|---|
| Summary | `/stats` | Summary cards, distributions, top coins and overview charts |
| Distribution | `/stats/distribution` | The collection by period (or era) and theme, as a heat map |
| Timeline | `/stats/timeline` | When each coin joined the collection |
| Map | `/stats/mint-map` | Mint geography for coins with a mapped mint |
| Health | `/stats/health` | Collection health score, what to fix, and **Complete data** (themes and monetary systems proposed for many at once) |

## Summary

- **Summary cards** — coins owned, coins on the wish list, total value, total invested and ROI
- **Distributions** — by monetary system, theme, period (or era), material and grade, plus the top rulers. How the era is shown is chosen in Admin › Coin Properties: by default each country's period stands in its place («União Europeia (Euro) · Portugal»), the first 12 and then all, each opening its coins in the gallery; with *Show the era* it is the eras, and with *Hide the era* neither. While the periods are shown the top rulers are not: their regimes («Segunda República») would repeat them. Until a coin has a theme, a card in place of the themes opens Health › **Complete data** at its themes.
- **Price ranges** — how many coins fall in each value band, in the collection currency
- **Top coins** — the most valuable coins

## Health

A score from 0 to 100 and a grade (A–F) for the collection's coins and
banknotes (not the wishlist), weighted across four dimensions:

- **Metadata** (40%) — face value, country, monetary system, material,
  grade and, for a coin, its mint (a banknote has a printer instead); the
  theme is optional and not counted
- **Image coverage** (20%) — two photos or more count in full, one by half
- **Valuation freshness** (20%) — a value checked within 30 days counts in
  full, less as it ages; a value of unknown age (no date of when it was set,
  nor a purchase date) counts as one over six months old. A purchase date is
  not needed.
- **AI coverage** (20%) — an AI analysis of each side

While no AI provider is set up (Admin → AI), no item can have an AI analysis:
that dimension is left out and the others share its weight (metadata 50%,
images 25%, valuation 25%), and no analysis is asked for. Missing items are
named in the app's language.

The checklist also asks, as low items listed last, for the theme («Sem
tema») and, for a coin whose mint is written, for the mint's place on the
map («Casa da moeda fora do mapa»); neither changes the score, so a score
does not drop with an update, and a few mints are not on the map. Choosing
«Sem tema» or «Sistema monetário em falta» among what is missing offers
**Complete data**, at the end of the page, at that tab.

Below the score, a list of what needs attention, with quick actions (edit metadata, upload images, run a valuation, run an AI analysis). Administrators see the health of every collection in **Administration → Health**.

Last, **Complete data** («Completar dados») proposes what many coins and banknotes lack, to confirm at once: one tab for the themes and one for the monetary systems (below). A tab's suggestions are asked for when it is shown. `/stats/health?complete=monetarySystems` opens it at that tab; the addresses of the pages they had before, `/stats/themes` and `/stats/monetary-systems`, lead there.

## Map

Mints with coordinates appear on the map with the coins struck there. Global mint locations are managed in **Administration → Coin Properties**; your own in **Settings → Data**. The app comes with the modern mints (INCM in Lisbon, the Royal Mint, the Monnaie de Paris, the Royal Dutch Mint, Madrid, Rome and others, and the German and American mint-mark cities); the ancient ones earlier versions seeded were taken away. A coin whose mint is written and has no map location is linked to the one its mint names when it is saved: by name or alias, without the mint mark in brackets, or by the mint mark alone on a German (A Berlin, D Munich, F Stuttgart, G Karlsruhe, J Hamburg), American (P Philadelphia, D Denver, S San Francisco, W West Point), Swiss (B Berne), Spanish (M Madrid), Mexican (Mo), Italian (R Rome, BI Birmingham), French (A Paris, B Beaumont-le-Roger), Argentine (B, the Royal Mint) or Russian coin (L / Л / ЛМД St Petersburg, M / М / ММД Moscow), or by «State Mint» on a Romanian one (Bucharest); the country is a whole word of its name (a Belarusian coin's "L" is not Russian). The mints everyone has are named in Portuguese («Casa da Moeda da Áustria», «Casa da Moeda Real do Reino Unido»), with the names Numista writes them by ("Austrian Mint") among their aliases. Coins with no map location are still placed by the map's own list of mints, the same one, from their mint text. Add the others in Settings → Data.

## Complete data: themes

**Stats › Health › Complete data › Themes** proposes a theme for each coin and banknote of the collection that has none (the wishlist is left out), among Admin › Coin Properties' themes:

- **From the name** — the words of what it celebrates, after its face value ("Jogos Olímpicos" → Sport, "Castelo de Schwerin" → Architecture, "Tratado de Roma" → Europe, "Nascimento de…" → People), in Portuguese or English, whole words; a phrase weighs more than a word. Its country's name ("– Reino Unido") and the euro of its face value count for nothing. These come ticked.
- **From the description** — failing the name, the words of its sides' descriptions: weaker clues, folded away and unticked.

Each shows the words that gave the theme; its theme can be changed (which ticks it), a chip shows one suggested theme at a time, and **Apply** gives the ticked ones their themes at once (one bulk `theme` action per theme). Nothing is saved before. An admin's own theme is found by its name and its Portuguese name.

A coin or banknote added later with no theme gets the one its name tells when it is saved (from the form, Numista, the uCoin import, a quick capture or an identification; not the JSON import): only from the name, never from the descriptions, and only when one is found. A theme chosen stays.

## Complete data: monetary systems

**Stats › Health › Complete data › Monetary systems** proposes a monetary system for each coin and banknote of the collection that has none (the wishlist is left out), written as a coin stores it ("Euro", "Escudo (1911-2001)"):

- **From Numista** — the system of the Numista type the item is linked to, when the app keeps that type (as Admin › Complete from Numista reads it): no Numista request is made. These come ticked.
- **From the country and year** — the only system its country used in its year, among the collection's other items (those from Numista included; a system's years are read from its name, "(1911-2001)", or else from its items' years); failing that, the euro (a face value in euros, or a member of the euro area since it joined: 2002 for the first ones, Croatia 2023…) or Portugal's escudo (1911–2001). Unticked, to check. Two systems for the same country and year give no guess.

A list chooses one suggested system at a time, and **Apply** gives the ticked ones their systems at once (one bulk `monetarySystem` action per system). Nothing is saved before. Each tab's **Apply** can be undone from its toast, for 10 seconds (the suggestions come back).

A monetary system from Numista is always written by its Portuguese name: Numista names a currency in the language a type is read in ("Dollar (1858-date)" in English, "Dólar (1858-hoje)" in Portuguese), so the app learns each currency's Portuguese name from the types it keeps in Portuguese and uses it whatever the language a type was read in. A currency never read in Portuguese keeps its name, with "-hoje)" for "-date)" ("Rand (1961-hoje)"; Numista's Portuguese pages leave some names untranslated, "New Shekel (1986-hoje)"). The same holds in the forms' prefill from Numista and Admin › Complete from Numista.

## API Endpoints

```
GET    /api/stats                     # Summary statistics
GET    /api/stats/distribution        # Distribution by era and theme (?by=period: by country and period)
GET    /api/stats/health              # Collection health
GET    /api/coins/theme-suggestions   # A theme for each item with none (nothing saved)
GET    /api/coins/monetary-system-suggestions  # A monetary system for each item with none (nothing saved)
```

## Related Features

- [Coin Sets](coin-sets.md) — Per-set analytics and value trend
- [Collection Management](collection-management.md)
